package merchantregistration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type merchantRegistrationTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	merchant  dto.Merchant
}

func TestMerchantRegistration(t *testing.T) {
	m := &merchantRegistrationTest{}
	instance, cleanDB := test.Initiate("../../../../")
	m.Instance = instance
	m.Instance.Logger.Named("merchant-registration-test")
	m.pgxSeeder = &test.PgxSeeder{
		DB: m.Instance.Conn,
	}
	m.apiTest.InitializeServer(m.Instance.Server)
	m.apiTest.RunTest(t, "merchant registration test",
		&src.TestOptions{
			Paths: []string{
				"features/merchant_registration.feature",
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

func (m *merchantRegistrationTest) theUserProvideTheFollowingInformation(merchant *godog.Table) error {
	body, err := m.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}
	m.apiTest.Body = body
	err = json.Unmarshal([]byte(body), &m.merchant)
	if err != nil {
		m.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}
	return nil
}

func (m *merchantRegistrationTest) theUserSendsTheMerchantRegistrationRequest() error {
	m.apiTest.URL = "/v2/system/merchants"
	m.apiTest.SetHeader("Content-Type", "application/json")
	m.apiTest.SendRequest()
	return nil
}

func (m *merchantRegistrationTest) theSystemShouldCreateAMerchantWithTheProvidedInformation() error {
	if err := m.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}
	merchant := &dto.Merchant{}
	if err := m.apiTest.UnmarshalJSONAt(m.apiTest.ResponseBody, "data", &merchant); err != nil {
		return err
	}
	merchantKey, err := m.Instance.PersistDB.Queries.GetMerchantKeyByMerchantID(context.Background(), merchant.ID)
	if err != nil {
		return err
	}
	if merchantKey.TokenID == uuid.Nil {
		return fmt.Errorf("Token Id should not be nil")
	}
	if merchantKey.WebhookSecret == "" {
		return fmt.Errorf("Webhook Secret should not be nil")
	}
	return nil
}

func (m *merchantRegistrationTest) theRegisteredMerchantInformationShouldBeTheSameAsTheGivenInformation() error {

	merchant := dto.Merchant{}
	err := m.apiTest.UnmarshalResponseBodyPath("data", &merchant)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal merchant registration response")
		m.Instance.Logger.Error(context.Background(),
			"unmarshal response error", zap.Error(er))
		return err
	}

	return utils.StructEqual(m.merchant, merchant, []string{
		"Name",
		"Email",
		"PhoneNumber",
		"MerchantName",
		"Address",
		"LicenseDocument",
		"LicenseNumber",
		"TINNumber",
		"Secret",
		"Logo",
		"Recurring",
		"Detail",
		"ReturnURL",
		"CallbackURL",
	})
}

func (m *merchantRegistrationTest) theSystemShouldDisplayError(errMsg string) error {
	return m.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errMsg)
}
func (m *merchantRegistrationTest) InitializeScenario(ctx *godog.ScenarioContext) {

	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		m.apiTest.Method = http.MethodPost
		m.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^the registered merchant information should be the same as the given information$`,
		m.theRegisteredMerchantInformationShouldBeTheSameAsTheGivenInformation)
	ctx.Step(`^the system should create a merchant with the provided information$`,
		m.theSystemShouldCreateAMerchantWithTheProvidedInformation)
	ctx.Step(`^the system should display error "([^"]*)"$`, m.theSystemShouldDisplayError)
	ctx.Step(`^the user provide the following information:$`, m.theUserProvideTheFollowingInformation)
	ctx.Step(`^the user sends the merchant registration request$`, m.theUserSendsTheMerchantRegistrationRequest)

	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := m.Instance.PersistDB.TruncateTable(context.Background(), m.Instance.Logger,
			[]string{"merchant_keys", "merchants"})
		if err != nil {
			m.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
