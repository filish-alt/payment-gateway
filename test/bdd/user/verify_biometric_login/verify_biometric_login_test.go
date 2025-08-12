package verifybiometriclogin

import (
	"context"
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/platform/redis"
	"paymentgateway/platform/utils"
	"paymentgateway/test"
	"strings"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type verifyBiometricLoginTest struct {
	test.Instance
	apiTest                src.ApiTest
	pgxSeeder              seed.DB
	user                   map[string]any
	accessToken            string
	hasValidToken          bool
	ssoID                  string
	deviceID               string
	privateKey             *rsa.PrivateKey
	publicKey              string
	challengeData          *dto.BiometricChallenge
	biometricData          dto.BiometricDevice
	verifyBiometricRequest dto.VerifyBiometricRequest
	biometricChallenge     *redis.CacheService[dto.BiometricChallenge]
	lockCache              *redis.CacheService[dto.LockData]
	attemptsCache          *redis.CacheService[dto.AttemptData]
	sessionCache           *redis.CacheService[dto.SessionData]
	currentSession         *redis.CacheService[string]
}

func TestGenerateLoginChallenge(t *testing.T) {
	v := &verifyBiometricLoginTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	var ok bool

	v.ssoID, ok = v.user["sso_id"].(string)
	if !ok {
		t.Fatalf("sso_id is not a string")
	}

	instance, cleanDB := test.Initiate("../../../../")
	v.Instance = instance
	v.Logger.Named("verify-biometric-login-test")
	v.pgxSeeder = &test.PgxSeeder{
		DB: v.Conn,
	}

	v.biometricChallenge = redis.NewCacheService[dto.BiometricChallenge](v.RedisClient, 5*time.Minute)
	v.lockCache = redis.NewCacheService[dto.LockData](v.RedisClient, 5*time.Minute)
	v.attemptsCache = redis.NewCacheService[dto.AttemptData](v.RedisClient, 30*time.Minute)
	v.sessionCache = redis.NewCacheService[dto.SessionData](v.RedisClient, time.Hour)
	v.currentSession = redis.NewCacheService[string](v.RedisClient, 15*time.Minute)

	v.apiTest.InitializeServer(v.Server)

	if err := v.generateKeyPair(); err != nil {
		t.Fatalf("key pair generation failed")
	}

	v.apiTest.RunTest(t, "verify biometric login test",
		&src.TestOptions{
			Paths: []string{
				"feature/verify_biometric_login.feature",
			},
		},

		v.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (v *verifyBiometricLoginTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^I have a valid user account$`,
		v.iHaveAValidUserAccount)
	ctx.Step(`^I am authenticated with a valid JWT token$`,
		v.iAmAuthenticatedWithAValidJWTToken)
	ctx.Step(`^I have enrolled my biometric device "([^"]*)" with ID "([^"]*)"$`,
		v.iHaveEnrolledMyBiometricDeviceWithID)
	ctx.Step(`^a biometric login challenge has been issued$`,
		v.aBiometricLoginChallengeHasBeenIssued)
	ctx.Step(`^I sign the challenge with my enrolled device$`,
		v.iSignTheChallengeWithMyEnrolledDevice)
	ctx.Step(`^I submit the signature for verification$`,
		v.iSubmitTheSignatureForVerification)
	ctx.Step(`^The login challenge should be generated successfully$`,
		v.theLoginChallengeShouldBeGeneratedSuccessfully)
	ctx.Step(`^the biometric login should be successful$`,
		v.theBiometricLoginShouldBeSuccessful)
	ctx.Step(`^I should receive session data$`,
		v.iShouldReceiveSessionData)
	ctx.Step(`^I sign the challenge using a different private key$`,
		v.iSignTheChallengeUsingADifferentPrivateKey)
	ctx.Step(`^the biometric login should fail with status Unauthorized$`,
		v.theBiometricLoginShouldFailWithStatusUnauthorized)
	ctx.Step(`^I should see an error message that contains "([^"]*)"$`,
		v.iShouldSeeAnErrorMessageThatContains)
	ctx.Step(`^I do not have a valid JWT token$`, v.iDoNotHaveAValidJWTToken)
	ctx.Step(`^I should receive an authentication error$`, v.iShouldReceiveAnAuthenticationError)
	ctx.Step(`^I use a different device ID$`,
		v.iUsesADifferentDeviceID)
	ctx.Step(`^the biometric login should fail with an error "([^"]*)"$`,
		v.theBiometricLoginShouldFailWithAnError)
	ctx.Step(`^I sign a challenge different from the one issued$`,
		v.iSignAChallengeDifferentFromTheOneIssued)
	ctx.Step(`^the challenge has expired$`,
		v.theChallengeHasExpired)
	ctx.Step(`^I sign the expired challenge with my enrolled device$`,
		v.iSignTheExpiredChallengeWithMyEnrolledDevice)
	ctx.Step(`^I submit an invalid signature (\d+) times$`,
		v.iSubmitAnInvalidSignatureTimes)
	ctx.Step(`^I submit the signature for verification again$`,
		v.iSubmitTheSignatureForVerificationAgain)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := v.PersistDB.TruncateTable(context.Background(), v.Logger,
			[]string{"users", "user_biometric_devices"})
		if err != nil {
			v.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		// reset test state
		return ctx, v.resetTestState(ctx)
	})
}

