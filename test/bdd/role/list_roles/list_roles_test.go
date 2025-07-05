package listroles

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
	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type listRole struct {
	test.Instance
	apiTest     src.ApiTest
	permissions []opa.Permission
	role        *opa.Role
	dropDb      func() error
	pgxSeeder   seed.DB
	user        map[string]any
	acc         string
	merchant    seed.Seed
}

func TestListRoles(t *testing.T) {
	l := &listRole{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	l.Instance, l.dropDb = test.Initiate("../../../../")
	l.pgxSeeder = &test.PgxSeeder{
		DB: l.Conn,
	}
	l.apiTest.InitializeServer(l.Server)
	l.apiTest.RunTest(t, "list role test", &src.TestOptions{
		Paths: []string{
			"feature/list_roles.feature",
		},
	}, l.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := l.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (l *listRole) aRegisteredPermission(prms *godog.Table) error {
	body, err := l.apiTest.ReadRows(prms, []src.Type{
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

	pgxData, ok := l.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	for i := range permissions {
		p, err := l.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
			Tenant: merchant.ID.String(),
		}, permissions[i])
		if err != nil {
			return err
		}

		l.permissions = append(l.permissions, *p)
	}

	return nil
}

func (l *listRole) aRoleWithTheAbovePermission(role *godog.Table) error {
	name, err := l.apiTest.ReadCellString(role, "name")
	if err != nil {
		return err
	}

	pgxData, ok := l.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()

	permissions := []string{}
	for _, p := range l.permissions {
		permissions = append(permissions, p.ID)
	}

	l.role, err = l.Platform.Opa.CreateRole(context.Background(), opa.Request{
		Tenant: tenant,
	}, opa.CreateRole{
		Name:          name,
		PermissionsID: permissions,
	})

	return err
}

func (l *listRole) iAmLoggedInAsAMerchantUser() error {
	err := l.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           l.user,
	})
	if err != nil {
		return err
	}

	user, ok := l.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	l.acc, err = sso.GetAccessTokenFor(user, &l.Platform.SSO)

	return err
}

func (l *listRole) iHaveThePermission(perm string) error {
	user, ok := l.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := l.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	_, err := l.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (l *listRole) iShouldSeeTheRolesRegisteredFor(_ string) error {
	if err := l.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	resp := []opa.Role{}
	if err := l.apiTest.UnmarshalResponseBodyPath("data", &resp); err != nil {
		return err
	}

	for _, r := range resp {
		if r.ID == l.role.ID {
			return utils.StructEqual(r, *l.role, []string{
				"Name",
				"Permissions",
			})
		}
	}

	return nil
}

func (l *listRole) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := l.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	l.merchant = seed.Seed{
		Name: "merchant",
		DB:   l.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := l.merchant.Feed(); err != nil {
		return err
	}

	return l.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   l.State.AuthDomains.Merchant.ID,
	})
}

func (l *listRole) iRequestTheRolesFor(_ string) error {
	pgxData, ok := l.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	l.apiTest.URL = "/api/v2/merchants/" + tenant + "/roles"
	l.apiTest.Method = http.MethodGet
	l.apiTest.SetHeader("Authorization", "Bearer "+l.acc)
	l.apiTest.SendRequest()

	return nil
}

func (l *listRole) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			l.Logger.Error(ctx, "error after scenario", zap.Error(err))
			return ctx, nil
		}

		return ctx, seed.StarveSeeds([]seed.Seed{
			l.merchant, {
				Name: "users",
				DB:   l.pgxSeeder,
				Data: test.PgxSeederTable{
					TableName:      "users",
					PrimaryKeyName: "id",
					Data:           l.user,
				},
			},
		},
		)
	})
	ctx.Step(`^A registered permission$`, l.aRegisteredPermission)
	ctx.Step(`^A role with the above permission$`, l.aRoleWithTheAbovePermission)
	ctx.Step(`^I am logged in as a merchant user$`, l.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, l.iHaveThePermission)
	ctx.Step(`^I should see the roles registered for "([^"]*)"$`, l.iShouldSeeTheRolesRegisteredFor)
	ctx.Step(`^A merchant is registered in the system$`, l.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I request the roles for "([^"]*)"$`, l.iRequestTheRolesFor)
}
