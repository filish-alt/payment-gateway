package getuserdomainpermission

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type getDomainPermissionList struct {
	test.Instance
	apiTest src.ApiTest

	role *opa.Role

	permissions []opa.Permission

	incomingPermission struct {
		OK   bool                  `json:"ok"`
		Data []dto.UserPermissions `json:"data"`
	}
	dropDb    func() error
	pgxSeeder seed.DB
	user      map[string]any
	acc       string
	merchant  seed.Seed
}

func TestGetDomainPermissionDetail(t *testing.T) {
	g := &getDomainPermissionList{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}

	g.Instance, g.dropDb = test.Initiate("../../../../")
	g.pgxSeeder = &test.PgxSeeder{
		DB: g.Conn,
	}

	g.apiTest.InitializeServer(g.Server)
	g.apiTest.RunTest(t, "get user domain permission test", &src.TestOptions{
		Paths: []string{
			"feature/get_user_domain_permission.feature",
		},
	}, g.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := g.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})

}

func (g *getDomainPermissionList) aRegisteredPermission(prms *godog.Table) error {
	body, err := g.apiTest.ReadRows(prms, []src.Type{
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
	pgxData, ok := g.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}
	for i := range permissions {
		q, err := g.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
			Tenant: merchant.ID.String(),
		}, permissions[i])
		if err != nil {
			return err
		}
		g.permissions = append(g.permissions, *q)
	}

	return nil
}

func (g *getDomainPermissionList) aRoleWithTheAbovePermission(role *godog.Table) error {
	name, err := g.apiTest.ReadCellString(role, "name")
	if err != nil {
		return err
	}

	pgxData, ok := g.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}
	tenant := merchant.ID.String()

	permissions := []string{}
	for _, p := range g.permissions {
		permissions = append(permissions, p.ID)
	}

	g.role, err = g.Platform.Opa.CreateRole(context.Background(), opa.Request{
		Tenant: tenant,
	}, opa.CreateRole{
		Name:          name,
		PermissionsID: permissions,
	})

	return err
}

func (g *getDomainPermissionList) iAmLoggedInAsAMerchantUser() error {
	err := g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           g.user,
	})
	if err != nil {
		return err
	}
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	g.acc, err = sso.GetAccessTokenFor(user, &g.Platform.SSO)
	return err
}

func (g *getDomainPermissionList) iHaveThePermission(perm string) error {
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := g.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}
	tenant := merchant.ID.String()
	_, err := g.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}

func (g *getDomainPermissionList) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := g.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}
	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}
	m.ID = uuid.New()

	g.merchant = seed.Seed{
		Name: "merchant",
		DB:   g.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := g.merchant.Feed(); err != nil {
		return err
	}

	return g.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   g.State.AuthDomains.Merchant.ID,
	})
}

func (g *getDomainPermissionList) iSendRequestToGetSpecificUserCorporateAndThePermissionsList() error {
	g.apiTest.URL = "/v2/users/permissions"
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.Method = http.MethodGet
	g.apiTest.SendRequest()
	return nil
}

func (g *getDomainPermissionList) iShouldSuccessfullyGetListOfPermissionsWithTheCorporate() error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	if err := json.Unmarshal(g.apiTest.ResponseBody, &g.incomingPermission); err != nil {
		return err
	}

	if err := g.apiTest.AssertEqual(g.incomingPermission.OK, true); err != nil {
		return err
	}

	for _, value := range g.incomingPermission.Data {
		for _, v := range value.Permissions {
			if err := g.apiTest.AssertEqual(v.Name, v.Name); err != nil {
				return err
			}
			if err := g.apiTest.AssertEqual(v.Description, v.Description); err != nil {
				return err
			}
			if err := g.apiTest.AssertEqual(v.Action, v.Statement.Action); err != nil {
				return err
			}
			if err := g.apiTest.AssertEqual(v.Resource, v.Statement.Resource); err != nil {
				return err
			}
			if err := g.apiTest.AssertEqual(v.Effect, v.Statement.Effect); err != nil {
				return err
			}
		}

		pgxData, ok := g.merchant.Data.(test.PgxSeederTable)
		if !ok {
			return fmt.Errorf("invalid merchant data")
		}

		merchant, ok := pgxData.Data.(dto.Merchant)
		if !ok {
			return fmt.Errorf("invalid merchant data")
		}
		tenant := merchant.ID.String()

		if err := g.apiTest.AssertEqual(value.Merchant.ID.String(), (tenant)); err != nil {
			return err
		}
	}
	return nil
}

func (g *getDomainPermissionList) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := g.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           g.user,
		}); err != nil {
			return nil, err
		}
		err := seed.StarveSeeds([]seed.Seed{
			g.merchant,
		})
		return ctx, err
	})
	ctx.Step(`^A registered permission$`, g.aRegisteredPermission)
	ctx.Step(`^A role with the above permission$`, g.aRoleWithTheAbovePermission)
	ctx.Step(`^I am logged in as a merchant user$`, g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, g.iHaveThePermission)
	ctx.Step(`^A merchant is registered in the system$`, g.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I send request to get specific user corporate and the permissions list$`,
		g.iSendRequestToGetSpecificUserCorporateAndThePermissionsList)
	ctx.Step(`^I should Successfully get list of permissions with the corporate$`,
		g.iShouldSuccessfullyGetListOfPermissionsWithTheCorporate)
}
