package webauthnregisterbegin

import (
	"context"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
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
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type webauthnRegisterBeginTest struct {
	test.Instance
	apiTest              src.ApiTest
	pgxSeeder            seed.DB
	user                 map[string]any
	accessToken          string
	hasValidToken        bool
	deviceFingerprint    string
	registrationOptions  map[string]interface{}
	ssoID                string
	cacheService         *redis.CacheService[dto.UpdatePinRequest]
	lockCache            *redis.CacheService[dto.LockData]
	attemptsCache        *redis.CacheService[dto.AttemptData]
	sessionCache         *redis.CacheService[dto.SessionData]
	currentSession       *redis.CacheService[string]
	webauthnSessionCache *redis.CacheService[webauthn.SessionData]
}

func TestWebAuthnRegisterBegin(t *testing.T) {
	w := &webauthnRegisterBeginTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "42f0ba99-e5c0-4292-a515-6ccc439372b0",
		},
	}

	var ok bool

	w.ssoID, ok = w.user["sso_id"].(string)
	if !ok {
		t.Fatalf("sso_id is not a string")
	}

	instance, cleanDB := test.Initiate("../../../../")
	w.Instance = instance
	w.Logger.Named("webauthn-register-begin-test")
	w.pgxSeeder = &test.PgxSeeder{
		DB: w.Conn,
	}

	w.cacheService = redis.NewCacheService[dto.UpdatePinRequest](w.RedisClient, 5*time.Minute)
	w.lockCache = redis.NewCacheService[dto.LockData](w.RedisClient, 5*time.Minute)
	w.attemptsCache = redis.NewCacheService[dto.AttemptData](w.RedisClient, 30*time.Minute)
	w.sessionCache = redis.NewCacheService[dto.SessionData](w.RedisClient, 30*time.Minute)
	w.currentSession = redis.NewCacheService[string](w.RedisClient, 15*time.Minute)
	w.webauthnSessionCache = redis.NewCacheService[webauthn.SessionData](w.RedisClient, 30*time.Minute)
	w.apiTest.InitializeServer(w.Server)
	w.apiTest.RunTest(t, "WebAuthn register begin test",
		&src.TestOptions{
			Paths: []string{
				"feature/webauthn_register_begin.feature",
			},
		},
		w.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (w *webauthnRegisterBeginTest) InitializeScenario(ctx *godog.ScenarioContext) {
	// Background steps
	ctx.Step(`^I have a valid user account$`, w.iHaveAValidUserAccount)
	ctx.Step(`^I have a valid device fingerprint "([^"]*)"$`, w.iHaveAValidDeviceFingerprint)
	ctx.Step(`^I am authenticated with a valid JWT token$`, w.iAmAuthenticatedWithAValidJWTToken)
	ctx.Step(`^I have already set a PIN "([^"]*)"$`, w.iHaveAlreadySetAPIN)

	// Registration begin steps
	ctx.Step(`^I have not registered any biometric device before$`, w.iHaveNotRegisteredAnyBiometricDeviceBefore)
	ctx.Step(`^I request to begin WebAuthn registration$`, w.iRequestToBeginWebAuthnRegistration)
	ctx.Step(`^I should receive registration options$`, w.iShouldReceiveRegistrationOptions)
	ctx.Step(`^the response should contain a challenge$`, w.theResponseShouldContainAChallenge)
	ctx.Step(`^the response should contain user information$`, w.theResponseShouldContainUserInformation)
	ctx.Step(`^the response should contain allowed credentials parameters$`,
		w.theResponseShouldContainAllowedCredentialsParameters)

	// Existing device scenario
	ctx.Step(`^I have already registered a biometric device on this device$`,
		w.iHaveAlreadyRegisteredABiometricDeviceOnThisDevice)
	ctx.Step(`^the response should contain an excludeCredentials list with my current credential$`,
		w.theResponseShouldContainAnExcludeCredentialsListWithMyCurrentCredential)

	// Error scenarios
	ctx.Step(`^I do not have a valid JWT token$`, w.iDoNotHaveAValidJWTToken)
	ctx.Step(`^I should receive an unauthorized error$`, w.iShouldReceiveAnUnauthorizedError)
	ctx.Step(`^I should receive a bad request error$`, w.iShouldReceiveABadRequestError)

	// Configuration validation
	ctx.Step(`^the registration options should have proper timeout configuration$`,
		w.theRegistrationOptionsShouldHaveProperTimeoutConfiguration)
	ctx.Step(`^the registration options should include relying party information$`,
		w.theRegistrationOptionsShouldIncludeRelyingPartyInformation)

	// Cleanup
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := w.PersistDB.TruncateTable(context.Background(), w.Logger,
			[]string{"users", "user_biometric_devices"})
		if err != nil {
			w.Logger.Error(ctx, "error while truncating tables", zap.Error(err))
			return ctx, err
		}

		// Reset test state
		w.accessToken = ""
		w.hasValidToken = false
		w.registrationOptions = nil
		w.deviceFingerprint = "test-device-12348"

		return ctx, w.resetTestState(ctx)
	})
}

