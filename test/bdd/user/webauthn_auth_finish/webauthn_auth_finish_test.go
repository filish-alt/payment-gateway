package webauthauthfinish

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/redis"
	"paymentgateway/test"
	"strings"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type webauthnAuthFinishTest struct {
	test.Instance
	apiTest                    src.ApiTest
	pgxSeeder                  seed.DB
	user                       map[string]any
	deviceFingerprint          string
	ssoID                      string
	biometricDevice            dto.BiometricDevice
	authenticationResponse     protocol.CredentialAssertionResponse
	sessionKey                 string
	hasValidSession            bool
	hasValidAuthResponse       bool
	shouldHaveDeviceFingerprint bool
	sessionData                dto.SessionData
	initialSignCount           int32
	sessionCache               *redis.CacheService[dto.SessionData]
	webauthnSessionCache       *redis.CacheService[webauthn.SessionData]
}

func TestWebAuthnAuthFinish(t *testing.T) {
	w := &webauthnAuthFinishTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
		deviceFingerprint:           "test-device-12345",
		shouldHaveDeviceFingerprint: true,
		hasValidSession:             true,
		hasValidAuthResponse:        true,
		initialSignCount:            1,
	}

	var ok bool
	w.ssoID, ok = w.user["sso_id"].(string)
	if !ok {
		t.Fatalf("sso_id is not a string")
	}

	instance, cleanDB := test.Initiate("../../../../")
	w.Instance = instance
	w.Logger.Named("webauthn-auth-finish-test")
	w.pgxSeeder = &test.PgxSeeder{
		DB: w.Conn,
	}

	w.sessionCache = redis.NewCacheService[dto.SessionData](w.RedisClient, 30*time.Minute)
	w.webauthnSessionCache = redis.NewCacheService[webauthn.SessionData](w.RedisClient, 30*time.Minute)
	w.apiTest.InitializeServer(w.Server)
	w.apiTest.RunTest(t, "WebAuthn authentication finish test",
		&src.TestOptions{
			Paths: []string{
				"feature/webauthn_auth_finish.feature",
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

func (w *webauthnAuthFinishTest) InitializeScenario(ctx *godog.ScenarioContext) {
	// Background steps
	ctx.Step(`^I have a valid user account$`, w.iHaveAValidUserAccount)
	ctx.Step(`^I have an active biometric device registered$`, w.iHaveAnActiveBiometricDeviceRegistered)
	ctx.Step(`^I have started a WebAuthn authentication session$`, w.iHaveStartedAWebAuthnAuthenticationSession)

	// Success scenarios
	ctx.Step(`^I have a valid authentication response$`, w.iHaveAValidAuthenticationResponse)
	ctx.Step(`^I submit the authentication response$`, w.iSubmitTheAuthenticationResponse)
	ctx.Step(`^the WebAuthn authentication should complete successfully$`, w.theWebAuthnAuthenticationShouldCompleteSuccessfully)
	ctx.Step(`^I should receive authentication tokens$`, w.iShouldReceiveAuthenticationTokens)
	ctx.Step(`^the authentication tokens should be valid JWT tokens$`, w.theAuthenticationTokensShouldBeValidJWTTokens)
	ctx.Step(`^the device signature counter should be updated$`, w.theDeviceSignatureCounterShouldBeUpdated)

	// Session key scenarios
	ctx.Step(`^I have a valid session key from authentication begin$`, w.iHaveAValidSessionKeyFromAuthenticationBegin)
	ctx.Step(`^I submit the authentication response with session key$`, w.iSubmitTheAuthenticationResponseWithSessionKey)

	// Error scenarios
	ctx.Step(`^I do not have a valid authentication session$`, w.iDoNotHaveAValidAuthenticationSession)
	ctx.Step(`^I have an authentication response$`, w.iHaveAnAuthenticationResponse)
	ctx.Step(`^I should receive a session expired error$`, w.iShouldReceiveASessionExpiredError)
	ctx.Step(`^I have an invalid authentication response$`, w.iHaveAnInvalidAuthenticationResponse)
	ctx.Step(`^I should receive a signature verification error$`, w.iShouldReceiveASignatureVerificationError)
	ctx.Step(`^I submit the authentication response without device fingerprint$`, w.iSubmitTheAuthenticationResponseWithoutDeviceFingerprint)
	ctx.Step(`^I should receive a missing header error$`, w.iShouldReceiveAMissingHeaderError)
	ctx.Step(`^I have an authentication response from a different device$`, w.iHaveAnAuthenticationResponseFromADifferentDevice)
	ctx.Step(`^I should receive a device mismatch error$`, w.iShouldReceiveADeviceMismatchError)

	// Metadata update scenarios
	ctx.Step(`^the device last used timestamp should be updated$`, w.theDeviceLastUsedTimestampShouldBeUpdated)
	ctx.Step(`^the device signature counter should be incremented$`, w.theDeviceSignatureCounterShouldBeIncremented)

	// Replay attack scenarios
	ctx.Step(`^I have a previously used authentication response$`, w.iHaveAPreviouslyUsedAuthenticationResponse)
	ctx.Step(`^I should receive a replay attack error$`, w.iShouldReceiveAReplayAttackError)
	ctx.Step(`^the signature counter should not be accepted$`, w.theSignatureCounterShouldNotBeAccepted)

	// Device status scenarios
	ctx.Step(`^my biometric device has been deactivated$`, w.myBiometricDeviceHasBeenDeactivated)
	ctx.Step(`^I should receive a device not active error$`, w.iShouldReceiveADeviceNotActiveError)

	// Session creation scenarios
	ctx.Step(`^a new user session should be created$`, w.aNewUserSessionShouldBeCreated)
	ctx.Step(`^the session should have proper security attributes$`, w.theSessionShouldHaveProperSecurityAttributes)
	ctx.Step(`^the session should be associated with the correct user and device$`, w.theSessionShouldBeAssociatedWithTheCorrectUserAndDevice)

	// Cleanup
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := w.PersistDB.TruncateTable(context.Background(), w.Logger,
			[]string{"users", "user_biometric_devices"})
		if err != nil {
			w.Logger.Error(ctx, "error while truncating tables", zap.Error(err))
			return ctx, err
		}

		// Reset test state
		w.biometricDevice = dto.BiometricDevice{}
		w.authenticationResponse = protocol.CredentialAssertionResponse{}
		w.sessionKey = ""
		w.hasValidSession = true
		w.hasValidAuthResponse = true
		w.deviceFingerprint = "test-device-12345"
		w.shouldHaveDeviceFingerprint = true
		w.sessionData = dto.SessionData{}
		w.initialSignCount = 1

		return ctx, w.resetTestState(ctx)
	})
}

// Background step implementations
func (w *webauthnAuthFinishTest) iHaveAValidUserAccount() error {
	return w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           w.user,
	})
}

