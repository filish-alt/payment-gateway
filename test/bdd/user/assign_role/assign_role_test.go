package user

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

type assignRole struct {
	test.Instance
	apiTest    src.ApiTest
	permission *opa.Permission
	role       *opa.Role
	dropDb     func() error
	pgxSeeder  seed.DB
	user       map[string]any
	acc        string
	u          seed.Seed
	merchant   seed.Seed
}

func TestAssignRoles(t *testing.T) {
	a := &assignRole{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	a.Instance, a.dropDb = test.Initiate("../../../../")
	a.pgxSeeder = &test.PgxSeeder{
		DB: a.Conn,
	}
	a.apiTest.InitializeServer(a.Server)
	a.apiTest.RunTest(t, "assign role test", &src.TestOptions{
		Paths: []string{
			"feature/assign_role.feature",
		},
	}, a.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := a.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (a *assignRole) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := a.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	a.merchant = seed.Seed{
		Name: "merchant",
		DB:   a.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := a.merchant.Feed(); err != nil {
		return err
	}

	return a.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   a.State.AuthDomains.Merchant.ID,
	})
}

func (a *assignRole) aRegisteredPermissionIsAvailable(perm *godog.Table) error {
	body, err := a.apiTest.ReadRow(perm, []src.Type{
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

	p := opa.RegisterTenantPermission{}
	if err := a.apiTest.UnmarshalJSON([]byte(body), &p); err != nil {
		return err
	}

	pgxData, ok := a.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	a.permission, err = a.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
		Tenant: merchant.ID.String(),
	}, p)

	return err
}

func (a *assignRole) aRoleWithPermissionExists(role, _ string) error {
	var err error

	pgxData, ok := a.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	a.role, err = a.Platform.Opa.CreateRole(context.Background(), opa.Request{
		Tenant: merchant.ID.String(),
	}, opa.CreateRole{
		Name:          role,
		PermissionsID: []string{a.permission.ID},
	})

	return err
}

func (a *assignRole) iAmLoggedInAsAMerchantUser() error {
	err := a.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           a.user,
	})
	if err != nil {
		return err
	}

	user, ok := a.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	a.acc, err = sso.GetAccessTokenFor(user, &a.Platform.SSO)

	return err
}

func (a *assignRole) iAssignTheRoleToUser(_, _ string) error {
	pgxData, ok := a.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()

	user, ok := a.u.Data.(test.PgxSeederTable).Data.(map[string]interface{})["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	a.apiTest.SetBodyMap(map[string]interface{}{
		"role": a.role.ID,
	})

	a.apiTest.URL = "/api/v2/merchants/" + tenant + "/users/" + user + "/roles"
	a.apiTest.Method = http.MethodPost
	a.apiTest.SetHeader("Authorization", "Bearer "+a.acc)
	a.apiTest.SendRequest()

	return nil
}

func (a *assignRole) iHaveThePermission(perm string) error {
	user, ok := a.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := a.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	_, err := a.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (a *assignRole) theFollowingUsersAreRegistered(_ *godog.Table) error {
	a.u = seed.Seed{
		Name: "users",
		DB:   a.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":     uuid.NewString(),
				"sso_id": "42f0ba99-e5c0-4292-a515-6ccc439372b0",
			},
		},
	}

	return a.u.Feed()
}

func (a *assignRole) userShouldHaveTheRole(_, _ string) error {
	if err := a.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	pgxData, ok := a.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()

	userRoles, err := a.Platform.Opa.GetUsersRolesWithinTenant(context.Background(), opa.Request{Tenant: tenant}, "")
	if err != nil {
		return err
	}

	exits := false

	for _, ur := range userRoles.Data {
		user, ok := a.u.Data.(test.PgxSeederTable).Data.(map[string]interface{})["sso_id"].(string)
		if !ok {
			return fmt.Errorf("invalid user id")
		}

		for _, role := range ur.Roles {
			if role.RoleName == a.role.Name && ur.UserID.String() == user {
				exits = true
				break
			}
		}

		if exits {
			break
		}
	}

	if !exits {
		return fmt.Errorf("user should have the role")
	}

	return nil
}

func (a *assignRole) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			a.Logger.Error(ctx, "error after scenario", zap.Error(err))
			return ctx, nil
		}

		return ctx, seed.StarveSeeds([]seed.Seed{
			a.merchant, {
				Name: "users",
				DB:   a.pgxSeeder,
				Data: test.PgxSeederTable{
					TableName:      "users",
					PrimaryKeyName: "id",
					Data:           a.user,
				},
			},
			a.u,
		},
		)
	})
	ctx.Step(`^A merchant is registered in the system$`, a.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^A registered permission is available$`, a.aRegisteredPermissionIsAvailable)
	ctx.Step(`^A role "([^"]*)" with permission "([^"]*)" exists$`, a.aRoleWithPermissionExists)
	ctx.Step(`^I am logged in as a merchant user$`, a.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I assign the role "([^"]*)" to user "([^"]*)"$`, a.iAssignTheRoleToUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, a.iHaveThePermission)
	ctx.Step(`^The following users are registered$`, a.theFollowingUsersAreRegistered)
	ctx.Step(`^user "([^"]*)" should have the role "([^"]*)"$`, a.userShouldHaveTheRole)
}
