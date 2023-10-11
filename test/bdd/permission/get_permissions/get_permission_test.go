package getpermissions

import (
	"context"
	"fmt"
	"net/http"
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
	pgxSeeder           seed.DB
	user                map[string]any
	acc                 string
}

func TestGetPermissionList(t *testing.T) {
	p := &getPermissionsList{
		user: map[string]any{
			"id":     "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
			"sso_id": "248d227f-27ce-446d-9407-2c94d0037f24",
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

func (p *getPermissionsList) aRegisteredPermissionUnderCorporate(corporate string, permission *godog.Table) error {
	body, err := p.apiTest.ReadRow(permission, []src.Type{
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

	if err := p.apiTest.UnmarshalJSON([]byte(body), &p.tenantPermission); err != nil {
		return err
	}

	p.tenant = opa.CreateTenant{
		TenantName: corporate,
		DomainID:   p.domain.ID,
	}

	if err := p.Platform.Opa.CreateTenant(context.Background(), p.tenant); err != nil {
		return err
	}

	p.authParam.Tenant = corporate
	if _, err := p.Platform.Opa.CreateTenantPermission(
		context.Background(),
		p.authParam, p.tenantPermission,
	); err != nil {
		return err
	}
	return nil
}

func (p *getPermissionsList) iHaveARegisteredPermissionUnderDomain(domain string, permission *godog.Table) error {
	body, err := p.apiTest.ReadRow(permission, []src.Type{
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
	if err := p.apiTest.UnmarshalJSON([]byte(body), &p.domainPermission); err != nil {
		return err
	}
	p.domain.ID = uuid.New().String()
	p.domain.Name = domain
	p.domainPermission.Domains = []string{
		p.domain.ID,
	}
	if err := p.Platform.Opa.RegisterPermission(context.Background(), p.domainPermission); err != nil {
		return err
	}
	return nil
}

func (p *getPermissionsList) iRequestToGetAllPermissionsUnderMyCorporate() error {
	p.apiTest.URL = "/v2/system/" + p.tenant.TenantName + "/permissions"
	p.apiTest.Method = http.MethodGet
	p.apiTest.SetHeader("Authorization", "Bearer "+p.acc)
	p.apiTest.SendRequest()
	return nil
}

func (p *getPermissionsList) iShouldGetAllPermissionsInMyCorporate(permission *godog.Table) error {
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

	if err := p.apiTest.UnmarshalJSON([]byte(body), &p.expectedPermissions); err != nil {
		return err
	}

	if err := p.apiTest.UnmarshalJSON(p.apiTest.ResponseBody, &p.result); err != nil {
		return err
	}

	if err := p.apiTest.AssertEqual(p.result.OK, true); err != nil {
		return err
	}

	for _, ep := range p.expectedPermissions {
		got := false
		for _, q := range p.result.Data {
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
	if err := p.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	return nil
}
func (p *getPermissionsList) iAmLoggedIn() error {
	err := p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           p.user,
	})
	if err != nil {
		return err
	}
	user, ok := p.user["id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	p.acc, err = sso.GetAccessTokenFor(user, &p.Platform.SSO)
	return err
}
func (p *getPermissionsList) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := p.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           p.user,
		})
		if err != nil {
			return nil, err
		}
		return ctx, nil
	})
	ctx.Step(`^I am logged in$`, p.iAmLoggedIn)
	ctx.Step(`^the request should be Successful$`, p.theRequestShouldBeSuccessful)
	ctx.Step(`^a registered permission under corporate "([^"]*)"$`, p.aRegisteredPermissionUnderCorporate)
	ctx.Step(`^I have a registered permission under domain "([^"]*)"$`, p.iHaveARegisteredPermissionUnderDomain)
	ctx.Step(`^I request to get all permissions under my corporate$`, p.iRequestToGetAllPermissionsUnderMyCorporate)
	ctx.Step(`^I should get all permissions in my corporate$`, p.iShouldGetAllPermissionsInMyCorporate)
}