func (w *webauthnAuthFinishTest) iHaveAnActiveBiometricDeviceRegistered() error {
	deviceID := uuid.New().String()
	credentialID := base64.StdEncoding.EncodeToString([]byte("test-credential-id"))
	
	device := map[string]interface{}{
		"id":                     deviceID,
		"user_sso_id":           w.ssoID,
		"device_id":             w.deviceFingerprint,
		"device_name":           "Test Device",
		"public_key":            "test-public-key",
		"status":                constant.StatusActive,
		"biometric_set_at":      time.Now().Add(-1 * time.Hour),
		"credential_id":         credentialID,
		"sign_count":            w.initialSignCount,
		"aaguid":                "test-aaguid",
		"attestation_type":      "none",
		"user_present":          true,
		"user_verified":         true,
		"backup_eligible":       false,
		"backup_state":          false,
		"credential_created_at": time.Now().Add(-1 * time.Hour),
		"created_at":            time.Now().Add(-1 * time.Hour),
		"updated_at":            time.Now().Add(-1 * time.Hour),
	}

	// Store device info for later use
	w.biometricDevice = dto.BiometricDevice{
		ID:               uuid.MustParse(deviceID),
		DeviceName:       "Test Device",
		DeviceID:         w.deviceFingerprint,
		PublicKey:        "test-public-key",
		Status:           constant.StatusActive,
		CredentialID:     credentialID,
		SignCount:        w.initialSignCount,
	}

	return w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_biometric_devices",
		PrimaryKeyName: "id",
		Data:           device,
	})
}

