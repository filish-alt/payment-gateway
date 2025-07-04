package revokerole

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

type revokeRole struct {
	test.Instance
	apiTest   src.ApiTest
	role      *opa.Role
	dropDb    func() error
	pgxSeeder seed.DB
	user      map[string]any
	acc       string
	u         seed.Seed
	merchant  seed.Seed
}

func TestRevokeRoles(t *testing.T) {
	r := &revokeRole{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	r.Instance, r.dropDb = test.Initiate("../../../../")
	r.pgxSeeder = &test.PgxSeeder{
		DB: r.Conn,
	}
	r.apiTest.InitializeServer(r.Server)
	r.apiTest.RunTest(t, "revoke role test", &src.TestOptions{
		Paths: []string{
			"feature/revoke_role.feature",
		},
	}, r.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := r.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}
func (r *revokeRole) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := r.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	r.merchant = seed.Seed{
		Name: "merchant",
		DB:   r.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := r.merchant.Feed(); err != nil {
		return err
	}

	return r.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   r.State.AuthDomains.Merchant.ID,
	})
}

func (r *revokeRole) aRoleExistsWithPermission(role, perm string) error {
	p := opa.RegisterTenantPermission{
		Name: perm,
		Statement: opa.Statement{
			Effect:   opa.Allow,
			Resource: "payment-gateway:products:update",
			Action:   http.MethodPatch,
			Fields:   []string{"*"},
		},
	}

	pgxData, ok := r.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	registeredPermission, err := r.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
		Tenant: merchant.ID.String(),
	}, p)
	if err != nil {
		return err
	}

	r.role, err = r.Platform.Opa.CreateRole(context.Background(), opa.Request{
		Tenant: merchant.ID.String(),
	}, opa.CreateRole{
		Name:          role,
		PermissionsID: []string{registeredPermission.ID},
	})

	return err
}

func (r *revokeRole) iAmLoggedInAsAMerchantUser() error {
	err := r.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           r.user,
	})
	if err != nil {
		return err
	}

	user, ok := r.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	r.acc, err = sso.GetAccessTokenFor(user, &r.Platform.SSO)

	return err
}

func (r *revokeRole) iHaveThePermission(perm string) error {
	user, ok := r.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := r.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	_, err := r.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (r *revokeRole) iRevokeTheRoleFromUser(_, _ string) error {
	user, ok := r.u.Data.(test.PgxSeederTable).Data.(map[string]interface{})["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := r.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()

	r.apiTest.SetBodyMap(map[string]interface{}{
		"role_id": r.role.ID,
	})

	r.apiTest.URL = "/api/v2/merchants/" + tenant + "/users/" + user + "/roles"
	r.apiTest.Method = http.MethodPatch
	r.apiTest.SetHeader("Authorization", "Bearer "+r.acc)
	r.apiTest.SendRequest()

	return nil
}

func (r *revokeRole) userHasRole(_, _ string) error {
	ssoID := "42f0ba99-e5c0-4292-a515-6ccc439372b0"
	r.u = seed.Seed{
		Name: "users",
		DB:   r.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":     uuid.NewString(),
				"sso_id": ssoID,
			},
		},
	}

	if err := r.u.Feed(); err != nil {
		return err
	}

	pgxData, ok := r.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	err := r.Platform.Opa.AssignRole(context.Background(), opa.Request{
		Tenant: merchant.ID.String(),
	},
		opa.AssignRole{
			UserID: ssoID,
			RoleID: r.role.ID,
		})

	return err
}

func (r *revokeRole) userShouldNotBeAbleTo(_, _ string) error {
	user, ok := r.u.Data.(test.PgxSeederTable).Data.(map[string]interface{})["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := r.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	authorized, err := r.Platform.Opa.Authorize(context.Background(), opa.Request{
		Tenant:   merchant.ID.String(),
		Subject:  user,
		Resource: "payment-gateway:products:update",
		Action:   http.MethodPatch,
		Fields:   []string{"*"},
	})
	if err != nil {
		return err
	}

	if authorized {
		return fmt.Errorf("user should not be able to update products")
	}

	return nil
}

func (r *revokeRole) userShouldNotHaveTheRole(_, _ string) error {
	if err := r.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	pgxData, ok := r.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	userRoles, err := r.Platform.Opa.GetUsersRolesWithinTenant(context.Background(), opa.Request{
		Tenant: merchant.ID.String(),
	}, "")
	if err != nil {
		return err
	}

	exits := false

	for _, ur := range userRoles.Data {
		for _, role := range ur.Roles {
			user, ok := r.u.Data.(test.PgxSeederTable).Data.(map[string]interface{})["sso_id"].(string)
			if !ok {
				return fmt.Errorf("invalid user id")
			}

			if role.RoleName == r.role.Name && ur.UserID.String() == user {
				exits = true
				break
			}
		}

		if exits {
			break
		}
	}

	if exits {
		return fmt.Errorf("user should not have the role")
	}

	return nil
}

func (r *revokeRole) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			r.Logger.Error(ctx, "error after scenario", zap.Error(err))
			return ctx, nil
		}

		if err := r.pgxSeeder.Starve(
			test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data:           r.user,
			},
		); err != nil {
			return ctx, err
		}

		return ctx, seed.StarveSeeds([]seed.Seed{
			r.merchant,
			r.u,
		})
	})
	ctx.Step(`^A merchant is registered in the system$`, r.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^A role "([^"]*)" exists with "([^"]*)" permission$`, r.aRoleExistsWithPermission)
	ctx.Step(`^I am logged in as a merchant user$`, r.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, r.iHaveThePermission)
	ctx.Step(`^I revoke the role "([^"]*)" from user "([^"]*)"$`, r.iRevokeTheRoleFromUser)
	ctx.Step(`^User "([^"]*)" has role "([^"]*)"$`, r.userHasRole)
	ctx.Step(`^user "([^"]*)" should not be able to "([^"]*)"$`, r.userShouldNotBeAbleTo)
	ctx.Step(`^user "([^"]*)" should not have the role "([^"]*)"$`, r.userShouldNotHaveTheRole)
}
