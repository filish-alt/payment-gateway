package createusersubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"

	"go.uber.org/zap"
)

type getListOfMerchantsTest struct {
	test.Instance
	apiTest     src.ApiTest
	pgxSeeder   seed.DB
	merchants   []dto.Merchant
	user        map[string]any
	acc         string
	permissions []opa.Permission
	role        *opa.Role
}

func TestGetListOfMerchants(t *testing.T) {
	p := &getListOfMerchantsTest{user: map[string]any{
		"id":     "7a628b40-8a65-4f6d-9a45-46b825feb4cb",
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("get-list-of-merchants-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "get merchant detail",
		&src.TestOptions{
			Paths: []string{
				"features/get_list_of_merchants.feature",
			},
		},
		p.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})

}

func (s *getListOfMerchantsTest) aRegisteredPermission(prms *godog.Table) error {
	body, err := s.apiTest.ReadRows(prms, []src.Type{
		{
			Column: "name",
			Kind:   src.Any,
		},
		{
			Column: "description",
			Kind:   src.Any,
		},
		{
			WithName: "statement",
			Columns:  []string{"action", "resource", "effect", "fields"},
			Kind:     src.Object,
		},
		{
			Column: "fields",
			Kind:   src.Array,
		},
	},
		true)
	if err != nil {
		return err
	}

	permissions := []opa.RegisterTenantPermission{}
	err = json.Unmarshal([]byte(body), &permissions)
	if err != nil {
		return err
	}

	err = s.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: "system",
		DomainID:   s.State.AuthDomains.System.ID,
	})
	if err != nil {
		return err
	}

	for i := range permissions {
		p, err := s.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
			Tenant: "system",
		}, permissions[i])
		if err != nil {
			return err
		}
		s.permissions = append(s.permissions, *p)
	}

	return nil
}

func (s *getListOfMerchantsTest) aRoleWithTheAbovePermission(role *godog.Table) error {
	name, err := s.apiTest.ReadCellString(role, "name")
	if err != nil {
		return err
	}

	permissions := []string{}
	for _, p := range s.permissions {
		permissions = append(permissions, p.ID)
	}

	s.role, err = s.Platform.Opa.CreateRole(context.Background(), opa.Request{
		Tenant: "system",
	}, opa.CreateRole{
		Name:          name,
		PermissionsID: permissions,
	})

	return err
}

func (s *getListOfMerchantsTest) iAmLoggedInAsASystemUser() error {
	err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           s.user,
	})
	if err != nil {
		return err
	}
	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	s.acc, err = sso.GetAccessTokenFor(user, &s.Platform.SSO)
	return err
}

func (s *getListOfMerchantsTest) iHaveThePermission(perm string) error {
	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	_, err := s.AssignRole(user, "system", "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}

func (s *getListOfMerchantsTest) thereAreRegisteredMerchantsInTheSystem(merchants *godog.Table) error {
	body, err := s.apiTest.ReadRows(merchants, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &s.merchants)
	if err != nil {
		s.Logger.Error(context.Background(),
			"unable to unmarshal merchant list feature file", zap.Error(err))
		return err
	}

	for _, v := range s.merchants {
		return s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           v,
		})

	}
	return nil

}
func (s *getListOfMerchantsTest) theUserSendsARequestToRetrieveTheListOfMerchants() error {

	s.apiTest.URL = "/v2/system/merchants"
	s.apiTest.Method = http.MethodGet
	s.apiTest.SetHeader("Authorization", "Bearer "+s.acc)

	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SendRequest()
	return nil
}

func (s *getListOfMerchantsTest,
) theUserShouldGetAListOfMerchantsContainingTheFollowingInformation(merchants *godog.Table) error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	body, err := s.apiTest.ReadRows(merchants, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &s.merchants)
	if err != nil {
		s.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}

	merchantsList := []dto.Merchant{}
	err = s.apiTest.UnmarshalResponseBodyPath("data", &merchantsList)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal merchant list response")
		s.Instance.Logger.Error(context.Background(),
			"unable to unmarshal merchant list response", zap.Error(er))
		return err
	}

	//assert merchant information
	for _, v := range merchantsList {
		for _, l := range s.merchants {
			err = utils.StructEqual(v, l, []string{
				"Name",
				"Email",
				"PhoneNumber",
				"Address",
				"MerchantName",
				"LicenseNumber",
				"TINNumber",
				"Status",
				"WalletID",
				"CallbackURL",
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
func (s *getListOfMerchantsTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		s.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})

	ctx.Step(`^A registered permission$`, s.aRegisteredPermission)
	ctx.Step(`^A role with the above permission$`, s.aRoleWithTheAbovePermission)
	ctx.Step(`^I am logged in as a system user$`, s.iAmLoggedInAsASystemUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, s.iHaveThePermission)
	ctx.Step(`^there are registered merchants in the system:$`,
		s.thereAreRegisteredMerchantsInTheSystem)
	ctx.Step(`^the user sends a request to retrieve the list of merchants$`,
		s.theUserSendsARequestToRetrieveTheListOfMerchants)
	ctx.Step(`^the user should get a list of merchants containing the following information:$`,
		s.theUserShouldGetAListOfMerchantsContainingTheFollowingInformation)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := s.Instance.PersistDB.TruncateTable(context.Background(), s.Instance.Logger,
			[]string{"merchants"})
		if err != nil {
			s.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