func (w *webauthnAuthFinishTest) iHaveStartedAWebAuthnAuthenticationSession() error {
	if !w.hasValidSession {
		return nil // Skip session creation for invalid session scenarios
	}

	// Create a mock WebAuthn session data
	challenge := protocol.URLEncodedBase64("test-challenge-string")
	sessionData := webauthn.SessionData{
		Challenge:         challenge.String(),
		UserID:           []byte(w.ssoID),
		AllowedCredentialIDs: [][]byte{
			[]byte("test-credential-id"),
		},
		UserVerification: protocol.VerificationRequired,
	}

	w.sessionKey = fmt.Sprintf("webauthn_auth_session:%s:%s", w.ssoID, w.deviceFingerprint)
	
	return w.webauthnSessionCache.Set(context.Background(), w.sessionKey, &sessionData)
}

// Success scenarios
func (w *webauthnAuthFinishTest) iHaveAValidAuthenticationResponse() error {
	if !w.hasValidAuthResponse {
		return nil
	}

	// Create a mock valid authentication response
	w.authenticationResponse = protocol.CredentialAssertionResponse{
		PublicKeyCredential: protocol.PublicKeyCredential{
			Credential: protocol.Credential{
				ID:   "test-credential-id",
				Type: "public-key",
			},
			RawID: protocol.URLEncodedBase64([]byte("test-credential-id")),
		},
		AssertionResponse: protocol.AuthenticatorAssertionResponse{
			AuthenticatorData: protocol.URLEncodedBase64("mock-authenticator-data"),
			Signature:         protocol.URLEncodedBase64("mock-signature"),
			UserHandle:        protocol.URLEncodedBase64(w.ssoID),
		},
	}

	return nil
}

func (w *webauthnAuthFinishTest) iSubmitTheAuthenticationResponse() error {
	w.apiTest.Method = http.MethodPost
	w.apiTest.URL = "/api/v2/auth/biometric/login/finish"
	w.apiTest.SetHeader("Content-Type", "application/json")
	
	if w.shouldHaveDeviceFingerprint {
		w.apiTest.SetHeader("X-Device-Fingerprint", w.deviceFingerprint)
	}

	requestBody := map[string]interface{}{
		"id":       w.authenticationResponse.ID,
		"rawId":    w.authenticationResponse.RawID,
		"type":     w.authenticationResponse.Type,
		"response": map[string]interface{}{
			"authenticatorData": w.authenticationResponse.AssertionResponse.AuthenticatorData,
			"clientDataJSON":    w.authenticationResponse.AssertionResponse.ClientDataJSON,
			"signature":         w.authenticationResponse.AssertionResponse.Signature,
			"userHandle":        w.authenticationResponse.AssertionResponse.UserHandle,
		},
	}

	if w.sessionKey != "" {
		requestBody["sessionKey"] = w.sessionKey
	}

	body, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	w.apiTest.Body = string(body)
	w.apiTest.SendRequest()
	return nil
}

func (w *webauthnAuthFinishTest) theWebAuthnAuthenticationShouldCompleteSuccessfully() error {
	return w.apiTest.AssertStatusCode(http.StatusOK)
}

func (w *webauthnAuthFinishTest) iShouldReceiveAuthenticationTokens() error {
	return w.apiTest.UnmarshalResponseBodyPath("data", &w.sessionData)
}

