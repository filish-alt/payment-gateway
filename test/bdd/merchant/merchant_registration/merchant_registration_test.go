package merchantregistration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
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
	user      map[string]any
	acc       string
	role      *opa.Role
}

func TestMerchantRegistration(t *testing.T) {
	m := &merchantRegistrationTest{
		user: make(map[string]any),
	}
	instance, cleanDB := test.Initiate("../../../../")
	m.Instance = instance
	m.Logger.Named("merchant-registration-test")
	m.pgxSeeder = &test.PgxSeeder{
		DB: m.Conn,
	}
	m.apiTest.InitializeServer(m.Server)

	if err := m.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: "system",
		DomainID:   m.State.AuthDomains.System.ID,
	}); err != nil {
		m.Logger.Error(context.Background(), "unable to create tenant", zap.Error(err))
	}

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

func (m *merchantRegistrationTest) iAmLoggedInAsAMerchantUser() error {
	m.user = map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}

	err := m.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           m.user,
	})
	if err != nil {
		return err
	}

	user, ok := m.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	m.acc, err = sso.GetAccessTokenFor(user, &m.Platform.SSO)

	return err
}

func (m *merchantRegistrationTest) iHaveThePermission(perm string) error {
	user, ok := m.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	var err error

	m.role, err = m.AssignRole(user, "system", "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}

	return nil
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
	m.apiTest.URL = "/api/v2/system/merchants"
	m.apiTest.SetHeader("Content-Type", "application/json")
	m.apiTest.SetHeader("Authorization", "Bearer "+m.acc)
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

	merchantKey, err := m.PersistDB.GetMerchantKeyByMerchantID(context.Background(), merchant.ID)
	if err != nil {
		return err
	}

	if merchantKey.TokenID == uuid.Nil {
		return fmt.Errorf("Token Id should not be nil")
	}

	if merchantKey.WebhookSecret == "" {
		return fmt.Errorf("Webhook Secret should not be nil")
	}

	acc, err := m.PersistDB.GetAccounts(context.Background(), db.GetAccountsParams{
		MerchantID: sql.UUIDOrNull(merchant.ID),
	})
	if err != nil {
		return err
	}

	if acc.AssetAccountID == "" {
		return fmt.Errorf("account should not be empty")
	}

	return nil
}

func (m *merchantRegistrationTest) theRegisteredMerchantInformationShouldBeTheSameAsTheGivenInformation() error {
	merchant := dto.Merchant{}

	err := m.apiTest.UnmarshalResponseBodyPath("data", &merchant)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal merchant registration response")
		m.Logger.Error(context.Background(),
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
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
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
	ctx.Step(`^I am logged in as a merchant user$`, m.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, m.iHaveThePermission)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := m.PersistDB.TruncateTable(context.Background(), m.Logger,
			[]string{"users", "merchant_keys", "merchants"})
		if err != nil {
			m.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		if m.role != nil {
			if err := m.Platform.Opa.DeleteRole(ctx, opa.Request{
				Tenant: "system",
			}, m.role.ID); err != nil {
				return ctx, err
			}

			m.role = nil
		}

		return ctx, nil
	})
}