func (v *verifyBiometricLoginTest) resetTestState(ctx context.Context) error {
	v.accessToken = ""
	v.challengeData = nil
	v.biometricData = dto.BiometricDevice{}
	v.deviceID = ""

	challengeKey := fmt.Sprintf(constant.UserBiometricChallenge, v.ssoID)
	if err := v.Instance.RedisClient.Del(context.Background(), challengeKey).Err(); err != nil {
		return err
	}

	if err := v.sessionCache.InvalidateByPattern(ctx,
		fmt.Sprintf(constant.UserSessionKeyPattern,
			v.ssoID, "*"),
	); err != nil {
		return err
	}

	if err := v.attemptsCache.InvalidateByPattern(ctx,
		fmt.Sprintf(constant.UserAttemptsKeyPattern, v.ssoID, "*"),
	); err != nil {
		return err
	}

	if err := v.currentSession.InvalidateByPattern(ctx, fmt.Sprintf(constant.UserCurrentSessionKey, v.ssoID)); err != nil {
		return err
	}

	return v.lockCache.InvalidateByPattern(ctx, fmt.Sprintf(constant.UserLockKeyPattern, v.ssoID, "*"))
}

func (v *verifyBiometricLoginTest) generateKeyPair() error {
	var err error

	v.privateKey, err = rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}

	pubBytes, err := x509.MarshalPKIXPublicKey(&v.privateKey.PublicKey)
	if err != nil {
		return err
	}

	v.publicKey = base64.StdEncoding.EncodeToString(pubBytes)

	return nil
}

func (v *verifyBiometricLoginTest) signChallenge(challenge string, key *rsa.PrivateKey) (string, error) {
	hashed := sha256.Sum256([]byte(challenge))

	sig, err := rsa.SignPKCS1v15(rand.Reader, key, crypto.SHA256, hashed[:])
	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(sig), nil
}

func (v *verifyBiometricLoginTest) iHaveAValidUserAccount() error {
	return v.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           v.user,
	})
}

func (v *verifyBiometricLoginTest) iAmAuthenticatedWithAValidJWTToken() error {
	user, ok := v.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	v.hasValidToken = true

	accessToken, err := sso.GetAccessTokenFor(user, &v.Platform.SSO)
	if err != nil {
		return err
	}

	v.accessToken = accessToken

	return nil
}

func (v *verifyBiometricLoginTest) iHaveEnrolledMyBiometricDeviceWithID(deviceName, deviceID string) error {
	v.deviceID = deviceID
	v.biometricData = dto.BiometricDevice{
		ID:             uuid.New(),
		UserSSOID:      v.ssoID,
		DeviceID:       v.deviceID,
		DeviceName:     deviceName,
		PublicKey:      v.publicKey,
		Status:         constant.StatusActive,
		BiometricSetAt: time.Now(),
	}

	return v.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_biometric_devices",
		PrimaryKeyName: "id",
		Data:           v.biometricData,
	})
}

func (v *verifyBiometricLoginTest) aBiometricLoginChallengeHasBeenIssued() error {
	challenge := utils.GenerateChallenge(32)

	v.challengeData = &dto.BiometricChallenge{
		Challenge:          challenge,
		ChallengeExpiresAt: time.Now().Add(time.Minute),
		ClientInfo: dto.ClientInfo{
			DeviceFingerprint: v.deviceID,
		},
		CreatedAt: time.Now(),
	}

	userChallengeKey := fmt.Sprintf(constant.UserBiometricChallenge, v.ssoID)
	if err := v.biometricChallenge.Set(context.Background(), userChallengeKey, v.challengeData); err != nil {
		return err
	}

	return nil
}

func (v *verifyBiometricLoginTest) iSignTheChallengeWithMyEnrolledDevice() error {
	sig, err := v.signChallenge(v.challengeData.Challenge, v.privateKey)
	if err != nil {
		return err
	}

	v.verifyBiometricRequest = dto.VerifyBiometricRequest{
		Challenge: v.challengeData.Challenge,
		Signature: sig,
	}

	bodyByte, err := json.Marshal(v.verifyBiometricRequest)
	if err != nil {
		return err
	}

	v.apiTest.Body = string(bodyByte)

	return nil
}

func (v *verifyBiometricLoginTest) iSubmitTheSignatureForVerification() error {
	v.apiTest.Method = http.MethodPost
	v.apiTest.URL = "/api/v2/auth/biometric/verify"
	v.apiTest.SetHeader("Content-Type", "application/json")
	v.apiTest.SetHeader("X-Device-Fingerprint", v.deviceID)
	v.apiTest.SetHeader("Authorization", "Bearer "+v.accessToken)

	v.apiTest.SendRequest()

	return nil
}

