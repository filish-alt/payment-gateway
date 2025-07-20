package setpin_test

import (
	"context"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/platform/hash"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type setPinTest struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	user          map[string]any
	accessToken   string
	previousPin   string
	validPin      string
	confirmPin    string
	hasPinSet     bool
	hasValidToken bool
}

func TestSetPin(t *testing.T) {
	m := &setPinTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	m.Instance = instance
	m.Logger.Named("set-pin-test")
	m.pgxSeeder = &test.PgxSeeder{
		DB: m.Conn,
	}
	m.apiTest.InitializeServer(m.Server)
	m.apiTest.RunTest(t, "set pin test",
		&src.TestOptions{
			Paths: []string{
				"feature/set_pin.feature",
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

func (s *setPinTest) InitializeScenario(ctx *godog.ScenarioContext) {
	// Background steps
	ctx.Step(`^I have a valid user account$`, s.iHaveAValidUserAccount)
	ctx.Step(`^I am authenticated with a valid JWT token$`, s.iAmAuthenticatedWithAValidJWTToken)

	// Given steps
	ctx.Step(`^I have not set a PIN before$`, s.iHaveNotSetAPINBefore)
	ctx.Step(`^I have already set a PIN$`, s.iHaveAlreadySetAPIN)
	ctx.Step(`^I have set a PIN before and then forgot it$`, s.iHaveSetAPINBeforeAndThenForgotIt)

	// When steps
	ctx.Step(`^I try to set a PIN with "([^"]*)" and confirmation "([^"]*)"$`, s.iTryToSetAPINWithAndConfirmation)
	ctx.Step(`^I try to set a PIN with my previous PIN "([^"]*)" and confirmation "([^"]*)"$`,
		s.iTryToSetAPINWithMyPreviousPINAndConfirmation)

	// Then steps
	ctx.Step(`^the PIN should be set successfully$`, s.thePINShouldBeSetSuccessfully)
	ctx.Step(`^I should receive a success response$`, s.iShouldReceiveASuccessResponse)
	ctx.Step(`^the PIN setting should fail$`, s.thePINSettingShouldFail)
	ctx.Step(`^I should receive an error "([^"]*)"$`, s.iShouldReceiveAnError)
	ctx.Step(`^I should receive a validation error "([^"]*)"$`, s.iShouldReceiveAValidationError)

	// Clean up after each scenario
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := s.PersistDB.TruncateTable(context.Background(), s.Logger,
			[]string{"users", "user_pin_history"})
		if err != nil {
			s.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}

func (s *setPinTest) iHaveAValidUserAccount() error {
	return s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           s.user,
	})
}

func (s *setPinTest) iAmAuthenticatedWithAValidJWTToken() error {
	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	s.hasValidToken = true

	accessToken, err := sso.GetAccessTokenFor(user, &s.Platform.SSO)
	if err != nil {
		return err
	}

	s.accessToken = accessToken

	return nil
}

func (s *setPinTest) iHaveNotSetAPINBefore() error {
	s.hasPinSet = false
	return nil
}

func (s *setPinTest) iHaveAlreadySetAPIN() error {
	s.hasPinSet = true

	pinHash, err := hash.HashingPassword("1357")
	if err != nil {
		return err
	}

	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	if err := s.PersistDB.SetUserPin(context.Background(), db.SetUserPinParams{
		SsoID:   user,
		PinHash: sql.StringOrNull(pinHash),
	}); err != nil {
		return err
	}

	return s.PersistDB.AddPinToHistory(context.Background(), user, pinHash, s.State.AuthConfig.TrackedPins)
}

func (s *setPinTest) iHaveSetAPINBeforeAndThenForgotIt() error {
	s.hasPinSet = false
	s.previousPin = "1357"

	// Add previous PIN to history without setting it as current
	pinHash, err := hash.HashingPassword(s.previousPin)
	if err != nil {
		return err
	}

	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	return s.PersistDB.AddPinToHistory(context.Background(), user, pinHash, s.State.AuthConfig.TrackedPins)
}

func (s *setPinTest) iTryToSetAPINWithAndConfirmation(pin, confirmPin string) error {
	s.validPin = pin
	s.confirmPin = confirmPin

	requestBody := map[string]interface{}{
		"pin":         pin,
		"confirm_pin": confirmPin,
	}

	s.apiTest.SetBodyMap(requestBody)
	s.apiTest.Method = http.MethodPost
	s.apiTest.URL = "/api/v2/auth/set-pin"
	s.apiTest.SetHeader("Content-Type", "application/json")

	if s.hasValidToken {
		s.apiTest.SetHeader("Authorization", "Bearer "+s.accessToken)
	}

	s.apiTest.SendRequest()

	return nil
}

func (s *setPinTest) iTryToSetAPINWithMyPreviousPINAndConfirmation(pin, confirmPin string) error {
	return s.iTryToSetAPINWithAndConfirmation(pin, confirmPin)
}

func (s *setPinTest) thePINShouldBeSetSuccessfully() error {
	return s.apiTest.AssertStatusCode(http.StatusCreated)
}

func (s *setPinTest) iShouldReceiveASuccessResponse() error {
	res := response.Response{}
	if err := s.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	return s.apiTest.AssertEqual(res.OK, true)
}

func (s *setPinTest) thePINSettingShouldFail() error {
	return s.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (s *setPinTest) iShouldReceiveAnError(expectedError string) error {
	return s.apiTest.AssertStringValueOnPathInResponse("error.message", expectedError)
}
func (s *setPinTest) iShouldReceiveAValidationError(expectedError string) error {
	return s.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedError)
}
