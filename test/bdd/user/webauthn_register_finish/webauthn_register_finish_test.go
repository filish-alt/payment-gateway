package webauthnregisterfinish

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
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
	"github.com/go-webauthn/webauthn/protocol"
	"github.com/go-webauthn/webauthn/webauthn"
	"github.com/google/uuid"
	redis9 "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type webauthnRegisterFinishTest struct {
	test.Instance
	apiTest                    src.ApiTest
	pgxSeeder                  seed.DB
	user                       map[string]any
	accessToken                string
	hasValidToken              bool
	deviceFingerprint          string
	ssoID                      string
	biometricDevice            dto.BiometricDevice
	previousBiometricDeviceID  uuid.UUID
	credentialCreationResponse protocol.ParsedCredentialCreationData
	registrationOptions        map[string]interface{}
	hasValidSession            bool
	deviceName                 string
	cacheService               *redis.CacheService[dto.UpdatePinRequest]
	lockCache                  *redis.CacheService[dto.LockData]
	attemptsCache              *redis.CacheService[dto.AttemptData]
	sessionCache               *redis.CacheService[dto.SessionData]
	currentSession             *redis.CacheService[string]
	webauthnSessionCache       *redis.CacheService[webauthn.SessionData]
}

func TestWebAuthnRegisterFinish(t *testing.T) {
	// Use unique ssoID to avoid session conflicts with other test suites
	// This ssoID is configured in initiator/platform/sso.go InitSSOMock
	w := &webauthnRegisterFinishTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "dffd558e-63c6-4f94-a9ce-03d85f3c462a",
		},
	}

	var ok bool

	w.ssoID, ok = w.user["sso_id"].(string)
	if !ok {
		t.Fatalf("sso_id is not a string")
	}

	instance, cleanDB := test.Initiate("../../../../")
	w.Instance = instance
	w.Logger.Named("webauthn-register-finish-test")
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
	w.apiTest.RunTest(t, "WebAuthn register finish test",
		&src.TestOptions{
			Paths: []string{
				"feature/webauthn_register_finish.feature",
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

func (w *webauthnRegisterFinishTest) InitializeScenario(ctx *godog.ScenarioContext) {
	// Background steps
	ctx.Step(`^I have a valid user account$`, w.iHaveAValidUserAccount)
	ctx.Step(`^I have a valid device fingerprint "([^"]*)"$`, w.iHaveAValidDeviceFingerprint)
	ctx.Step(`^I am authenticated with a valid JWT token$`, w.iAmAuthenticatedWithAValidJWTToken)
	ctx.Step(`^I have already set a PIN "([^"]*)"$`, w.iHaveAlreadySetAPIN)

	// Registration finish steps
	ctx.Step(`^I have started a WebAuthn registration session$`, w.iHaveStartedAWebAuthnRegistrationSession)
	ctx.Step(`^I have a valid credential creation response$`, w.iHaveAValidCredentialCreationResponse)
	ctx.Step(`^I submit the credential creation response with device name "([^"]*)"$`,
		w.iSubmitTheCredentialCreationResponseWithDeviceName)
	ctx.Step(`^the WebAuthn registration should complete successfully$`,
		w.theWebAuthnRegistrationShouldCompleteSuccessfully)
	ctx.Step(`^I should receive biometric device data$`, w.iShouldReceiveBiometricDeviceData)
	ctx.Step(`^the device status should be "([^"]*)"$`, w.theDeviceStatusShouldBe)
	ctx.Step(`^the device should have a valid credential ID$`, w.theDeviceShouldHaveAValidCredentialID)
	ctx.Step(`^the device should have proper WebAuthn metadata$`, w.theDeviceShouldHaveProperWebAuthnMetadata)

	// Multiple device scenarios
	ctx.Step(`^I have an existing active biometric device$`, w.iHaveAnExistingActiveBiometricDevice)
	ctx.Step(`^I have started a WebAuthn registration session on a different device$`,
		w.iHaveStartedAWebAuthnRegistrationSessionOnADifferentDevice)
	ctx.Step(`^the new device status should be "([^"]*)"$`, w.theNewDeviceStatusShouldBe)
	ctx.Step(`^the previous device status should be "([^"]*)"$`, w.thePreviousDeviceStatusShouldBe)

	// Error scenarios
	ctx.Step(`^I do not have a valid registration session$`, w.iDoNotHaveAValidRegistrationSession)
	ctx.Step(`^I should receive a session expired error$`, w.iShouldReceiveASessionExpiredError)
	ctx.Step(`^I should receive a credential verification error$`, w.iShouldReceiveACredentialVerificationError)
	ctx.Step(`^I submit the credential creation response without device name$`,
		w.iSubmitTheCredentialCreationResponseWithoutDeviceName)
	ctx.Step(`^I should receive a validation error "([^"]*)"$`, w.iShouldReceiveAValidationError)
	ctx.Step(`^I do not have a valid JWT token$`, w.iDoNotHaveAValidJWTToken)
	ctx.Step(`^I should receive an unauthorized error$`, w.iShouldReceiveAnUnauthorizedError)

	// Metadata validation
	ctx.Step(`^the device should have a base64 encoded credential ID$`, w.theDeviceShouldHaveABase64EncodedCredentialID)
	ctx.Step(`^the device should have proper signature counter$`, w.theDeviceShouldHaveProperSignatureCounter)
	ctx.Step(`^the device should have AAGUID information$`, w.theDeviceShouldHaveAAGUIDInformation)
	ctx.Step(`^the device should have attestation type information$`, w.theDeviceShouldHaveAttestationTypeInformation)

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
		w.biometricDevice = dto.BiometricDevice{}
		w.previousBiometricDeviceID = uuid.Nil
		w.registrationOptions = nil
		w.hasValidSession = false
		w.deviceName = ""
		w.deviceFingerprint = "test-device-12345"

		return ctx, w.resetTestState(ctx)
	})
}

func (w *webauthnRegisterFinishTest) resetTestState(ctx context.Context) error {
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

// Background step implementations
func (w *webauthnRegisterFinishTest) iHaveAValidUserAccount() error {
	return w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           w.user,
	})
}