func (v *verifyBiometricLoginTest) theLoginChallengeShouldBeGeneratedSuccessfully() error {
	if err := v.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	res := response.Response{}
	if err := v.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	return v.apiTest.AssertEqual(res.OK, true)
}

func (v *verifyBiometricLoginTest) theBiometricLoginShouldBeSuccessful() error {
	if err := v.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	res := response.Response{}
	if err := v.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	return v.apiTest.AssertEqual(res.OK, true)
}

func (v *verifyBiometricLoginTest) iShouldReceiveSessionData() error {
	var sessionData dto.SessionData
	if err := v.apiTest.UnmarshalResponseBodyPath("data", &sessionData); err != nil {
		return err
	}

	// Verify session data contains required fields
	if sessionData.SessionToken == "" {
		return fmt.Errorf("session token is empty")
	}

	if sessionData.SessionExpiresAt.IsZero() {
		return fmt.Errorf("session expires at is zero")
	}

	if sessionData.LastActivityAt.IsZero() {
		return fmt.Errorf("last activity at is zero")
	}

	return nil
}

func (v *verifyBiometricLoginTest) iSignTheChallengeUsingADifferentPrivateKey() error {
	wrongKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return err
	}

	sig, err := v.signChallenge(v.challengeData.Challenge, wrongKey)
	if err != nil {
		return err
	}

	v.verifyBiometricRequest = dto.VerifyBiometricRequest{
		Challenge: v.challengeData.Challenge,
		Signature: sig,
	}

	bodyByte, err := json.Marshal(v.verifyBiometricRequest)
	if err != nil {
		return err
	}

	v.apiTest.Body = string(bodyByte)

	return nil
}

func (v *verifyBiometricLoginTest) theBiometricLoginShouldFailWithStatusUnauthorized() error {
	if err := v.apiTest.AssertStatusCode(http.StatusUnauthorized); err != nil {
		return err
	}

	res := response.Response{}
	if err := v.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	return v.apiTest.AssertEqual(res.OK, false)
}

func (v *verifyBiometricLoginTest) iShouldSeeAnErrorMessageThatContains(errMsg string) error {
	res := response.Response{}
	if err := v.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	if exists := strings.Contains(res.Error.Message, errMsg); !exists {
		return fmt.Errorf("expected error message to contain %q, but got %q", errMsg, res.Error.Message)
	}

	return nil
}

func (v *verifyBiometricLoginTest) iDoNotHaveAValidJWTToken() error {
	v.accessToken = ""

	return nil
}

func (v *verifyBiometricLoginTest) iShouldReceiveAnAuthenticationError() error {
	return v.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

func (v *verifyBiometricLoginTest) iUsesADifferentDeviceID() error {
	v.deviceID = uuid.NewString()[:16]

	return nil
}

func (v *verifyBiometricLoginTest) theBiometricLoginShouldFailWithAnError(errMsg string) error {
	if err := v.apiTest.AssertStringValueOnPathInResponse("error.message", errMsg); err != nil {
		return err
	}

	return nil
}

func (v *verifyBiometricLoginTest) iSignAChallengeDifferentFromTheOneIssued() error {
	challenge := utils.GenerateChallenge(32)

	sig, err := v.signChallenge(challenge, v.privateKey)
	if err != nil {
		return err
	}

	v.verifyBiometricRequest = dto.VerifyBiometricRequest{
		Challenge: challenge,
		Signature: sig,
	}

	bodyByte, err := json.Marshal(v.verifyBiometricRequest)
	if err != nil {
		return err
	}

	v.apiTest.Body = string(bodyByte)

	return nil
}

func (v *verifyBiometricLoginTest) theChallengeHasExpired() error {
	// Create an expired challenge
	challenge := utils.GenerateChallenge(32)
	v.challengeData = &dto.BiometricChallenge{
		Challenge:          challenge,
		ChallengeExpiresAt: time.Now().Add(-10 * time.Minute),
		ClientInfo: dto.ClientInfo{
			DeviceFingerprint: v.deviceID,
		},
		CreatedAt: time.Now().Add(-15 * time.Minute),
	}

	challengeKey := fmt.Sprintf(constant.UserBiometricChallenge, v.ssoID)

	return v.biometricChallenge.Set(context.Background(), challengeKey, v.challengeData)
}

func (v *verifyBiometricLoginTest) iSignTheExpiredChallengeWithMyEnrolledDevice() error {
	return v.iSignTheChallengeWithMyEnrolledDevice()
}

func (v *verifyBiometricLoginTest) iSubmitAnInvalidSignatureTimes(attempts int32) error {
	attemptKey := fmt.Sprintf(constant.UserAttemptsKeyPattern, v.ssoID, constant.LockTypeLogin)
	attemptData := &dto.AttemptData{
		Attempts:    attempts,
		LastAttempt: time.Now(),
	}

	// Store updated attempts
	if err := v.attemptsCache.Set(context.Background(), attemptKey, attemptData); err != nil {
		return err
	}

	return nil
}

func (v *verifyBiometricLoginTest) iSubmitTheSignatureForVerificationAgain() error {
	return v.iSubmitTheSignatureForVerification()
}
