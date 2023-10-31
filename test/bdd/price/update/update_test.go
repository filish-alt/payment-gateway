package creatpriceconfig_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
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

type updatePriceConfig struct {
	test.Instance
	apiTest     src.ApiTest
	pgxSeeder   seed.DB
	branch      dto.Branch
	product     dto.Product
	price       dto.Price
	currency    dto.Currency
	acc         string
	merchant    seed.Seed
	permissions []opa.Permission
	role        *opa.Role
	user        map[string]any
}

func TestUpdatePriceConfig(t *testing.T) {
	d := &updatePriceConfig{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	d.Instance = instance
	d.Instance.Logger.Named("update-price-config-test")
	d.pgxSeeder = &test.PgxSeeder{
		DB: d.Instance.Conn,
	}
	d.apiTest.InitializeServer(d.Instance.Server)
	d.apiTest.RunTest(t, "update price config test",
		&src.TestOptions{
			Paths: []string{
				"feature/update.feature",
			},
		},
		d.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})

}

func (d *updatePriceConfig) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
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

func (d *updatePriceConfig) aRegisteredPermission(prms *godog.Table) error {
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

	for i := range permissions {
		p, err := d.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
			Tenant: d.merchant.Data.(test.PgxSeederTable).Data.(dto.Merchant).ID.String(),
		}, permissions[i])
		if err != nil {
			return err
		}
		d.permissions = append(d.permissions, *p)
	}

	return nil
}

func (d *updatePriceConfig) aRoleWithTheAbovePermission(role *godog.Table) error {
	name, err := d.apiTest.ReadCellString(role, "name")
	if err != nil {
		return err
	}

	tenant := d.merchant.Data.(test.PgxSeederTable).Data.(dto.Merchant).ID.String()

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

func (d *updatePriceConfig) iAmLoggedInAsAMerchantUser() error {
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

func (d *updatePriceConfig) iHaveThePermission(perm string) error {
	user, ok := d.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := d.merchant.Data.(test.PgxSeederTable).Data.(dto.Merchant).ID.String()
	_, err := d.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}

func (d *updatePriceConfig) thereIsRegisteredPriceConfiguration(plan *godog.Table) error {
	var err error
	// seed test merchant data
	tenant := d.merchant.Data.(test.PgxSeederTable).Data.(dto.Merchant).ID

	//seed test branch data
	d.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         tenant,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "251988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           d.branch,
	})
	if err != nil {
		d.Instance.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}

	//seed test product data
	d.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		BranchID:    d.branch.ID,
		Description: "Sewasew music stream",
		MerchantID:  tenant,
	}
	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          d.product.ID,
			"name":        d.product.Name,
			"branch_id":   d.branch.ID,
			"merchant_id": d.product.MerchantID,
			"description": d.product.Description,
		},
	})
	if err != nil {
		d.Instance.Logger.Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
		return err
	}
	//seed test merchant data
	priceconfg, err := d.apiTest.ReadRow(plan, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
		{
			Column: "expiration",
			Kind:   src.Any,
		},
		{
			Column: "recurring_cycle",
			Kind:   src.Number,
		},
		{
			Column: "frequency_interval",
			Kind:   src.Number,
		},
		{
			Column: "immediate_cancel_require",
			Kind:   src.Any,
		},
	}, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(priceconfg), &d.price)
	if err != nil {
		return err
	}
	//test currency data
	d.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           d.currency,
	})
	if err != nil {
		d.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	d.price.ID = uuid.New()
	return d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "prices",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                 d.price.ID,
			"name":               d.price.Name,
			"product_id":         d.product.ID,
			"currency_id":        d.currency.ID,
			"description":        d.price.Description,
			"expiration":         d.price.Expiration,
			"frequency":          d.price.Frequency,
			"recurring_cycle":    d.price.RecurringCycle,
			"frequency_interval": d.price.FrequencyInterval,
			"grace_period":       d.price.GracePeriod,
		},
	})
}

func (d *updatePriceConfig) iWantToUpdatePriceConfigurationWith(plan *godog.Table) error {

	//seed test merchant data
	priceConfig, err := d.apiTest.ReadRow(plan, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
		{
			Column: "expiration",
			Kind:   src.Any,
		},
		{
			Column: "immediate_cancel_require",
			Kind:   src.Any,
		},
		{
			Column: "frequency",
			Kind:   src.Any,
		},
	}, true)

	if err != nil {
		return err
	}
	d.apiTest.Body = priceConfig
	return nil

}

func (d *updatePriceConfig) iWantToUpdatePriceConfigurationWithWrongInput(plan *godog.Table) error {

	//seed test merchant data
	priceConfig, err := d.apiTest.ReadRow(plan, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
		{
			Column: "expiration",
			Kind:   src.Any,
		},
		{
			Column: "immediate_cancel_require",
			Kind:   src.Any,
		},
		{
			Column: "frequency_interval",
			Kind:   src.Number,
		},
		{
			Column: "recurring_cycle",
			Kind:   src.Number,
		},
		{
			Column: "grace_period",
			Kind:   src.Any,
		},
		{
			Column: "frequency",
			Kind:   src.Any,
		},
		{
			Column: "immediate_cancel_require",
			Kind:   src.Any,
		},
	}, true)

	if err != nil {
		return err
	}
	d.apiTest.Body = priceConfig
	return nil

}

