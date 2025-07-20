package resetpin_test

import (
	"context"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/platform/hash"
	"paymentgateway/platform/redis"
	"paymentgateway/test"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type resetPinTest struct {
	test.Instance
	apiTest        src.ApiTest
	pgxSeeder      seed.DB
	user           map[string]any
	accessToken    string
	currentPin     string
	newPin         string
	confirmPin     string
	otp            string
	hashedOtp      string
	hashedNewPin   string
	hasPinSet      bool
	historyPins    []string
	resetInitiated bool
	otpReceived    bool
	cacheService   *redis.CacheService[dto.UpdatePinRequest]
	lockCache      *redis.CacheService[dto.LockData]
	attemptsCache  *redis.CacheService[dto.AttemptData]
	sessionCache   *redis.CacheService[dto.SessionData]
	currentSession *redis.CacheService[string]

	ssoID string
}

func TestResetPin(t *testing.T) {
	m := &resetPinTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "dffd558e-63c6-4f94-a9ce-03d85f3c462a",
	}}

	var ok bool

	m.ssoID, ok = m.user["sso_id"].(string)
	if !ok {
		t.Fatalf("sso_id is not a string")
	}

	instance, cleanDB := test.Initiate("../../../../")
	m.Instance = instance
	m.Logger.Named("reset-pin-test")
	m.pgxSeeder = &test.PgxSeeder{
		DB: m.Conn,
	}

	m.cacheService = redis.NewCacheService[dto.UpdatePinRequest](m.RedisClient, 5*time.Minute)
	m.lockCache = redis.NewCacheService[dto.LockData](m.RedisClient, 5*time.Minute)
	m.attemptsCache = redis.NewCacheService[dto.AttemptData](m.RedisClient, 30*time.Minute)
	m.sessionCache = redis.NewCacheService[dto.SessionData](m.RedisClient, 30*time.Minute)
	m.currentSession = redis.NewCacheService[string](m.RedisClient, 15*time.Minute)

	m.apiTest.InitializeServer(m.Server)
	m.apiTest.RunTest(t, "reset pin test",
		&src.TestOptions{
			Paths: []string{
				"feature/reset_pin.feature",
			},
		},
		m.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (s *resetPinTest) InitializeScenario(ctx *godog.ScenarioContext) {
	// Background steps
	ctx.Step(`^I have a valid user account$`, s.iHaveAValidUserAccount)
	ctx.Step(`^I am authenticated with a valid JWT token$`, s.iAmAuthenticatedWithAValidJWTToken)

	// Given steps
	ctx.Step(`^I have not set a PIN before$`, s.iHaveNotSetAPINBefore)
	ctx.Step(`^I have already set a PIN "([^"]*)"$`, s.iHaveAlreadySetAPIN)
	ctx.Step(`^I do not have a valid JWT token$`, s.iDoNotHaveAValidJWTToken)
	ctx.Step(`^I have PIN "([^"]*)" in my history$`, s.iHavePINInMyHistory)
	ctx.Step(`^I have initiated a PIN reset with new PIN "([^"]*)"$`, s.iHaveInitiatedAPINResetWithNewPIN)
	ctx.Step(`^I have received an OTP "([^"]*)"$`, s.iHaveReceivedAnOTP)

	// When steps
	ctx.Step(`^I try to reset my PIN with current PIN "([^"]*)" and new PIN "([^"]*)" and confirmation "([^"]*)"$`,
		s.iTryToResetMyPINWithCurrentPINAndNewPINAndConfirmation)
	ctx.Step(`^I try to approve the PIN reset with OTP "([^"]*)"$`, s.iTryToApproveThePINResetWithOTP)

	// Then steps
	ctx.Step(`^I should receive a success response$`, s.iShouldReceiveASuccessResponse)
	ctx.Step(`^an OTP should be sent to my phone$`, s.anOTPShouldBeSentToMyPhone)
	ctx.Step(`^the PIN reset should fail$`, s.thePINResetShouldFail)
	ctx.Step(`^I should receive an error "([^"]*)"$`, s.iShouldReceiveAnError)
	ctx.Step(`^I should receive a validation error "([^"]*)"$`, s.iShouldReceiveAValidationError)
	ctx.Step(`^I should receive an authentication error$`, s.iShouldReceiveAnAuthenticationError)
	ctx.Step(`^the PIN reset should be approved successfully$`, s.thePINResetShouldBeApprovedSuccessfully)
	ctx.Step(`^the PIN reset approval should fail$`, s.thePINResetApprovalShouldFail)
	ctx.Step(`^my PIN should be changed to the new PIN$`, s.myPINShouldBeChangedToTheNewPIN)

	// Clean up after each scenario
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := s.PersistDB.TruncateTable(context.Background(), s.Logger,
			[]string{"users", "user_pin_history"})
		if err != nil {
			s.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		// Reset test state

		return ctx, s.resetTestState(ctx)
	})
}