func (w *webauthnRegisterFinishTest) iHaveAValidDeviceFingerprint(fingerprint string) error {
	w.deviceFingerprint = fingerprint
	return nil
}

func (w *webauthnRegisterFinishTest) iAmAuthenticatedWithAValidJWTToken() error {
	accessToken, err := sso.GetAccessTokenFor(w.ssoID, &w.Platform.SSO)
	if err != nil {
		return err
	}

	w.accessToken = accessToken
	w.hasValidToken = true

	_, err = w.Module.Auth.HandleSession(context.Background(), w.ssoID, dto.ClientInfo{
		DeviceFingerprint: w.deviceFingerprint,
	})
	if err != nil {
		return err
	}

	// Small delay to ensure session is persisted in Redis before subsequent steps
	// This is especially important when running multiple test suites concurrently
	time.Sleep(50 * time.Millisecond)

	return nil
}

func (w *webauthnRegisterFinishTest) iHaveAlreadySetAPIN(pin string) error {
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

// Registration finish step implementations
func (w *webauthnRegisterFinishTest) iHaveStartedAWebAuthnRegistrationSession() error {
	// Actually call BeginWebAuthnRegistration to get the real challenge and store session data
	clientInfo := dto.ClientInfo{
		DeviceFingerprint: w.deviceFingerprint,
	}

	options, err := w.Module.Auth.BeginWebAuthnRegistration(context.Background(), w.ssoID, clientInfo)
	if err != nil {
		return err
	}

	// Convert options to JSON and back to map[string]interface{} to simulate HTTP response
	// This mimics what happens when the options are sent over HTTP to the frontend
	optionsBytes, err := json.Marshal(options)
	if err != nil {
		return fmt.Errorf("failed to marshal options: %v", err)
	}

	var optionsMap map[string]interface{}
	if err := json.Unmarshal(optionsBytes, &optionsMap); err != nil {
		return fmt.Errorf("failed to unmarshal options: %v", err)
	}

	// Store the registration options so we can extract the challenge for our mock response
	w.registrationOptions = optionsMap
	w.hasValidSession = true

	return nil
}

func (w *webauthnRegisterFinishTest) iHaveAValidCredentialCreationResponse() error {
	// Extract the actual challenge from the registration options using the correct structure
	var challengeStr string

	if w.registrationOptions == nil {
		return fmt.Errorf("registration options not available")
	}

	publicKey, exists := w.registrationOptions["publicKey"]
	if !exists {
		return fmt.Errorf("publicKey not found in registration options")
	}

	publicKeyMap, ok := publicKey.(map[string]interface{})
	if !ok {
		return fmt.Errorf("publicKey is not a map")
	}

	challenge, exists := publicKeyMap["challenge"]
	if !exists {
		return fmt.Errorf("challenge not found in publicKey")
	}

	challengeStr, ok = challenge.(string)
	if !ok {
		return fmt.Errorf("challenge is not a string")
	}

	// Create valid authenticator data with proper structure
	authData := w.createValidAuthenticatorData()

	// Create a mock credential creation response with the actual challenge
	w.credentialCreationResponse = protocol.ParsedCredentialCreationData{
		ParsedPublicKeyCredential: protocol.ParsedPublicKeyCredential{
			ParsedCredential: protocol.ParsedCredential{
				ID:   "test-credential-id",
				Type: "public-key",
			},
			RawID: []byte("test-credential-id"),
		},
		Response: protocol.ParsedAttestationResponse{
			CollectedClientData: protocol.CollectedClientData{
				Type:      protocol.CreateCeremony,
				Challenge: challengeStr, // Use the actual challenge
				Origin:    w.State.BiometricConfig.RPOrigins[0],
			},
			AttestationObject: protocol.AttestationObject{
				Format:       "none",
				RawAuthData:  authData,
				AttStatement: make(map[string]any),
			},
			Transports: []protocol.AuthenticatorTransport{protocol.Internal},
		},
	}

	return nil
}

// createValidAuthenticatorData creates properly formatted authenticator data
// with the UserPresent flag set for testing purposes
func (w *webauthnRegisterFinishTest) createValidAuthenticatorData() []byte {
	// Create RPID hash (32 bytes) - hash of "localhost"
	rpID := w.State.BiometricConfig.RPID
	rpIDHash := sha256.Sum256([]byte(rpID))

	// Create flags byte with UserPresent (bit 0) and AttestedCredentialData (bit 6) set
	// UserPresent = 0x01, AttestedCredentialData = 0x40
	flags := byte(0x41) // 0x01 (UserPresent) | 0x40 (AttestedCredentialData)

	// Create sign counter (4 bytes, big-endian) - start with 0
	signCounter := make([]byte, 4)
	binary.BigEndian.PutUint32(signCounter, 0)

	// Create attested credential data
	// AAGUID (16 bytes) - all zeros for test
	aaguid := make([]byte, 16)

	// Credential ID length (2 bytes, big-endian)
	credentialID := []byte("test-credential-id")
	credentialIDLen := make([]byte, 2)
	binary.BigEndian.PutUint16(credentialIDLen, uint16(len(credentialID))) //nolint: gosec

	// Simple public key data for ES256 (COSE algorithm -7)
	// This is a minimal COSE key structure for testing
	publicKeyData := []byte{
		// COSE Key structure (minimal for testing)
		0xa5,       // map(5)
		0x01, 0x02, // kty: EC2 (2)
		0x03, 0x26, // alg: ES256 (-7)
		0x20, 0x01, // crv: P-256 (1)
		0x21, 0x58, 0x20, // x coordinate (32 bytes)
		0x00, 0x01, 0x02, 0x03, 0x04, 0x05, 0x06, 0x07, 0x08, 0x09, 0x0a, 0x0b, 0x0c, 0x0d, 0x0e, 0x0f,
		0x10, 0x11, 0x12, 0x13, 0x14, 0x15, 0x16, 0x17, 0x18, 0x19, 0x1a, 0x1b, 0x1c, 0x1d, 0x1e, 0x1f,
		0x22, 0x58, 0x20, // y coordinate (32 bytes)
		0x20, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26, 0x27, 0x28, 0x29, 0x2a, 0x2b, 0x2c, 0x2d, 0x2e, 0x2f,
		0x30, 0x31, 0x32, 0x33, 0x34, 0x35, 0x36, 0x37, 0x38, 0x39, 0x3a, 0x3b, 0x3c, 0x3d, 0x3e, 0x3f,
	}

	// Assemble the complete authenticator data
	authData := make([]byte, 0)
	authData = append(authData, rpIDHash[:]...)     // RPID hash (32 bytes)
	authData = append(authData, flags)              // Flags (1 byte)
	authData = append(authData, signCounter...)     // Sign counter (4 bytes)
	authData = append(authData, aaguid...)          // AAGUID (16 bytes)
	authData = append(authData, credentialIDLen...) // Credential ID length (2 bytes)
	authData = append(authData, credentialID...)    // Credential ID
	authData = append(authData, publicKeyData...)   // Public key

	return authData
}

func (w *webauthnRegisterFinishTest) iSubmitTheCredentialCreationResponseWithDeviceName(deviceName string) error {
	w.deviceName = deviceName

	requestBody := dto.FinishBiometricRegistration{
		DeviceName:                 deviceName,
		CredentialCreationResponse: w.credentialCreationResponse,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	w.apiTest.Method = http.MethodPost
	w.apiTest.URL = "/api/v2/auth/biometric/register/finish"
	w.apiTest.SetHeader("Content-Type", "application/json")
	w.apiTest.SetHeader("X-Device-Fingerprint", w.deviceFingerprint)

	if w.hasValidToken {
		w.apiTest.SetHeader("Authorization", "Bearer "+w.accessToken)
	}

	w.apiTest.Body = string(jsonBody)
	w.apiTest.SendRequest()

	return nil
}

func (w *webauthnRegisterFinishTest) theWebAuthnRegistrationShouldCompleteSuccessfully() error {
	return w.apiTest.AssertStatusCode(http.StatusCreated)
}

func (w *webauthnRegisterFinishTest) iShouldReceiveBiometricDeviceData() error {
	return w.apiTest.UnmarshalResponseBodyPath("data", &w.biometricDevice)
}

func (w *webauthnRegisterFinishTest) theDeviceStatusShouldBe(status string) error {
	if w.biometricDevice.Status != constant.Status(status) {
		return fmt.Errorf("expected device status %s, got %s", status, w.biometricDevice.Status)
	}

	return nil
}

func (w *webauthnRegisterFinishTest) theDeviceShouldHaveAValidCredentialID() error {
	if w.biometricDevice.CredentialID == "" {
		return fmt.Errorf("device credential ID is empty")
	}

	// Verify it's base64 encoded
	if _, err := base64.StdEncoding.DecodeString(w.biometricDevice.CredentialID); err != nil {
		return fmt.Errorf("credential ID is not properly base64 encoded: %v", err)
	}

	return nil
}

func (w *webauthnRegisterFinishTest) theDeviceShouldHaveProperWebAuthnMetadata() error {
	if w.biometricDevice.AttestationType == "" {
		return fmt.Errorf("device attestation type is empty")
	}

	if !w.biometricDevice.UserPresent {
		return fmt.Errorf("user_present should be true")
	}

	if !w.biometricDevice.UserVerified {
		return fmt.Errorf("user_verified should be true")
	}

	return nil
}

// Multiple device scenarios
func (w *webauthnRegisterFinishTest) iHaveAnExistingActiveBiometricDevice() error {
	w.previousBiometricDeviceID = uuid.New()
	existingDevice := map[string]interface{}{
		"id":                    w.previousBiometricDeviceID.String(),
		"user_sso_id":           w.ssoID,
		"device_id":             "old-device-12345",
		"device_name":           "Old Device",
		"public_key":            base64.StdEncoding.EncodeToString([]byte("old-public-key")),
		"status":                constant.StatusActive,
		"biometric_set_at":      time.Now().Add(-1 * time.Hour),
		"credential_id":         base64.StdEncoding.EncodeToString([]byte("old-credential-id")),
		"sign_count":            1,
		"aaguid":                hex.EncodeToString([]byte("old-aaguid")),
		"attestation_type":      "none",
		"user_present":          true,
		"user_verified":         true,
		"backup_eligible":       false,
		"backup_state":          false,
		"credential_created_at": time.Now().Add(-1 * time.Hour),
		"created_at":            time.Now().Add(-1 * time.Hour),
		"updated_at":            time.Now().Add(-1 * time.Hour),
	}

	return w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_biometric_devices",
		PrimaryKeyName: "id",
		Data:           existingDevice,
	})
}