// Background step implementations
func (w *webauthnRegisterBeginTest) iHaveAValidUserAccount() error {
	return w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           w.user,
	})
}

func (w *webauthnRegisterBeginTest) iHaveAValidDeviceFingerprint(fingerprint string) error {
	w.deviceFingerprint = fingerprint
	return nil
}

func (w *webauthnRegisterBeginTest) iAmAuthenticatedWithAValidJWTToken() error {
	accessToken, err := sso.GetAccessTokenFor(w.ssoID, &w.Platform.SSO)
	if err != nil {
		return err
	}

	w.accessToken = accessToken
	w.hasValidToken = true

	_, err = w.Module.Auth.HandleSession(context.Background(), w.ssoID, dto.ClientInfo{
		DeviceFingerprint: w.deviceFingerprint,
	})

	return err
}

func (w *webauthnRegisterBeginTest) iHaveAlreadySetAPIN(pin string) error {
	pinHash, err := hash.HashingPassword(pin)
	if err != nil {
		return err
	}

	if err := w.PersistDB.SetUserPin(context.Background(), db.SetUserPinParams{
		SsoID:   w.ssoID,
		PinHash: sql.StringOrNull(pinHash),
	}); err != nil {
		return err
	}

	return w.PersistDB.AddPinToHistory(context.Background(), w.ssoID, pinHash, w.State.AuthConfig.TrackedPins)
}

// Registration begin step implementations
func (w *webauthnRegisterBeginTest) iHaveNotRegisteredAnyBiometricDeviceBefore() error {
	// No action needed - this is the default state
	return nil
}

func (w *webauthnRegisterBeginTest) iRequestToBeginWebAuthnRegistration() error {
	w.apiTest.Method = http.MethodPost
	w.apiTest.URL = "/api/v2/auth/biometric/register/begin"
	w.apiTest.SetHeader("Content-Type", "application/json")

	if w.hasValidToken {
		w.apiTest.SetHeader("Authorization", "Bearer "+w.accessToken)
	}

	if w.deviceFingerprint != "" {
		w.apiTest.SetHeader("X-Device-Fingerprint", w.deviceFingerprint)
	}

	w.apiTest.SendRequest()

	return nil
}

func (w *webauthnRegisterBeginTest) iShouldReceiveRegistrationOptions() error {
	if err := w.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	return w.apiTest.UnmarshalResponseBodyPath("data", &w.registrationOptions)
}

func (w *webauthnRegisterBeginTest) theResponseShouldContainAChallenge() error {
	if w.registrationOptions == nil {
		return fmt.Errorf("registration options are nil")
	}

	options, ok := w.registrationOptions["publicKey"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("publicKey options are not properly formatted")
	}

	challenge, exists := options["challenge"]
	if !exists {
		return fmt.Errorf("challenge not found in registration options")
	}

	challengeStr, ok := challenge.(string)
	if !ok || len(challengeStr) == 0 {
		return fmt.Errorf("invalid challenge format")
	}

	// Verify challenge is base64 encoded
	if _, err := base64.RawURLEncoding.DecodeString(challengeStr); err != nil {
		return fmt.Errorf("challenge is not properly base64 encoded: %v", err)
	}

	return nil
}