func (s *resetPinTest) resetTestState(ctx context.Context) error {
	s.currentPin = ""
	s.newPin = ""
	s.confirmPin = ""
	s.otp = ""
	s.hashedOtp = ""
	s.hashedNewPin = ""
	s.hasPinSet = false
	s.historyPins = []string{}
	s.resetInitiated = false
	s.otpReceived = false

	if err := s.cacheService.InvalidateByPattern(ctx, fmt.Sprintf(constant.ResetPinOtpCacheKey, s.ssoID)); err != nil {
		return err
	}

	if err := s.attemptsCache.InvalidateByPattern(ctx, fmt.Sprintf(
		constant.UserAttemptsKeyPattern,
		s.ssoID,
		"*"),
	); err != nil {
		return err
	}

	if err := s.sessionCache.InvalidateByPattern(ctx, fmt.Sprintf(
		constant.UserSessionKeyPattern,
		s.ssoID,
		"*"),
	); err != nil {
		return err
	}

	if err := s.currentSession.InvalidateByPattern(ctx, fmt.Sprintf(constant.UserCurrentSessionKey, s.ssoID)); err != nil {
		return err
	}

	return s.lockCache.InvalidateByPattern(ctx, fmt.Sprintf(constant.UserLockKeyPattern, s.ssoID, "*"))
}

func (s *resetPinTest) iHaveAValidUserAccount() error {
	return s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           s.user,
	})
}

func (s *resetPinTest) iAmAuthenticatedWithAValidJWTToken() error {
	accessToken, err := sso.GetAccessTokenFor(s.ssoID, &s.Platform.SSO)
	if err != nil {
		return err
	}

	s.accessToken = accessToken

	_, err = s.Module.Auth.HandleSession(context.Background(), s.ssoID, dto.ClientInfo{
		DeviceFingerprint: "test-device-fingerprint",
	})

	return err
}

func (s *resetPinTest) iHaveNotSetAPINBefore() error {
	s.hasPinSet = false
	return nil
}

func (s *resetPinTest) iHaveAlreadySetAPIN(pin string) error {
	s.hasPinSet = true
	s.currentPin = pin

	pinHash, err := hash.HashingPassword(pin)
	if err != nil {
		return err
	}

	if err := s.PersistDB.SetUserPin(context.Background(), db.SetUserPinParams{
		SsoID:   s.ssoID,
		PinHash: sql.StringOrNull(pinHash),
	}); err != nil {
		return err
	}

	return s.PersistDB.AddPinToHistory(context.Background(), s.ssoID, pinHash, s.State.AuthConfig.TrackedPins)
}

func (s *resetPinTest) iDoNotHaveAValidJWTToken() error {
	s.accessToken = ""
	return nil
}

func (s *resetPinTest) iHavePINInMyHistory(pin string) error {
	pinHash, err := hash.HashingPassword(pin)
	if err != nil {
		return err
	}

	s.historyPins = append(s.historyPins, pin)

	return s.PersistDB.AddPinToHistory(context.Background(), s.ssoID, pinHash, s.State.AuthConfig.TrackedPins)
}

