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

type listConfigsTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	user      map[string]any
	acc       string
	config    []dto.Config
}

func TestListConfigs(t *testing.T) {
	m := &listConfigsTest{user: map[string]any{
		"id":     "7a628b40-8a65-4f6d-9a45-46b825feb4cb",
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	m.Instance = instance
	m.Instance.Logger.Named("get_list_pf-configs-test")
	m.pgxSeeder = &test.PgxSeeder{
		DB: m.Instance.Conn,
	}
	m.apiTest.InitializeServer(m.Instance.Server)
	m.apiTest.RunTest(t, "get list of configs test",
		&src.TestOptions{
			Paths: []string{
				"features/get_list_of_configs.feature",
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

func (m *listConfigsTest) iAmLoggedInAsASystemUser() error {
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

func (m *listConfigsTest) iHaveThePermission(perm string) error {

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
func (m *listConfigsTest) thereAreListOfConfigsInTheSystem(configs *godog.Table) error {
	body, err := m.apiTest.ReadRows(configs, []src.Type{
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
		{
			Column: "status",
			Kind:   src.String,
		},
	}, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &m.config)
	if err != nil {
		return err
	}

	for _, v := range m.config {
		err = m.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "configs",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"max_payout":  v.MaxPayout,
				"min_payout":  v.MinPayout,
				"tax":         v.Tax,
				"vat":         v.Vat,
				"service_fee": v.ServiceFee,
				"status":      v.Status,
			},
		})
		if err != nil {
			return err
		}

	}

	return nil
}

func (m *listConfigsTest) theUserSendsGetConfigsListRequest() error {
	m.apiTest.URL = "/v2/system/configs"
	m.apiTest.Method = http.MethodGet
	m.apiTest.SetHeader("Authorization", "Bearer "+m.acc)

	m.apiTest.SetHeader("Content-Type", "application/json")
	m.apiTest.SendRequest()
	return nil
}

func (m *listConfigsTest) theSystemShouldReturnTheListOfConfigs() error {
	return m.apiTest.AssertStatusCode(http.StatusOK)
}

func (m *listConfigsTest) theConfigsListShouldMatchWithTheListOfConfigsInTheSystem() error {

	config := []dto.Config{}
	err := m.apiTest.UnmarshalResponseBodyPath("data", &config)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal config registration response")
		m.Instance.Logger.Error(context.Background(),
			"unmarshal response error", zap.Error(er))
		return err
	}

	for _, v := range m.config {
		var err error
		for _, c := range config {
			err = utils.StructEqual(v, c, []string{
				"MaxPayout",
				"MinPayout",
				"Tax",
				"Vat",
				"ServiceFee",
				"Status",
			})
			if err == nil {
				break
			}
		}
		if err != nil {
			return err
		}
	}
	return nil

}

func (m *listConfigsTest) InitializeScenario(ctx *godog.ScenarioContext) {

	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		m.apiTest.Method = http.MethodGet
		m.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^I am logged in as a system user$`, m.iAmLoggedInAsASystemUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, m.iHaveThePermission)
	ctx.Step(`^there are list of configs in the system:$`, m.thereAreListOfConfigsInTheSystem)
	ctx.Step(`^the system should return the list of configs$`,
		m.theSystemShouldReturnTheListOfConfigs)
	ctx.Step(`^the configs list should match with the list of configs in the system$`,
		m.theConfigsListShouldMatchWithTheListOfConfigsInTheSystem)
	ctx.Step(`^the user sends get configs list request$`, m.theUserSendsGetConfigsListRequest)

	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := m.Instance.PersistDB.TruncateTable(context.Background(), m.Instance.Logger,
			[]string{"configs", "users"})
		if err != nil {
			m.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
