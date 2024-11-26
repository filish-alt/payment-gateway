package deleterole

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

type deleteRoleTest struct {
	test.Instance
	apiTest     src.ApiTest
	role        *opa.Role
	dropDb      func() error
	pgxSeeder   seed.DB
	user        map[string]any
	acc         string
	merchant    seed.Seed
	permissions []opa.Permission
}

func TestDeleteRole(t *testing.T) {
	u := &deleteRoleTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	u.Instance, u.dropDb = test.Initiate("../../../../")
	u.pgxSeeder = &test.PgxSeeder{
		DB: u.Conn,
	}
	u.apiTest.InitializeServer(u.Server)
	u.apiTest.RunTest(t, "delete role test", &src.TestOptions{
		Paths: []string{
			"feature/delete_role.feature",
		},
	}, u.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := u.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (d *deleteRoleTest) aRegisteredPermission(prms *godog.Table) error {
	body, err := d.apiTest.ReadRows(prms, []src.Type{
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
	pgxData, ok := d.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}
	for i := range permissions {
		p, err := d.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
			Tenant: merchant.ID.String(),
		}, permissions[i])
		if err != nil {
			return err
		}
		d.permissions = append(d.permissions, *p)
	}

	return nil
}

func (d *deleteRoleTest) aRoleWithTheAbovePermission(role *godog.Table) error {
	name, err := d.apiTest.ReadCellString(role, "name")
	if err != nil {
		return err
	}
	pgxData, ok := d.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}
	tenant := merchant.ID.String()

	permissions := []string{}
	for _, p := range d.permissions {
		permissions = append(permissions, p.ID)
	}

	d.role, err = d.Platform.Opa.CreateRole(context.Background(), opa.Request{
		Tenant: tenant,
	}, opa.CreateRole{
		Name:          name,
		PermissionsID: permissions,
	})

	return err
}

func (d *deleteRoleTest) iAmLoggedInAsAMerchantUser() error {
	err := d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           d.user,
	})
	if err != nil {
		return err
	}
	user, ok := d.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	d.acc, err = sso.GetAccessTokenFor(user, &d.Platform.SSO)
	return err
}

func (d *deleteRoleTest) iHaveThePermission(perm string) error {
	user, ok := d.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := d.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}
	tenant := merchant.ID.String()
	_, err := d.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}

func (d *deleteRoleTest) iSendARequestToDeleteTheRole() error {
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.Method = http.MethodDelete
	d.apiTest.SetHeader("Authorization", "Bearer "+d.acc)
	d.apiTest.SendRequest()
	return nil
}
func (d *deleteRoleTest) iWantToDeleteRole(_ string) error {
	pgxData, ok := d.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}
	tenant := merchant.ID.String()
	d.apiTest.URL = "/v2/merchants/" + tenant + "/roles/" + d.role.ID
	return nil
}

func (d *deleteRoleTest) theRoleShouldBeDeleted() error {
	return d.apiTest.AssertStatusCode(http.StatusOK)
}

func (d *deleteRoleTest) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := d.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}
	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}
	m.ID = uuid.New()

	d.merchant = seed.Seed{
		Name: "merchant",
		DB:   d.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := d.merchant.Feed(); err != nil {
		return err
	}

	return d.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   d.State.AuthDomains.Merchant.ID,
	})
}

func (d *deleteRoleTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^A registered permission$`, d.aRegisteredPermission)
	ctx.Step(`^A role with the above permission$`, d.aRoleWithTheAbovePermission)
	ctx.Step(`^I am logged in as a merchant user$`, d.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, d.iHaveThePermission)
	ctx.Step(`^I send a request to delete the role$`, d.iSendARequestToDeleteTheRole)
	ctx.Step(`^I want to delete "([^"]*)" role$`, d.iWantToDeleteRole)
	ctx.Step(`^the role should be deleted$`, d.theRoleShouldBeDeleted)
	ctx.Step(`^A merchant is registered in the system$`, d.aMerchantIsRegisteredInTheSystem)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			d.Logger.Error(ctx, "error after scenario", zap.Error(err))
			return ctx, nil
		}
		err = d.Instance.PersistDB.TruncateTable(context.Background(), d.Instance.Logger,
			[]string{"users"})
		if err != nil {
			d.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
