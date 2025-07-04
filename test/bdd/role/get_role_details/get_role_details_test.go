package getroledetails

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
	"go.uber.org/zap"
)

type getRoleDetails struct {
	test.Instance
	apiTest   src.ApiTest
	role      *opa.Role
	dropDb    func() error
	pgxSeeder seed.DB
	user      map[string]any
	acc       string
	merchant  seed.Seed
}

func TestGetRoleDetails(t *testing.T) {
	g := &getRoleDetails{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	g.Instance, g.dropDb = test.Initiate("../../../../")
	g.pgxSeeder = &test.PgxSeeder{
		DB: g.Conn,
	}
	g.apiTest.InitializeServer(g.Server)
	g.apiTest.RunTest(t, "get role test", &src.TestOptions{
		Paths: []string{
			"feature/get_role_details.feature",
		},
	}, g.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := g.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (g *getRoleDetails) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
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

func (g *getRoleDetails) iAmLoggedInAsAMerchantUser() error {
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

func (g *getRoleDetails) iHaveThePermission(perm string) error {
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

func (g *getRoleDetails) iRequestTheDetailsForTheRole() error {
	pgxData, ok := g.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	g.apiTest.URL = "/api/v2/merchants/" + tenant + "/roles/" + g.role.ID
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SendRequest()

	return nil
}

func (g *getRoleDetails) iShouldSeeTheRoleDetailsReturned(roleDetail *godog.Table) error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	name, err := g.apiTest.ReadCell(roleDetail, "permissions", &src.Type{
		Kind:   src.Array,
		Column: "permissions",
	})
	if err != nil {
		return err
	}

	permissionsList, ok := name.([]string)
	if !ok {
		return fmt.Errorf("error accesing list of permissions")
	}

	role, err := g.apiTest.ReadCellString(roleDetail, "name")
	if err != nil {
		return err
	}

	if err := g.apiTest.AssertBodyColumn("data.name", role); err != nil {
		return err
	}

	for _, permission := range permissionsList {
		if err := g.apiTest.AssertArrayContains("data.permissions", permission); err != nil {
			return err
		}
	}

	return nil
}

func (g *getRoleDetails) theFollowingRoleExistInTheMerchant(roleDetail *godog.Table) error {
	name, err := g.apiTest.ReadCell(roleDetail, "permissions", &src.Type{
		Kind:   src.Array,
		Column: "permissions",
	})
	if err != nil {
		return err
	}

	permissionsList, ok := name.([]string)
	if !ok {
		return fmt.Errorf("error accesing list of permissions")
	}

	tenantPermissions := []string{}

	pgxData, ok := g.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	for _, perm := range permissionsList {
		p := opa.RegisterTenantPermission{
			Name: perm,
			Statement: opa.Statement{
				Effect:   opa.Allow,
				Resource: "payment-gateway:products:" + perm,
				Action:   http.MethodPatch,
				Fields:   []string{"*"},
			},
		}

		permission, err := g.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
			Tenant: merchant.ID.String(),
		}, p)
		if err != nil {
			return err
		}

		tenantPermissions = append(tenantPermissions, permission.ID)
	}

	role, err := g.apiTest.ReadCellString(roleDetail, "name")
	if err != nil {
		return err
	}

	g.role, err = g.Platform.Opa.CreateRole(context.Background(), opa.Request{
		Tenant: merchant.ID.String(),
	}, opa.CreateRole{
		Name:          role,
		PermissionsID: tenantPermissions,
	})

	return err
}

func (g *getRoleDetails) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			g.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		err = g.pgxSeeder.Starve(
			test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data:           g.user,
			},
		)
		if err != nil {
			return ctx, err
		}

		return ctx, seed.StarveSeeds([]seed.Seed{
			g.merchant})
	})
	ctx.Step(`^A merchant is registered in the system$`, g.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, g.iHaveThePermission)
	ctx.Step(`^I request the details for the role$`, g.iRequestTheDetailsForTheRole)
	ctx.Step(`^I should see the role details returned:$`, g.iShouldSeeTheRoleDetailsReturned)
	ctx.Step(`^the following role exist in the merchant:$`, g.theFollowingRoleExistInTheMerchant)
}