func (w *webauthnRegisterBeginTest) theResponseShouldContainUserInformation() error {
	if w.registrationOptions == nil {
		return fmt.Errorf("registration options are nil")
	}

	options, ok := w.registrationOptions["publicKey"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("user information not found in registration options")
	}

	user, exists := options["user"]
	if !exists {
		return fmt.Errorf("user information not found in registration options")
	}

	userMap, ok := user.(map[string]interface{})
	if !ok {
		return fmt.Errorf("user information is not properly formatted")
	}

	if _, exists := userMap["id"]; !exists {
		return fmt.Errorf("user ID not found")
	}

	if _, exists := userMap["name"]; !exists {
		return fmt.Errorf("user name not found")
	}

	return nil
}

func (w *webauthnRegisterBeginTest) theResponseShouldContainAllowedCredentialsParameters() error {
	if w.registrationOptions == nil {
		return fmt.Errorf("registration options are nil")
	}

	options, ok := w.registrationOptions["publicKey"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("pubKeyCredParams not found in registration options")
	}

	pubKeyCredParams, exists := options["pubKeyCredParams"]
	if !exists {
		return fmt.Errorf("pubKeyCredParams not found in registration options")
	}

	params, ok := pubKeyCredParams.([]interface{})
	if !ok || len(params) == 0 {
		return fmt.Errorf("pubKeyCredParams is not properly formatted or empty")
	}

	return nil
}

// Existing device scenario
func (w *webauthnRegisterBeginTest) iHaveAlreadyRegisteredABiometricDeviceOnThisDevice() error {
	device := map[string]interface{}{
		"id":                    uuid.New().String(),
		"user_sso_id":           w.ssoID,
		"device_id":             w.deviceFingerprint,
		"device_name":           "Test Device",
		"public_key":            base64.StdEncoding.EncodeToString([]byte("test-public-key")),
		"status":                constant.StatusActive,
		"biometric_set_at":      time.Now(),
		"credential_id":         base64.StdEncoding.EncodeToString([]byte("test-credential-id")),
		"sign_count":            1,
		"aaguid":                hex.EncodeToString([]byte("00000000000000000000000000000000")),
		"attestation_type":      "none",
		"user_present":          true,
		"user_verified":         true,
		"backup_eligible":       false,
		"backup_state":          false,
		"credential_created_at": time.Now(),
		"created_at":            time.Now(),
		"updated_at":            time.Now(),
	}

	return w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_biometric_devices",
		PrimaryKeyName: "id",
		Data:           device,
	})
}

func (w *webauthnRegisterBeginTest) theResponseShouldContainAnExcludeCredentialsListWithMyCurrentCredential() error {
	if w.registrationOptions == nil {
		return fmt.Errorf("registration options are nil")
	}

	options, ok := w.registrationOptions["publicKey"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("publicKey options are not properly formatted")
	}

	excludeCredentials, exists := options["excludeCredentials"]
	if !exists {
		return fmt.Errorf("excludeCredentials not found in registration options")
	}

	credentials, ok := excludeCredentials.([]interface{})
	if !ok || len(credentials) == 0 {
		return fmt.Errorf("excludeCredentials is not properly formatted or empty")
	}

	// Verify that at least one credential is excluded
	for _, cred := range credentials {
		credMap, ok := cred.(map[string]interface{})
		if !ok {
			continue
		}

		if _, exists := credMap["id"]; exists {
			return nil // Found at least one credential to exclude
		}
	}

	return fmt.Errorf("no valid credentials found in excludeCredentials list")
}