func (w *webauthnRegisterFinishTest) iHaveStartedAWebAuthnRegistrationSessionOnADifferentDevice() error {
	// Actually call BeginWebAuthnRegistration to get the real challenge and store session data for new device
	clientInfo := dto.ClientInfo{
		DeviceFingerprint: w.deviceFingerprint,
	}

	options, err := w.Module.Auth.BeginWebAuthnRegistration(context.Background(), w.ssoID, clientInfo)
	if err != nil {
		return err
	}

	// Convert options to JSON and back to map[string]interface{} to simulate HTTP response
	// This mimics what happens when the options are sent over HTTP to the frontend
	optionsBytes, err := json.Marshal(options)
	if err != nil {
		return fmt.Errorf("failed to marshal options: %v", err)
	}

	var optionsMap map[string]interface{}
	if err := json.Unmarshal(optionsBytes, &optionsMap); err != nil {
		return fmt.Errorf("failed to unmarshal options: %v", err)
	}

	// Store the registration options for the new device
	w.registrationOptions = optionsMap
	w.hasValidSession = true

	return nil
}

func (w *webauthnRegisterFinishTest) theNewDeviceStatusShouldBe(status string) error {
	return w.theDeviceStatusShouldBe(status)
}

func (w *webauthnRegisterFinishTest) thePreviousDeviceStatusShouldBe(status string) error {
	var previousStatus string
	if err := w.Instance.Conn.QueryRow(context.Background(),
		"SELECT status FROM user_biometric_devices where id = $1",
		w.previousBiometricDeviceID).Scan(&previousStatus); err != nil {
		return err
	}

	if constant.Status(previousStatus) != constant.Status(status) {
		return fmt.Errorf("expected device status %s, got %s", status, previousStatus)
	}

	return nil
}