func (s *resetPinTest) iHaveInitiatedAPINResetWithNewPIN(newPin string) error {
	s.resetInitiated = true
	s.newPin = newPin

	// Hash the new PIN for storage in cache
	hashedNewPin, err := hash.HashingPassword(newPin)
	if err != nil {
		return err
	}

	s.hashedNewPin = hashedNewPin

	return nil
}

func (s *resetPinTest) iHaveReceivedAnOTP(otp string) error {
	s.otpReceived = true
	s.otp = otp

	// Hash the OTP for storage in cache
	hashedOtp, err := hash.HashingPassword(otp)
	if err != nil {
		return err
	}

	s.hashedOtp = hashedOtp

	updatePinRequest := dto.UpdatePinRequest{
		OTP: hashedOtp,
		Pin: s.hashedNewPin,
	}

	key := fmt.Sprintf(constant.ResetPinOtpCacheKey, s.ssoID)

	return s.cacheService.Set(context.Background(), key, &updatePinRequest)
}

func (s *resetPinTest) iTryToResetMyPINWithCurrentPINAndNewPINAndConfirmation(
	currentPin,
	newPin,
	confirmPin string,
) error {
	s.currentPin = currentPin
	s.newPin = newPin
	s.confirmPin = confirmPin

	requestBody := map[string]interface{}{
		"current_pin": currentPin,
		"pin":         newPin,
		"confirm_pin": confirmPin,
	}

	s.apiTest.SetBodyMap(requestBody)
	s.apiTest.Method = http.MethodPost
	s.apiTest.URL = "/api/v2/auth/reset-pin"
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")

	s.apiTest.SetHeader("Authorization", "Bearer "+s.accessToken)

	s.apiTest.SendRequest()

	return nil
}

func (s *resetPinTest) iTryToApproveThePINResetWithOTP(otp string) error {
	s.otp = otp

	requestBody := map[string]interface{}{
		"otp": otp,
	}

	s.apiTest.SetBodyMap(requestBody)
	s.apiTest.Method = http.MethodPost
	s.apiTest.URL = "/api/v2/auth/reset-pin/confirm"
	s.apiTest.SetHeader("Content-Type", "application/json")

	s.apiTest.SetHeader("Authorization", "Bearer "+s.accessToken)

	s.apiTest.SendRequest()

	return nil
}

func (s *resetPinTest) iShouldReceiveASuccessResponse() error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	res := response.Response{}
	if err := s.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	return s.apiTest.AssertEqual(res.OK, true)
}

func (s *resetPinTest) anOTPShouldBeSentToMyPhone() error {
	// This would typically be verified through SMS service mock
	// For now, we'll just verify the response was successful
	return s.apiTest.AssertStatusCode(http.StatusOK)
}

func (s *resetPinTest) thePINResetShouldFail() error {
	return s.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (s *resetPinTest) iShouldReceiveAnError(expectedError string) error {
	return s.apiTest.AssertStringValueOnPathInResponse("error.message", expectedError)
}

func (s *resetPinTest) iShouldReceiveAValidationError(expectedError string) error {
	return s.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedError)
}

func (s *resetPinTest) iShouldReceiveAnAuthenticationError() error {
	return s.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

func (s *resetPinTest) thePINResetShouldBeApprovedSuccessfully() error {
	return s.apiTest.AssertStatusCode(http.StatusOK)
}

func (s *resetPinTest) thePINResetApprovalShouldFail() error {
	return s.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (s *resetPinTest) myPINShouldBeChangedToTheNewPIN() error {
	pinData, err := s.PersistDB.GetUserPin(context.Background(), s.ssoID)
	if err != nil {
		return err
	}

	if !pinData.PinHash.Valid {
		return fmt.Errorf("PIN was not set")
	}

	// Verify the new PIN works
	if !hash.CheckPasswordHash(s.newPin, pinData.PinHash.String) {
		return fmt.Errorf("new PIN does not match stored hash")
	}

	return nil
}
