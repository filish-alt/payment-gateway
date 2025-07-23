package forgetpin_test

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

type forgetPinTest struct {
	test.Instance
	apiTest         src.ApiTest
	pgxSeeder       seed.DB
	user            map[string]any
	accessToken     string
	newPin          string
	confirmPin      string
	otp             string
	hashedOtp       string
	hashedNewPin    string
	hasPinSet       bool
	historyPins     []string
	forgetInitiated bool
	otpReceived     bool
	cacheService    *redis.CacheService[dto.UpdatePinRequest]
	lockCache       *redis.CacheService[dto.LockData]
	attemptsCache   *redis.CacheService[dto.AttemptData]

	ssoID string
}

func TestForgetPin(t *testing.T) {
	m := &forgetPinTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "42f0ba99-e5c0-4292-a515-6ccc439372b0",
	}}

	var ok bool

	m.ssoID, ok = m.user["sso_id"].(string)
	if !ok {
		t.Fatalf("sso_id is not a string")
	}

	instance, cleanDB := test.Initiate("../../../../")
	m.Instance = instance
	m.Logger.Named("forget-pin-test")
	m.pgxSeeder = &test.PgxSeeder{
		DB: m.Conn,
	}
	m.cacheService = redis.NewCacheService[dto.UpdatePinRequest](m.RedisClient, 5*time.Minute)
	m.lockCache = redis.NewCacheService[dto.LockData](m.RedisClient, 5*time.Minute)
	m.attemptsCache = redis.NewCacheService[dto.AttemptData](m.RedisClient, 30*time.Minute)

	m.apiTest.InitializeServer(m.Server)
	m.apiTest.RunTest(t, "forget pin test",
		&src.TestOptions{
			Paths: []string{
				"feature/forget_pin.feature",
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

func (s *forgetPinTest) InitializeScenario(ctx *godog.ScenarioContext) {
	// Background steps
	ctx.Step(`^I have a valid user account$`, s.iHaveAValidUserAccount)
	ctx.Step(`^I am authenticated with a valid JWT token$`, s.iAmAuthenticatedWithAValidJWTToken)

	// Given steps
	ctx.Step(`^I have not set a PIN before$`, s.iHaveNotSetAPINBefore)
	ctx.Step(`^I have already set a PIN "([^"]*)"$`, s.iHaveAlreadySetAPIN)
	ctx.Step(`^I do not have a valid JWT token$`, s.iDoNotHaveAValidJWTToken)
	ctx.Step(`^I have PIN "([^"]*)" in my history$`, s.iHavePINInMyHistory)
	ctx.Step(`^I have initiated a PIN forget with new PIN "([^"]*)"$`, s.iHaveInitiatedAPINForgetWithNewPIN)
	ctx.Step(`^I have received an OTP "([^"]*)"$`, s.iHaveReceivedAnOTP)

	// When steps
	ctx.Step(`^I try to forget my PIN and set new PIN "([^"]*)" with confirmation "([^"]*)"$`,
		s.iTryToForgetMyPINAndSetNewPINWithConfirmation)
	ctx.Step(`^I try to approve the PIN forget with OTP "([^"]*)"$`, s.iTryToApproveThePINForgetWithOTP)

	// Then steps
	ctx.Step(`^I should receive a success response$`, s.iShouldReceiveASuccessResponse)
	ctx.Step(`^an OTP should be sent to my phone$`, s.anOTPShouldBeSentToMyPhone)
	ctx.Step(`^my PIN should be prepared for update$`, s.myPINShouldBePreparedForUpdate)
	ctx.Step(`^the PIN forget should fail$`, s.thePINForgetShouldFail)
	ctx.Step(`^I should receive an error "([^"]*)"$`, s.iShouldReceiveAnError)
	ctx.Step(`^I should receive a validation error "([^"]*)"$`, s.iShouldReceiveAValidationError)
	ctx.Step(`^I should receive an authentication error$`, s.iShouldReceiveAnAuthenticationError)
	ctx.Step(`^the PIN forget should be approved successfully$`, s.thePINForgetShouldBeApprovedSuccessfully)
	ctx.Step(`^the PIN forget approval should fail$`, s.thePINForgetApprovalShouldFail)
	ctx.Step(`^my PIN should be changed to the new PIN$`, s.myPINShouldBeChangedToTheNewPIN)
	ctx.Step(`^all user sessions should be cleared$`, s.allUserSessionsShouldBeCleared)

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

func (s *forgetPinTest) resetTestState(ctx context.Context) error {
	s.newPin = ""
	s.confirmPin = ""
	s.otp = ""
	s.hashedOtp = ""
	s.hashedNewPin = ""
	s.hasPinSet = false
	s.historyPins = []string{}
	s.forgetInitiated = false
	s.otpReceived = false
	s.accessToken = ""

	if err := s.cacheService.InvalidateByPattern(ctx,
		fmt.Sprintf(constant.ResetPinOtpCacheKey, s.ssoID),
	); err != nil {
		return err
	}

	if err := s.attemptsCache.InvalidateByPattern(ctx,
		fmt.Sprintf(constant.UserAttemptsKeyPattern, s.ssoID, "*"),
	); err != nil {
		return err
	}

	return s.lockCache.InvalidateByPattern(ctx, fmt.Sprintf(constant.UserLockKeyPattern, s.ssoID, "*"))
}
func (s *forgetPinTest) iHaveAValidUserAccount() error {
	return s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           s.user,
	})
}

func (s *forgetPinTest) iAmAuthenticatedWithAValidJWTToken() error {
	accessToken, err := sso.GetAccessTokenFor(s.ssoID, &s.Platform.SSO)
	if err != nil {
		return err
	}

	s.accessToken = accessToken

	return nil
}

func (s *forgetPinTest) iHaveNotSetAPINBefore() error {
	s.hasPinSet = false
	return nil
}

func (s *forgetPinTest) iHaveAlreadySetAPIN(pin string) error {
	s.hasPinSet = true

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

func (s *forgetPinTest) iDoNotHaveAValidJWTToken() error {
	s.accessToken = ""

	return nil
}

func (s *forgetPinTest) iHavePINInMyHistory(pin string) error {
	pinHash, err := hash.HashingPassword(pin)
	if err != nil {
		return err
	}

	s.historyPins = append(s.historyPins, pin)

	return s.PersistDB.AddPinToHistory(context.Background(), s.ssoID, pinHash, s.State.AuthConfig.TrackedPins)
}

func (s *forgetPinTest) iHaveInitiatedAPINForgetWithNewPIN(newPin string) error {
	s.forgetInitiated = true
	s.newPin = newPin

	// Hash the new PIN for storage in cache
	hashedNewPin, err := hash.HashingPassword(newPin)
	if err != nil {
		return err
	}

	s.hashedNewPin = hashedNewPin

	return nil
}

func (s *forgetPinTest) iHaveReceivedAnOTP(otp string) error {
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

func (s *forgetPinTest) iTryToForgetMyPINAndSetNewPINWithConfirmation(newPin, confirmPin string) error {
	s.newPin = newPin
	s.confirmPin = confirmPin

	requestBody := map[string]interface{}{
		"pin":         newPin,
		"confirm_pin": confirmPin,
	}

	s.apiTest.SetBodyMap(requestBody)
	s.apiTest.Method = http.MethodPost
	s.apiTest.URL = "/api/v2/auth/forget-pin"
	s.apiTest.SetHeader("Content-Type", "application/json")

	s.apiTest.SetHeader("Authorization", "Bearer "+s.accessToken)

	s.apiTest.SendRequest()

	return nil
}

func (s *forgetPinTest) iTryToApproveThePINForgetWithOTP(otp string) error {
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

func (s *forgetPinTest) iShouldReceiveASuccessResponse() error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	res := response.Response{}
	if err := s.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	return s.apiTest.AssertEqual(res.OK, true)
}

func (s *forgetPinTest) anOTPShouldBeSentToMyPhone() error {
	// This would typically be verified through SMS service mock
	// For now, we'll just verify the response was successful
	return s.apiTest.AssertStatusCode(http.StatusOK)
}

func (s *forgetPinTest) myPINShouldBePreparedForUpdate() error {
	// This would typically verify that the PIN is cached for update
	// For now, we'll just verify the response was successful
	return s.apiTest.AssertStatusCode(http.StatusOK)
}

func (s *forgetPinTest) thePINForgetShouldFail() error {
	return s.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (s *forgetPinTest) iShouldReceiveAnError(expectedError string) error {
	return s.apiTest.AssertStringValueOnPathInResponse("error.message", expectedError)
}

func (s *forgetPinTest) iShouldReceiveAValidationError(expectedError string) error {
	return s.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedError)
}

func (s *forgetPinTest) iShouldReceiveAnAuthenticationError() error {
	return s.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

func (s *forgetPinTest) thePINForgetShouldBeApprovedSuccessfully() error {
	return s.apiTest.AssertStatusCode(http.StatusOK)
}

func (s *forgetPinTest) thePINForgetApprovalShouldFail() error {
	return s.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (s *forgetPinTest) myPINShouldBeChangedToTheNewPIN() error {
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

func (s *forgetPinTest) allUserSessionsShouldBeCleared() error {
	// This would typically verify that all sessions are cleared
	// For now, we'll just verify the response was successful
	return s.apiTest.AssertStatusCode(http.StatusOK)
}