func (d *updatePriceConfig) whenTheUserSendUpdatePriceConfigRequest() error {
	tenant := d.merchant.Data.(test.PgxSeederTable).Data.(dto.Merchant).ID.String()

	d.apiTest.URL = "/v2/merchants/" + tenant + "/prices/" + d.price.ID.String()
	d.apiTest.Method = http.MethodPatch
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SetHeader("Authorization", "Bearer "+d.acc)
	d.apiTest.SendRequest()
	return nil
}
func (d *updatePriceConfig) PriceConfigShouldBeUpdated() error {
	return d.apiTest.AssertStatusCode(http.StatusOK)
}

func (d *updatePriceConfig) theRequestShouldBeFailedWithStatusCode() error {
	return d.apiTest.AssertStatusCode(http.StatusNotFound)
}

func (d *updatePriceConfig) theResponseShouldBe(updatedPlan *godog.Table) error {

	data, err := d.apiTest.ReadRow(updatedPlan, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
		{
			Column: "expiration",
			Kind:   src.Any,
		},
		{
			Column: "frequency_interval",
			Kind:   src.Number,
		},
		{
			Column: "recurring_cycle",
			Kind:   src.Number,
		},
		{
			Column: "immediate_cancel_require",
			Kind:   src.Any,
		},
	}, true)
	if err != nil {
		return err
	}

	expectedPrice := dto.Price{}
	err = json.Unmarshal([]byte(data), &expectedPrice)
	if err != nil {
		return err
	}

	responsePrice := dto.Price{}
	err = d.apiTest.UnmarshalResponseBodyPath("data", &responsePrice)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal price response")
		d.Instance.Logger.Error(context.Background(),
			"unable to unmarshal test price response", zap.Error(er))
		return err
	}

	return utils.StructEqual(responsePrice, expectedPrice, []string{
		"Name",
		"RecurringCycle",
		"Amount",
		"Frequency",
		"FrequencyInterval",
		"ImmediateCancelRequire",
	})
}

func (d *updatePriceConfig) theRequestShouldBeFailed() error {
	return d.apiTest.AssertStatusCode(http.StatusBadRequest)
}
func (d *updatePriceConfig) theSystemShouldDisplayError(errMsg string) error {
	return d.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errMsg)
}

func (d *updatePriceConfig) whenTheUserSendsUpdatePriceConfigRequest(_ string) error {
	tenant := d.merchant.Data.(test.PgxSeederTable).Data.(dto.Merchant).ID.String()

	d.apiTest.URL = "/v2/merchants/" + tenant + "/prices/" + uuid.NewString()
	d.apiTest.Method = http.MethodPatch
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SetHeader("Authorization", "Bearer "+d.acc)
	d.apiTest.SendRequest()
	return nil
}

func (d *updatePriceConfig) InitializeScenario(ctx *godog.ScenarioContext) {

	ctx.Step(`^A merchant is registered in the system$`, d.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^A registered permission$`, d.aRegisteredPermission)
	ctx.Step(`^A role with the above permission$`, d.aRoleWithTheAbovePermission)
	ctx.Step(`^I am logged in as a merchant user$`, d.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, d.iHaveThePermission)
	ctx.Step(`^There is registered price configuration:$`,
		d.thereIsRegisteredPriceConfiguration)
	ctx.Step(`^I want to update price configuration with:$`, d.iWantToUpdatePriceConfigurationWith)
	ctx.Step(`^I want to update price configuration with wrong input:$`, d.iWantToUpdatePriceConfigurationWithWrongInput)
	ctx.Step(`^the user send update price config request$`, d.whenTheUserSendUpdatePriceConfigRequest)
	ctx.Step(`^the user sends update price config request "([^"]*)"$`, d.whenTheUserSendsUpdatePriceConfigRequest)
	ctx.Step(`^price config should be updated$`, d.PriceConfigShouldBeUpdated)
	ctx.Step(`^the response should be:$`, d.theResponseShouldBe)
	ctx.Step(`^the request should be failed$`, d.theRequestShouldBeFailed)
	ctx.Step(`^the request should be failed with status code$`, d.theRequestShouldBeFailedWithStatusCode)
	ctx.Step(`^the system should display error "([^"]*)"$`, d.theSystemShouldDisplayError)

	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := d.Instance.PersistDB.TruncateTable(context.Background(), d.Instance.Logger,
			[]string{"prices", "currencies", "products", "branches", "merchant_keys", "merchants", "users"})
		if err != nil {
			d.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