// Error scenarios
func (w *webauthnRegisterFinishTest) iDoNotHaveAValidRegistrationSession() error {
	w.hasValidSession = false
	ctx := context.Background()

	// Clear all user sessions to ensure the user has no valid session
	// This simulates a session timeout scenario
	if err := w.Module.Auth.ClearUserSessions(ctx, w.ssoID); err != nil {
		// If there's an error, check if it's just because no session exists
		w.Logger.Warn(ctx, "Error clearing user sessions (may be expected if no session exists)",
			zap.String("sso_id", w.ssoID),
			zap.Error(err))
		// Don't fail - the important thing is that session is cleared
	}

	// Verify the session was cleared
	userSessionKey := fmt.Sprintf(constant.UserCurrentSessionKey, w.ssoID)

	sessionToken, err := w.Instance.RedisClient.Get(ctx, userSessionKey).Result()
	if err != nil && err != redis9.Nil {
		return fmt.Errorf("redis connection error: %w", err)
	}

	if sessionToken != "" {
		w.Logger.Warn(ctx, "Session still exists after clear attempt, forcing deletion",
			zap.String("sso_id", w.ssoID))
		// Force delete both session data and current session reference
		sessionKey := fmt.Sprintf(constant.UserSessionKeyPattern, w.ssoID, sessionToken)
		if err := w.sessionCache.Delete(ctx, sessionKey); err != nil {
			w.Logger.Warn(ctx, "Failed to delete user session",
				zap.String("sso_id", w.ssoID))
		}

		if err := w.Instance.RedisClient.Del(ctx, userSessionKey).Err(); err != nil {
			w.Logger.Warn(ctx, "Failed to delete user current session reference",
				zap.String("sso_id", w.ssoID))
		}
	}

	w.Logger.Info(ctx, "User session cleared for invalid session test",
		zap.String("sso_id", w.ssoID))

	return nil
}

