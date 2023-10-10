package getpermissions

import (
	"context"
	"fmt"
	"net/http"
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
	apiTest   src.ApiTest
	tenant    opa.CreateTenant
	authParam opa.Request
	domain    struct {
		// ID is the unique identifier for the domain
		// It is automatically generated when the domain is created.
		ID string `json:"id"`
		//Name is the name of the domain
		Name string `json:"name"`
	}
	tenantPermission opa.RegisterTenantPermission
	domainPermission opa.RegisterPermission
	result           struct {
		OK   bool             `json:"ok"`
		Data []opa.Permission `json:"data"`
	}
	expectedPermissions []opa.Permission
	dropDb              func() error
	pgxSeeder           seed.DB
	user                map[string]any
	acc                 string
}

func TestGetPermissionList(t *testing.T) {
	g := &getPermissionsList{
		user: map[string]any{
			"id":                  "9c175888-d898-4761-b7eb-3bf3ab6a22ea",
			"personal_account_id": "id",
		},
	}
	g.Instance, g.dropDb = test.Initiate("../../../../")
	g.pgxSeeder = &test.PgxSeeder{
		DB: g.Conn,
	}
	g.apiTest.InitializeServer(g.Server)
	g.apiTest.RunTest(t, "get permissions list test", &src.TestOptions{
		Paths: []string{
			"feature/get_permissions.feature",
		},
	}, g.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := g.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (g *getPermissionsList) aRegisteredPermissionUnderCorporate(corporate string, permission *godog.Table) error {
	body, err := g.apiTest.ReadRow(permission, []src.Type{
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
			Columns: []string{
				"action", "fields", "resource", "effect",
			},
			Kind: src.Object,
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

	if err := g.apiTest.UnmarshalJSON([]byte(body), &g.tenantPermission); err != nil {
		return err
	}

	g.tenant = opa.CreateTenant{
		TenantName: corporate,
		DomainID:   g.domain.ID,
	}

	if err := g.Platform.Opa.CreateTenant(context.Background(), g.tenant); err != nil {
		return err
	}

	g.authParam.Tenant = corporate
	if _, err := g.Platform.Opa.CreateTenantPermission(
		context.Background(),
		g.authParam, g.tenantPermission,
	); err != nil {
		return err
	}
	return nil
}

func (g *getPermissionsList) iHaveARegisteredPermissionUnderDomain(domain string, permission *godog.Table) error {
	body, err := g.apiTest.ReadRow(permission, []src.Type{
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
			Columns: []string{
				"action", "fields", "resource", "effect",
			},
			Kind: src.Object,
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
	if err := g.apiTest.UnmarshalJSON([]byte(body), &g.domainPermission); err != nil {
		return err
	}
	g.domain.ID = uuid.New().String()
	g.domain.Name = domain
	g.domainPermission.Domains = []string{
		g.domain.ID,
	}
	if err := g.Platform.Opa.RegisterPermission(context.Background(), g.domainPermission); err != nil {
		return err
	}
	return nil
}

func (g *getPermissionsList) iRequestToGetAllPermissionsUnderMyCorporate() error {
	g.apiTest.URL = "/v2/merchants/" + g.tenant.TenantName + "/permissions"
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SendRequest()
	return nil
}

func (g *getPermissionsList) iShouldGetAllPermissionsInMyCorporate(permission *godog.Table) error {
	body, err := g.apiTest.ReadRows(permission, []src.Type{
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

	if err := g.apiTest.UnmarshalJSON([]byte(body), &g.expectedPermissions); err != nil {
		return err
	}

	if err := g.apiTest.UnmarshalJSON(g.apiTest.ResponseBody, &g.result); err != nil {
		return err
	}

	if err := g.apiTest.AssertEqual(g.result.OK, true); err != nil {
		return err
	}

	for _, ep := range g.expectedPermissions {
		got := false
		for _, p := range g.result.Data {
			if p.Name == ep.Name &&
				p.Description == ep.Description &&
				p.Statement.Action == ep.Statement.Action &&
				p.Statement.Resource == ep.Statement.Resource &&
				p.Statement.Effect == ep.Statement.Effect {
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
func (g *getPermissionsList) theRequestShouldBeSuccessful() error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	return nil
}
func (g *getPermissionsList) iAmLoggedIn() error {
	err := g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           g.user,
	})
	if err != nil {
		return err
	}
	user, ok := g.user["id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	g.acc, err = sso.GetAccessTokenFor(user, &g.Platform.SSO)
	return err
}
func (g *getPermissionsList) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := g.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           g.user,
		})
		if err != nil {
			return nil, err
		}
		return ctx, nil
	})
	ctx.Step(`^I am logged in$`, g.iAmLoggedIn)
	ctx.Step(`^the request should be Successful$`, g.theRequestShouldBeSuccessful)
	ctx.Step(`^a registered permission under corporate "([^"]*)"$`, g.aRegisteredPermissionUnderCorporate)
	ctx.Step(`^I have a registered permission under domain "([^"]*)"$`, g.iHaveARegisteredPermissionUnderDomain)
	ctx.Step(`^I request to get all permissions under my corporate$`, g.iRequestToGetAllPermissionsUnderMyCorporate)
	ctx.Step(`^I should get all permissions in my corporate$`, g.iShouldGetAllPermissionsInMyCorporate)
}