func (w *webauthnAuthFinishTest) theAuthenticationTokensShouldBeValidJWTTokens() error {
	if w.sessionData.SessionToken == "" {
		return fmt.Errorf("session token is empty")
	}
	
	// Basic JWT format validation (should have 3 parts separated by dots)
	sessionParts := len(strings.Split(w.sessionData.SessionToken, "."))
	
	if sessionParts != 3 {
		return fmt.Errorf("session token is not a valid JWT format")
	}
	
	return nil
}

func (w *webauthnAuthFinishTest) theDeviceSignatureCounterShouldBeUpdated() error {
	// Query the database to check if signature count was updated
	var signCount int32
	err := w.Conn.QueryRow(context.Background(),
		"SELECT sign_count FROM user_biometric_devices WHERE id = $1",
		w.biometricDevice.ID).Scan(&signCount)
	if err != nil {
		return fmt.Errorf("failed to query sign count: %v", err)
	}
	
	if signCount <= w.initialSignCount {
		return fmt.Errorf("sign count was not updated, expected > %d, got %d", w.initialSignCount, signCount)
	}
	
	return nil
}

// Session key scenarios
func (w *webauthnAuthFinishTest) iHaveAValidSessionKeyFromAuthenticationBegin() error {
	return w.iHaveStartedAWebAuthnAuthenticationSession()
}

func (w *webauthnAuthFinishTest) iSubmitTheAuthenticationResponseWithSessionKey() error {
	return w.iSubmitTheAuthenticationResponse()
}

// Error scenarios
func (w *webauthnAuthFinishTest) iDoNotHaveAValidAuthenticationSession() error {
	w.hasValidSession = false
	w.sessionKey = ""
	return nil
}

func (w *webauthnAuthFinishTest) iHaveAnAuthenticationResponse() error {
	w.hasValidAuthResponse = false
	return w.iHaveAValidAuthenticationResponse()
}

