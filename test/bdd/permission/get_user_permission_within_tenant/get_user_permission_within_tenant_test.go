package getuserpermissionwithintenant

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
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

type getTenantPermissionList struct {
	test.Instance
	apiTest src.ApiTest

	permission *opa.Permission

	dropDb    func() error
	pgxSeeder seed.DB
	user      map[string]any
	acc       string
}

func TestGetDomainPermissionDetail(t *testing.T) {
	g := &getTenantPermissionList{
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
			"feature/get_user_permission_within_tenant.feature",
		},
	}, g.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := g.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (g *getTenantPermissionList) aRegisteredPermission(prms *godog.Table) error {
	body, err := g.apiTest.ReadRow(prms, []src.Type{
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

	permission := opa.RegisterTenantPermission{}

	err = json.Unmarshal([]byte(body), &permission)
	if err != nil {
		return err
	}

	if err := g.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: "system",
		DomainID:   g.State.AuthDomains.System.ID,
	}); err != nil {
		return err
	}

	g.permission, err = g.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
		Tenant: g.State.AuthDomains.System.Name,
	}, permission)
	if err != nil {
		return err
	}

	return nil
}

func (g *getTenantPermissionList) iAmLoggedInAsASystemUserAndHaveTheAbovePermission() error {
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
	if err != nil {
		return err
	}

	return g.iHaveThePermission()
}

func (g *getTenantPermissionList) iHaveThePermission() error {
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	_, err := g.AssignRole(
		user,
		g.State.AuthDomains.System.Name,
		"mod",
		[]permission.Permissions{permission.Permissions(g.permission.Name)},
	)

	return err
}

func (g *getTenantPermissionList) iSendRequestToGetMyPermissionsWithinTheSystemDomain() error {
	g.apiTest.URL = "/api/v2/system/users/permissions"
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.Method = http.MethodGet
	g.apiTest.SendRequest()

	return nil
}

func (g *getTenantPermissionList) TheRequestShouldSuccessfully() error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	res := &[]opa.Permission{}

	err := g.apiTest.UnmarshalJSONAt(g.apiTest.ResponseBody, "data", res)
	if err != nil {
		return err
	}

	if len(*res) > 1 {
		return fmt.Errorf("The request should only return a single permission")
	}

	return nil
}

func (g *getTenantPermissionList) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := g.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           g.user,
		})

		return ctx, err
	})

	ctx.Step(`^There is a registered permission$`, g.aRegisteredPermission)
	ctx.Step(`^I am logged in as a system user and have the above permission$`,
		g.iAmLoggedInAsASystemUserAndHaveTheAbovePermission)
	ctx.Step(`^I request to get the my permissions$`,
		g.iSendRequestToGetMyPermissionsWithinTheSystemDomain)
	ctx.Step(`^The Request should be successful$`,
		g.TheRequestShouldSuccessfully)
}
