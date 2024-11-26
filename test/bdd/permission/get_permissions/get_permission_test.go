package getpermissions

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

type getPermissionsList struct {
	test.Instance
	apiTest     src.ApiTest
	permissions []opa.Permission
	role        *opa.Role
	pgxSeeder   seed.DB
	user        map[string]any
	acc         string
	merchant    seed.Seed
}

func TestGetPermissionList(t *testing.T) {
	p := &getPermissionsList{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("permission-list-test")

	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "permission list test",
		&src.TestOptions{
			Paths: []string{
				"feature/get_permissions.feature",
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

func (p *getPermissionsList) aRegisteredPermission(prms *godog.Table) error {
	body, err := p.apiTest.ReadRows(prms, []src.Type{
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
	pgxData, ok := p.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}
	for i := range permissions {
		q, err := p.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
			Tenant: merchant.ID.String(),
		}, permissions[i])
		if err != nil {
			return err
		}
		p.permissions = append(p.permissions, *q)
	}

	return nil
}

func (p *getPermissionsList) aRoleWithTheAbovePermission(role *godog.Table) error {
	name, err := p.apiTest.ReadCellString(role, "name")
	if err != nil {
		return err
	}

	pgxData, ok := p.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}
	tenant := merchant.ID.String()

	permissions := []string{}
	for _, p := range p.permissions {
		permissions = append(permissions, p.ID)
	}

	p.role, err = p.Platform.Opa.CreateRole(context.Background(), opa.Request{
		Tenant: tenant,
	}, opa.CreateRole{
		Name:          name,
		PermissionsID: permissions,
	})

	return err
}

func (p *getPermissionsList) iAmLoggedInAsAMerchantUser() error {
	err := p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           p.user,
	})
	if err != nil {
		return err
	}
	user, ok := p.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	p.acc, err = sso.GetAccessTokenFor(user, &p.Platform.SSO)
	return err
}

func (p *getPermissionsList) iHaveThePermission(perm string) error {
	user, ok := p.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := p.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}
	tenant := merchant.ID.String()
	_, err := p.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}

func (p *getPermissionsList) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := p.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}
	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}
	m.ID = uuid.New()

	p.merchant = seed.Seed{
		Name: "merchant",
		DB:   p.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := p.merchant.Feed(); err != nil {
		return err
	}

	return p.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   p.State.AuthDomains.Merchant.ID,
	})
}

func (p *getPermissionsList) iRequestToGetAllPermissionsUnderMyMerchant() error {
	pgxData, ok := p.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}
	tenant := merchant.ID.String()

	p.apiTest.URL = "/v2/merchants/" + tenant + "/permissions"
	p.apiTest.Method = http.MethodGet
	p.apiTest.SetHeader("Authorization", "Bearer "+p.acc)
	p.apiTest.SendRequest()
	return nil
}

func (p *getPermissionsList) iShouldGetAllPermissionsInMyMerchant(permission *godog.Table) error {
	body, err := p.apiTest.ReadRows(permission, []src.Type{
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

	expectedPermissions := []opa.Permission{}
	responsePermissions := []opa.Permission{}

	if err := p.apiTest.UnmarshalJSON([]byte(body), &expectedPermissions); err != nil {
		return err
	}

	if err := p.apiTest.UnmarshalResponseBodyPath("data", &responsePermissions); err != nil {
		return err
	}

	for _, ep := range expectedPermissions {
		got := false
		for _, q := range responsePermissions {
			if q.Name == ep.Name &&
				q.Description == ep.Description &&
				q.Statement.Action == ep.Statement.Action &&
				q.Statement.Resource == ep.Statement.Resource &&
				q.Statement.Effect == ep.Statement.Effect {
				got = true
			}
			continue
		}
		if !got {
			return fmt.Errorf("expected to get permission: %v", ep)
		}
	}
	return nil
}
func (p *getPermissionsList) theRequestShouldBeSuccessful() error {
	return p.apiTest.AssertStatusCode(http.StatusOK)
}
func (p *getPermissionsList) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := p.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           p.user,
		}); err != nil {
			return nil, err
		}
		err := seed.StarveSeeds([]seed.Seed{
			p.merchant,
		})
		return ctx, err
	})
	ctx.Step(`^A registered permission$`, p.aRegisteredPermission)
	ctx.Step(`^A role with the above permission$`, p.aRoleWithTheAbovePermission)
	ctx.Step(`^I am logged in as a merchant user$`, p.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, p.iHaveThePermission)
	ctx.Step(`^the request should be Successful$`, p.theRequestShouldBeSuccessful)
	ctx.Step(`^I request to get all permissions under my merchant$`, p.iRequestToGetAllPermissionsUnderMyMerchant)
	ctx.Step(`^I should get all permissions in my merchant$`, p.iShouldGetAllPermissionsInMyMerchant)
	ctx.Step(`^A merchant is registered in the system$`, p.aMerchantIsRegisteredInTheSystem)

}
