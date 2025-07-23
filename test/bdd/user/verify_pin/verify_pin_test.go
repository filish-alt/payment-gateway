package verifypin_test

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
	"strings"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type verifyPinTest struct {
	test.Instance
	apiTest            src.ApiTest
	pgxSeeder          seed.DB
	user               map[string]any
	accessToken        string
	pin                string
	hasPinSet          bool
	sessionData        *dto.SessionData
	hasExistingSession bool
	sessionExpired     bool
	failedAttempts     int32
	attemptsCache      *redis.CacheService[dto.AttemptData]
	sessionCache       *redis.CacheService[dto.SessionData]
	lockCache          *redis.CacheService[dto.LockData]
	currentSession     *redis.CacheService[string]
	ssoID              string
}

func TestVerifyPin(t *testing.T) {
	m := &verifyPinTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	var ok bool

	m.ssoID, ok = m.user["sso_id"].(string)
	if !ok {
		t.Fatalf("sso_id is not a string")
	}

	instance, cleanDB := test.Initiate("../../../../")
	m.Instance = instance
	m.Logger.Named("verify-pin-test")
	m.pgxSeeder = &test.PgxSeeder{
		DB: m.Conn,
	}

	m.attemptsCache = redis.NewCacheService[dto.AttemptData](m.RedisClient, 30*time.Minute)
	m.sessionCache = redis.NewCacheService[dto.SessionData](m.RedisClient, time.Hour)
	m.lockCache = redis.NewCacheService[dto.LockData](m.RedisClient, 15*time.Minute)
	m.currentSession = redis.NewCacheService[string](m.RedisClient, 15*time.Minute)

	m.apiTest.InitializeServer(m.Server)
	m.apiTest.RunTest(t, "verify pin test",
		&src.TestOptions{
			Paths: []string{
				"feature/verify_pin.feature",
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

func (s *verifyPinTest) InitializeScenario(ctx *godog.ScenarioContext) {
	// Background steps
	ctx.Step(`^I have a valid user account$`, s.iHaveAValidUserAccount)
	ctx.Step(`^I am authenticated with a valid JWT token$`, s.iAmAuthenticatedWithAValidJWTToken)

	// Given steps
	ctx.Step(`^I have not set a PIN before$`, s.iHaveNotSetAPINBefore)
	ctx.Step(`^I have already set a PIN "([^"]*)"$`, s.iHaveAlreadySetAPIN)
	ctx.Step(`^I do not have a valid JWT token$`, s.iDoNotHaveAValidJWTToken)
	ctx.Step(`^I have made (\d+) failed PIN attempts$`, s.iHaveMadeFailedPINAttempts)
	ctx.Step(`^I have an existing valid session$`, s.iHaveAnExistingValidSession)
	ctx.Step(`^I have an expired session due to inactivity$`, s.iHaveAnExpiredSessionDueToInactivity)

	// When steps
	ctx.Step(`^I try to verify my PIN with "([^"]*)"$`, s.iTryToVerifyMyPINWith)

	// Then steps
	ctx.Step(`^I should receive a success response$`, s.iShouldReceiveASuccessResponse)
	ctx.Step(`^I should receive session data$`, s.iShouldReceiveSessionData)
	ctx.Step(`^the PIN verification should be successful$`, s.thePINVerificationShouldBeSuccessful)
	ctx.Step(`^the PIN verification should fail$`, s.thePINVerificationShouldFail)
	ctx.Step(`^I should receive an error "([^"]*)"$`, s.iShouldReceiveAnError)
	ctx.Step(`^I should receive a validation error "([^"]*)"$`, s.iShouldReceiveAValidationError)
	ctx.Step(`^I should receive an authentication error$`, s.iShouldReceiveAnAuthenticationError)
	ctx.Step(`^a new session should be created$`, s.aNewSessionShouldBeCreated)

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

func (s *verifyPinTest) resetTestState(ctx context.Context) error {
	s.pin = ""
	s.hasPinSet = false
	s.sessionData = nil
	s.hasExistingSession = false
	s.sessionExpired = false
	s.failedAttempts = 0
	s.accessToken = ""

	if err := s.sessionCache.InvalidateByPattern(ctx,
		fmt.Sprintf(constant.UserSessionKeyPattern,
			s.ssoID, "*"),
	); err != nil {
		return err
	}

	if err := s.attemptsCache.InvalidateByPattern(ctx,
		fmt.Sprintf(constant.UserAttemptsKeyPattern, s.ssoID, "*"),
	); err != nil {
		return err
	}

	if err := s.currentSession.InvalidateByPattern(ctx, fmt.Sprintf(constant.UserCurrentSessionKey, s.ssoID)); err != nil {
		return err
	}

	return s.lockCache.InvalidateByPattern(ctx, fmt.Sprintf(constant.UserLockKeyPattern, s.ssoID, "*"))
}

func (s *verifyPinTest) iHaveAValidUserAccount() error {
	return s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           s.user,
	})
}

func (s *verifyPinTest) iAmAuthenticatedWithAValidJWTToken() error {
	accessToken, err := sso.GetAccessTokenFor(s.ssoID, &s.Platform.SSO)
	if err != nil {
		return err
	}

	s.accessToken = accessToken

	return nil
}

func (s *verifyPinTest) iHaveNotSetAPINBefore() error {
	s.hasPinSet = false
	return nil
}

func (s *verifyPinTest) iHaveAlreadySetAPIN(pin string) error {
	s.hasPinSet = true
	s.pin = pin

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

func (s *verifyPinTest) iDoNotHaveAValidJWTToken() error {
	s.accessToken = ""

	return nil
}

func (s *verifyPinTest) iHaveMadeFailedPINAttempts(attempts int32) error {
	s.failedAttempts = attempts

	// Simulate failed attempts by setting up attempt cache
	attemptData := &dto.AttemptData{
		Attempts:    int32(attempts),
		LastAttempt: time.Now(),
	}

	attemptKey := fmt.Sprintf(constant.UserAttemptsKeyPattern, s.ssoID, constant.LockTypeLogin)

	return s.attemptsCache.Set(context.Background(), attemptKey, attemptData)
}

func (s *verifyPinTest) iHaveAnExistingValidSession() error {
	s.hasExistingSession = true
	s.sessionExpired = false

	// Create a valid session
	sessionToken := uuid.NewString()
	s.sessionData = &dto.SessionData{
		SessionToken:     sessionToken,
		SessionExpiresAt: time.Now().Add(30 * time.Minute),
		LastActivityAt:   time.Now(),
		CreatedAt:        time.Now(),
		ClientInfo: dto.ClientInfo{
			DeviceFingerprint: "test-fingerprint",
		},
	}

	sessionKey := fmt.Sprintf(constant.UserSessionKeyPattern, s.ssoID, sessionToken)

	return s.sessionCache.Set(context.Background(), sessionKey, s.sessionData)
}

func (s *verifyPinTest) iHaveAnExpiredSessionDueToInactivity() error {
	s.hasExistingSession = true
	s.sessionExpired = true

	// Create an expired session
	sessionToken := uuid.NewString()
	s.sessionData = &dto.SessionData{
		SessionToken:     sessionToken,
		SessionExpiresAt: time.Now().Add(30 * time.Minute),
		LastActivityAt:   time.Now().Add(-2 * time.Hour), // Expired due to inactivity
		CreatedAt:        time.Now().Add(-3 * time.Hour),
		ClientInfo: dto.ClientInfo{
			DeviceFingerprint: "test-fingerprint",
		},
	}

	sessionKey := fmt.Sprintf(constant.UserSessionKeyPattern, s.ssoID, sessionToken)

	return s.sessionCache.Set(context.Background(), sessionKey, s.sessionData)
}

func (s *verifyPinTest) iTryToVerifyMyPINWith(pin string) error {
	requestBody := map[string]interface{}{
		"pin": pin,
	}

	s.apiTest.SetBodyMap(requestBody)
	s.apiTest.Method = http.MethodPost
	s.apiTest.URL = "/api/v2/auth/verify-pin"
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SetHeader("X-Device-Fingerprint", "test-fingerprint")

	s.apiTest.SetHeader("Authorization", "Bearer "+s.accessToken)

	s.apiTest.SendRequest()

	return nil
}

func (s *verifyPinTest) iShouldReceiveASuccessResponse() error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	res := response.Response{}
	if err := s.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	return s.apiTest.AssertEqual(res.OK, true)
}

func (s *verifyPinTest) iShouldReceiveSessionData() error {
	var sessionData dto.SessionData
	if err := s.apiTest.UnmarshalResponseBodyPath("data", &sessionData); err != nil {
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

func (s *verifyPinTest) thePINVerificationShouldBeSuccessful() error {
	return s.apiTest.AssertStatusCode(http.StatusOK)
}

func (s *verifyPinTest) thePINVerificationShouldFail() error {
	return s.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

func (s *verifyPinTest) iShouldReceiveAnError(expectedError string) error {
	res := response.Response{}
	if err := s.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	if !strings.Contains(res.Error.Message, expectedError) {
		return fmt.Errorf("expected error to contain want %v", expectedError)
	}

	return nil
}

func (s *verifyPinTest) iShouldReceiveAValidationError(expectedError string) error {
	return s.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedError)
}

func (s *verifyPinTest) iShouldReceiveAnAuthenticationError() error {
	return s.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

func (s *verifyPinTest) aNewSessionShouldBeCreated() error {
	var sessionData dto.SessionData
	if err := s.apiTest.UnmarshalResponseBodyPath("data", &sessionData); err != nil {
		return err
	}

	// Verify it's a new session by checking the timestamp
	if time.Since(sessionData.CreatedAt) > time.Minute {
		return fmt.Errorf("session was not recently created")
	}

	return nil
}