func (w *webauthnAuthFinishTest) iShouldReceiveASessionExpiredError() error {
	return w.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

func (w *webauthnAuthFinishTest) iHaveAnInvalidAuthenticationResponse() error {
	w.hasValidAuthResponse = false
	
	// Create invalid authentication response
	w.authenticationResponse = protocol.CredentialAssertionResponse{
		PublicKeyCredential: protocol.PublicKeyCredential{
			Credential: protocol.Credential{
				ID:   "invalid-credential-id",
				Type: "public-key",
			},
			RawID: protocol.URLEncodedBase64([]byte("invalid-credential-id")),
		},
		AssertionResponse: protocol.AuthenticatorAssertionResponse{
			AuthenticatorData: protocol.URLEncodedBase64("invalid-authenticator-data"),
			Signature:         protocol.URLEncodedBase64("invalid-signature"),
			UserHandle:        protocol.URLEncodedBase64("invalid-user"),
		},
	}
	
	return nil
}

func (w *webauthnAuthFinishTest) iShouldReceiveASignatureVerificationError() error {
	return w.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

func (w *webauthnAuthFinishTest) iSubmitTheAuthenticationResponseWithoutDeviceFingerprint() error {
	w.shouldHaveDeviceFingerprint = false
	return w.iSubmitTheAuthenticationResponse()
}

func (w *webauthnAuthFinishTest) iShouldReceiveAMissingHeaderError() error {
	return w.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (w *webauthnAuthFinishTest) iHaveAnAuthenticationResponseFromADifferentDevice() error {
	// Change device fingerprint to simulate different device
	w.deviceFingerprint = "different-device-99999"
	return w.iHaveAValidAuthenticationResponse()
}

func (w *webauthnAuthFinishTest) iShouldReceiveADeviceMismatchError() error {
	return w.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

// Metadata update scenarios
func (w *webauthnAuthFinishTest) theDeviceLastUsedTimestampShouldBeUpdated() error {
	var updatedAt time.Time
	err := w.Conn.QueryRow(context.Background(),
		"SELECT updated_at FROM user_biometric_devices WHERE id = $1",
		w.biometricDevice.ID).Scan(&updatedAt)
	if err != nil {
		return fmt.Errorf("failed to query updated_at: %v", err)
	}
	
	// Check if timestamp was updated recently (within last minute)
	if time.Since(updatedAt) > time.Minute {
		return fmt.Errorf("device timestamp was not updated recently")
	}
	
	return nil
}

func (w *webauthnAuthFinishTest) theDeviceSignatureCounterShouldBeIncremented() error {
	return w.theDeviceSignatureCounterShouldBeUpdated()
}

// Replay attack scenarios
func (w *webauthnAuthFinishTest) iHaveAPreviouslyUsedAuthenticationResponse() error {
	// First update the device with a higher sign count
	_, err := w.Conn.Exec(context.Background(),
		"UPDATE user_biometric_devices SET sign_count = $1 WHERE id = $2",
		w.initialSignCount+5, w.biometricDevice.ID)
	if err != nil {
		return err
	}
	
	// Create authentication response with old/lower sign count
	return w.iHaveAValidAuthenticationResponse()
}

func (w *webauthnAuthFinishTest) iShouldReceiveAReplayAttackError() error {
	return w.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

func (w *webauthnAuthFinishTest) theSignatureCounterShouldNotBeAccepted() error {
	// Verify that sign count was not updated
	var signCount int32
	err := w.Conn.QueryRow(context.Background(),
		"SELECT sign_count FROM user_biometric_devices WHERE id = $1",
		w.biometricDevice.ID).Scan(&signCount)
	if err != nil {
		return fmt.Errorf("failed to query sign count: %v", err)
	}
	
	if signCount != w.initialSignCount+5 {
		return fmt.Errorf("sign count should remain unchanged at %d, got %d", w.initialSignCount+5, signCount)
	}
	
	return nil
}

// Device status scenarios
func (w *webauthnAuthFinishTest) myBiometricDeviceHasBeenDeactivated() error {
	_, err := w.Conn.Exec(context.Background(),
		"UPDATE user_biometric_devices SET status = $1 WHERE id = $2",
		constant.StatusInactive, w.biometricDevice.ID)
	return err
}

func (w *webauthnAuthFinishTest) iShouldReceiveADeviceNotActiveError() error {
	return w.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

// Session creation scenarios
func (w *webauthnAuthFinishTest) aNewUserSessionShouldBeCreated() error {
	// Check if a session was created in the session cache or database
	sessionKey := fmt.Sprintf("user_session:%s", w.ssoID)
	session, err := w.sessionCache.Get(context.Background(), sessionKey)
	if err != nil {
		return fmt.Errorf("failed to check session existence: %v", err)
	}
	
	if session == nil {
		return fmt.Errorf("user session was not created")
	}
	
	return nil
}

func (w *webauthnAuthFinishTest) theSessionShouldHaveProperSecurityAttributes() error {
	sessionKey := fmt.Sprintf("user_session:%s", w.ssoID)
	sessionData, err := w.sessionCache.Get(context.Background(), sessionKey)
	if err != nil {
		return fmt.Errorf("failed to get session data: %v", err)
	}
	
	// SessionData doesn't have UserID field, just check it exists and has valid token
	if sessionData == nil {
		return fmt.Errorf("session data is nil")
	}
	
	if sessionData.SessionToken == "" {
		return fmt.Errorf("session token is empty")
	}
	
	if sessionData.ClientInfo.DeviceFingerprint != w.deviceFingerprint {
		return fmt.Errorf("session device fingerprint mismatch")
	}
	
	return nil
}

func (w *webauthnAuthFinishTest) theSessionShouldBeAssociatedWithTheCorrectUserAndDevice() error {
	return w.theSessionShouldHaveProperSecurityAttributes()
}

func (w *webauthnAuthFinishTest) resetTestState(ctx context.Context) error {
	// Clear any cached sessions
	if err := w.sessionCache.InvalidateByPattern(ctx, fmt.Sprintf("user_session:%s*", w.ssoID)); err != nil {
		return err
	}
	
	return w.webauthnSessionCache.InvalidateByPattern(ctx, fmt.Sprintf("webauthn_auth_session:%s*", w.ssoID))
}