// Error scenarios
func (w *webauthnRegisterBeginTest) iDoNotHaveAValidJWTToken() error {
	w.hasValidToken = false
	w.accessToken = ""

	// Clear any existing session state to ensure completely unauthenticated request
	ctx := context.Background()
	if err := w.Module.Auth.ClearUserSessions(ctx, w.ssoID); err != nil {
		w.Logger.Warn(ctx, "Failed to clear user sessions during unauthenticated test setup", zap.Error(err))
		// Don't fail the test if clearing sessions fails, as the session might not exist
	}

	return nil
}

func (w *webauthnRegisterBeginTest) iShouldReceiveAnUnauthorizedError() error {
	return w.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

func (w *webauthnRegisterBeginTest) iShouldReceiveABadRequestError() error {
	return w.apiTest.AssertStatusCode(http.StatusBadRequest)
}

// Configuration validatio
func (w *webauthnRegisterBeginTest) theRegistrationOptionsShouldHaveProperTimeoutConfiguration() error {
	if w.registrationOptions == nil {
		return fmt.Errorf("registration options are nil")
	}

	options, ok := w.registrationOptions["publicKey"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("publicKey options are not properly formatted")
	}

	timeout, exists := options["timeout"]
	if !exists {
		return fmt.Errorf("timeout not found in registration options")
	}

	timeoutFloat, ok := timeout.(float64)
	if !ok {
		return fmt.Errorf("timeout is not a number")
	}

	// Timeout should be reasonable (between 30 seconds and 10 minutes in milliseconds)
	if timeoutFloat < 30000 || timeoutFloat > 600000 {
		return fmt.Errorf("timeout value %f is not within reasonable range", timeoutFloat)
	}

	return nil
}

func (w *webauthnRegisterBeginTest) theRegistrationOptionsShouldIncludeRelyingPartyInformation() error {
	if w.registrationOptions == nil {
		return fmt.Errorf("registration options are nil")
	}

	options, ok := w.registrationOptions["publicKey"].(map[string]interface{})
	if !ok {
		return fmt.Errorf("publicKey options are not properly formatted")
	}

	rp, exists := options["rp"]
	if !exists {
		return fmt.Errorf("relying party information not found in registration options")
	}

	rpMap, ok := rp.(map[string]interface{})
	if !ok {
		return fmt.Errorf("relying party information is not properly formatted")
	}

	if _, exists := rpMap["id"]; !exists {
		return fmt.Errorf("relying party ID not found")
	}

	if _, exists := rpMap["name"]; !exists {
		return fmt.Errorf("relying party name not found")
	}

	return nil
}

func (w *webauthnRegisterBeginTest) resetTestState(ctx context.Context) error {
	if err := w.webauthnSessionCache.InvalidateByPattern(ctx, fmt.Sprintf(constant.UserWebAuthnRegistrationSession,
		w.ssoID, "*")); err != nil {
		return err
	}

	if err := w.cacheService.InvalidateByPattern(ctx,
		fmt.Sprintf(constant.ResetPinOtpCacheKey, w.ssoID)); err != nil {
		return err
	}

	if err := w.attemptsCache.InvalidateByPattern(ctx, fmt.Sprintf(
		constant.UserAttemptsKeyPattern,
		w.ssoID,
		"*"),
	); err != nil {
		return err
	}

	if err := w.sessionCache.InvalidateByPattern(ctx, fmt.Sprintf(
		constant.UserSessionKeyPattern,
		w.ssoID,
		"*"),
	); err != nil {
		return err
	}

	if err := w.currentSession.InvalidateByPattern(ctx,
		fmt.Sprintf(constant.UserCurrentSessionKey, w.ssoID)); err != nil {
		return err
	}

	// Also clear the current session reference to ensure session is completely invalidated
	if err := w.currentSession.Delete(ctx, fmt.Sprintf(constant.UserCurrentSessionKey, w.ssoID)); err != nil {
		return err
	}

	// Clear all session-related patterns
	if err := w.sessionCache.InvalidateByPattern(ctx, fmt.Sprintf(
		constant.UserSessionSearchPattern,
		w.ssoID),
	); err != nil {
		return err
	}

	return w.lockCache.InvalidateByPattern(ctx, fmt.Sprintf(constant.UserLockKeyPattern, w.ssoID, "*"))
}
