package merchantregistration

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"go.uber.org/zap"
)

type addConfigTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	user      map[string]any
	acc       string
	config    dto.CreateConfig
}

func TestAddConfig(t *testing.T) {
	m := &addConfigTest{user: map[string]any{
		"id":     "7a628b40-8a65-4f6d-9a45-46b825feb4cb",
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	m.Instance = instance
	m.Instance.Logger.Named("add-config-test")
	m.pgxSeeder = &test.PgxSeeder{
		DB: m.Instance.Conn,
	}
	m.apiTest.InitializeServer(m.Instance.Server)
	m.apiTest.RunTest(t, "add config test",
		&src.TestOptions{
			Paths: []string{
				"features/add_config.feature",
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

func (m *addConfigTest) iAmLoggedInAsASystemUser() error {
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

func (m *addConfigTest) iHaveThePermission(perm string) error {

	err := m.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: "system",
		DomainID:   m.State.AuthDomains.System.ID,
	})
	if err != nil {
		m.Logger.Error(context.Background(), "unable to create tenant", zap.Error(err))
	}

	user, ok := m.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}
	_, err = m.AssignRole(user, "system", "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		m.Logger.Error(context.Background(), "unable to assign role", zap.Error(err))
	}
	return nil
}
func (m *addConfigTest) theUserProvideTheFollowingInformation(conf *godog.Table) error {
	body, err := m.apiTest.ReadRow(conf, []src.Type{
		{
			Column: "max_payout",
			Kind:   src.Number,
		},
		{
			Column: "min_payout",
			Kind:   src.Number,
		},
		{
			Column: "tax",
			Kind:   src.Number,
		},
		{
			Column: "vat",
			Kind:   src.Number,
		},
		{
			Column: "service_fee",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}
	m.apiTest.Body = body

	err = json.Unmarshal([]byte(body), &m.config)
	if err != nil {
		return err
	}

	return nil
}

func (m *addConfigTest) theUserSendsTheAddConfigRequest() error {
	m.apiTest.URL = "/v2/system/configs"
	m.apiTest.Method = http.MethodPost
	m.apiTest.SetHeader("Authorization", "Bearer "+m.acc)

	m.apiTest.SetHeader("Content-Type", "application/json")
	m.apiTest.SendRequest()
	return nil
}

func (m *addConfigTest) theSystemShouldCreateAConfigWithTheProvidedInformation() error {
	if err := m.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}
	return nil
}

func (m *addConfigTest) theSystemShouldReturnTheConfigInformation() error {

	config := dto.Config{}
	err := m.apiTest.UnmarshalResponseBodyPath("data", &config)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal config registration response")
		m.Instance.Logger.Error(context.Background(),
			"unmarshal response error", zap.Error(er))
		return err
	}

	return utils.StructEqual(m.config, dto.CreateConfig{
		MaxPayout:  config.MaxPayout,
		MinPayout:  config.MinPayout,
		Tax:        config.Tax,
		Vat:        config.Vat,
		ServiceFee: config.ServiceFee,
	}, []string{
		"MaxPayout",
		"MinPayout",
		"Tax",
		"Vat",
		"ServiceFee",
	})
}

func (m *addConfigTest) addConfigRequestShouldFail() error {
	if err := m.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}
	return nil
}

func (m *addConfigTest) theSystemShouldReturn(errMsg string) error {
	return m.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errMsg)
}

func (m *addConfigTest) InitializeScenario(ctx *godog.ScenarioContext) {

	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		m.apiTest.Method = http.MethodPost
		m.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^I am logged in as a system user$`, m.iAmLoggedInAsASystemUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, m.iHaveThePermission)
	ctx.Step(`^the system should return the config information$`,
		m.theSystemShouldReturnTheConfigInformation)
	ctx.Step(`^the system should create a config with the provided information$`,
		m.theSystemShouldCreateAConfigWithTheProvidedInformation)
	ctx.Step(`^the user provide the following information:$`, m.theUserProvideTheFollowingInformation)
	ctx.Step(`^the user sends add config request$`, m.theUserSendsTheAddConfigRequest)
	ctx.Step(`^add config request should fail$`, m.addConfigRequestShouldFail)
	ctx.Step(`^the system should return "([^"]*)"$`, m.theSystemShouldReturn)

	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := m.Instance.PersistDB.TruncateTable(context.Background(), m.Instance.Logger,
			[]string{"configs", "users"})
		if err != nil {
			m.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
