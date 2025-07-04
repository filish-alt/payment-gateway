package updaterole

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

type updateRole struct {
	test.Instance
	apiTest   src.ApiTest
	role      *opa.Role
	dropDb    func() error
	pgxSeeder seed.DB
	user      map[string]any
	acc       string
	merchant  seed.Seed
}

func TestUpdateRoles(t *testing.T) {
	u := &updateRole{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	u.Instance, u.dropDb = test.Initiate("../../../../")
	u.pgxSeeder = &test.PgxSeeder{
		DB: u.Conn,
	}
	u.apiTest.InitializeServer(u.Server)
	u.apiTest.RunTest(t, "update role test", &src.TestOptions{
		Paths: []string{
			"feature/update_role.feature",
		},
	}, u.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := u.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (u *updateRole) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := u.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	u.merchant = seed.Seed{
		Name: "merchant",
		DB:   u.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := u.merchant.Feed(); err != nil {
		return err
	}

	return u.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   u.State.AuthDomains.Merchant.ID,
	})
}

func (u *updateRole) aRoleExistsWithPermission(role, perm string) error {
	p := opa.RegisterTenantPermission{
		Name: perm,
		Statement: opa.Statement{
			Effect:   opa.Allow,
			Resource: "payment-gateway:products:update",
			Action:   http.MethodPatch,
			Fields:   []string{"*"},
		},
	}

	pgxData, ok := u.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	permission, err := u.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
		Tenant: merchant.ID.String(),
	}, p)
	if err != nil {
		return err
	}

	u.role, err = u.Platform.Opa.CreateRole(context.Background(), opa.Request{
		Tenant: merchant.ID.String(),
	}, opa.CreateRole{
		Name:          role,
		PermissionsID: []string{permission.ID},
	})

	return err
}

func (u *updateRole) iAmLoggedInAsAMerchantUser() error {
	err := u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           u.user,
	})
	if err != nil {
		return err
	}

	user, ok := u.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	u.acc, err = sso.GetAccessTokenFor(user, &u.Platform.SSO)

	return err
}

func (u *updateRole) iHaveThePermission(perm string) error {
	user, ok := u.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := u.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	_, err := u.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (u *updateRole) iSendARequestToUpdateTheRole() error {
	pgxData, ok := u.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	u.apiTest.URL = "/api/v2/merchants/" + tenant + "/roles/" + u.role.ID
	u.apiTest.Method = http.MethodPatch
	u.apiTest.SetHeader("Authorization", "Bearer "+u.acc)
	u.apiTest.SendRequest()

	return nil
}

func (u *updateRole) iWantToUpdateTheRoleWithTheFollowingPermissions(perms *godog.Table) error {
	var permissions struct {
		PermissionsID []string `json:"permissions_id"`
	}

	body, err := u.apiTest.ReadRow(perms, []src.Type{
		{
			Column: "permissions_id",
			Kind:   src.Array,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &permissions)
	if err != nil {
		return err
	}

	tenantPermissions := []string{}

	pgxData, ok := u.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	for _, perm := range permissions.PermissionsID {
		p := opa.RegisterTenantPermission{
			Name: perm,
			Statement: opa.Statement{
				Effect:   opa.Allow,
				Resource: "payment-gateway:products:something",
				Action:   http.MethodPatch,
				Fields:   []string{"*"},
			},
		}

		permission, err := u.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
			Tenant: merchant.ID.String(),
		}, p)
		if err != nil {
			return err
		}

		tenantPermissions = append(tenantPermissions, permission.ID)
	}

	u.apiTest.SetBodyMap(map[string]interface{}{
		"permissions_id": tenantPermissions,
	})

	return nil
}

func (u *updateRole) myRequestShouldFailWith(message string) error {
	return u.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
}

func (u *updateRole) theRequestShouldBeSuccessful() error {
	return u.apiTest.AssertStatusCode(http.StatusOK)
}

func (u *updateRole) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			u.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		err = u.pgxSeeder.Starve(
			test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data:           u.user,
			},
		)
		if err != nil {
			u.Logger.Error(ctx, "error after scenario", zap.Error(err))
			return ctx, err
		}

		return ctx, seed.StarveSeeds([]seed.Seed{
			u.merchant})
	})
	ctx.Step(`^A merchant is registered in the system$`, u.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^A role "([^"]*)" exists with "([^"]*)" permission$`, u.aRoleExistsWithPermission)
	ctx.Step(`^I am logged in as a merchant user$`, u.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, u.iHaveThePermission)
	ctx.Step(`^I send a request to update the role$`, u.iSendARequestToUpdateTheRole)
	ctx.Step(`^I  want to update the role with the following permissions:$`,
		u.iWantToUpdateTheRoleWithTheFollowingPermissions)
	ctx.Step(`^the request should be Successful$`, u.theRequestShouldBeSuccessful)
	ctx.Step(`^my request should fail with "([^"]*)"$`, u.myRequestShouldFailWith)
}