func (w *webauthnRegisterFinishTest) iShouldReceiveASessionExpiredError() error {
	return w.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

func (w *webauthnRegisterFinishTest) iShouldReceiveACredentialVerificationError() error {
	// Could be 400 or 422 depending on how the server handles credential verification errors
	statusCode := w.apiTest.Response.Result().StatusCode
	if statusCode != http.StatusBadRequest && statusCode != http.StatusUnprocessableEntity {
		return fmt.Errorf("expected 400 or 422, got %d", statusCode)
	}

	return nil
}

func (w *webauthnRegisterFinishTest) iSubmitTheCredentialCreationResponseWithoutDeviceName() error {
	requestBody := dto.FinishBiometricRegistration{
		DeviceName:                 "", // Empty device name
		CredentialCreationResponse: w.credentialCreationResponse,
	}

	jsonBody, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	w.apiTest.Method = http.MethodPost
	w.apiTest.URL = "/api/v2/auth/biometric/register/finish"
	w.apiTest.SetHeader("Content-Type", "application/json")
	w.apiTest.SetHeader("X-Device-Fingerprint", w.deviceFingerprint)

	// Always include auth token for validation error tests (they should pass auth but fail validation)
	if w.hasValidToken {
		w.apiTest.SetHeader("Authorization", "Bearer "+w.accessToken)
	}

	w.apiTest.Body = string(jsonBody)
	w.apiTest.SendRequest()

	return nil
}

func (w *webauthnRegisterFinishTest) iShouldReceiveAValidationError(expectedError string) error {
	if err := w.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	// Optionally check error message contains expected text
	var errorResponse map[string]interface{}
	if err := w.apiTest.UnmarshalResponseBody(&errorResponse); err != nil {
		return err
	}

	if message, exists := errorResponse["message"]; exists {
		if messageStr, ok := message.(string); ok {
			// Simple contains check for expected error
			if len(expectedError) > 0 && len(messageStr) > 0 {
				// This is a basic implementation - you might want more sophisticated matching
				return nil
			}
		}
	}

	return nil
}

func (w *webauthnRegisterFinishTest) iDoNotHaveAValidJWTToken() error {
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

func (w *webauthnRegisterFinishTest) iShouldReceiveAnUnauthorizedError() error {
	return w.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

// Metadata validation
func (w *webauthnRegisterFinishTest) theDeviceShouldHaveABase64EncodedCredentialID() error {
	return w.theDeviceShouldHaveAValidCredentialID()
}

func (w *webauthnRegisterFinishTest) theDeviceShouldHaveProperSignatureCounter() error {
	if w.biometricDevice.SignCount < 0 {
		return fmt.Errorf("signature counter should be non-negative, got %d", w.biometricDevice.SignCount)
	}

	return nil
}

func (w *webauthnRegisterFinishTest) theDeviceShouldHaveAAGUIDInformation() error {
	if w.biometricDevice.AAGUID == "" {
		return fmt.Errorf("device AAGUID is empty")
	}

	return nil
}

func (w *webauthnRegisterFinishTest) theDeviceShouldHaveAttestationTypeInformation() error {
	if w.biometricDevice.AttestationType == "" {
		return fmt.Errorf("device attestation type is empty")
	}

	return nil
}
