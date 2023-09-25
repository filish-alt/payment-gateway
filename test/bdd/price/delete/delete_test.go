package creatpriceconfig_test

import (
	"context"
	"encoding/json"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"go.uber.org/zap"
)

type deletePriceConfig struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	merchant  dto.Merchant
	branch    dto.Branch
	product   dto.Product
	price     dto.Price
	currency  dto.Currency
}

func TestDeletePriceConfig(t *testing.T) {
	p := &deletePriceConfig{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("delete-price-config-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "delete price config test",
		&src.TestOptions{
			Paths: []string{
				"feature/delete.feature",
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
func (c *deletePriceConfig) thereIsRegisteredPriceConfiguration(plan *godog.Table) error {
	var err error
	// seed test merchant data
	c.merchant = dto.Merchant{
		ID:              uuid.New(),
		Name:            "Twof Capital",
		Email:           "test@twofcapital.com",
		PhoneNumber:     "251988888888",
		Address:         "Bole, Addis Ababa, Ethiopia",
		MerchantName:    "test one merchant",
		LicenseDocument: "testmerchant.jpg",
		LicenseNumber:   "123456789",
		TINNumber:       "123456789",
		Secret:          "test12",
		Logo:            "test.merchant.jpg",
		Recurring:       "twofcapital.com",
		Detail:          "this is test merchant info",
		ReturnURL:       "https://twofcapital.com",
		CallbackURL:     "https://twofcapital.com",
		Status:          constant.StatusActive,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           c.merchant,
	})
	if err != nil {
		c.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	//seed test branch data
	c.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         c.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "251988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           c.branch,
	})
	if err != nil {
		c.Instance.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}

	//seed test product data
	c.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		BranchID:    c.branch.ID,
		Description: "Sewasew music stream",
		MerchantID:  c.merchant.ID,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          c.product.ID,
			"name":        c.product.Name,
			"branch_id":   c.branch.ID,
			"merchant_id": c.product.MerchantID,
			"description": c.product.Description,
		},
	})
	if err != nil {
		c.Instance.Logger.Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
		return err
	}
	//seed test merchant data
	priceconfg, err := c.apiTest.ReadRow(plan, []src.Type{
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
	}, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(priceconfg), &c.price)
	if err != nil {
		return err
	}
	//test currency data
	c.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           c.currency,
	})
	if err != nil {
		c.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	c.price.ID = uuid.New()
	return c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "prices",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                 c.price.ID,
			"name":               c.price.Name,
			"product_id":         c.product.ID,
			"currency_id":        c.currency.ID,
			"description":        c.price.Description,
			"expiration":         c.price.Expiration,
			"frequency":          c.price.Frequency,
			"recurring_cycle":    c.price.RecurringCycle,
			"frequency_interval": c.price.FrequencyInterval,
		},
	})
}
func (c *deletePriceConfig) whenTheUserSendsDeletePriceConfigRequest() error {
	c.apiTest.URL = "/v2/merchants/" + c.merchant.ID.String() + "/prices/" + c.price.ID.String()
	c.apiTest.Method = http.MethodDelete
	c.apiTest.SendRequest()
	return nil
}
func (c *deletePriceConfig) PriceConfigShouldBeDeleted() error {
	var err error
	if err = c.apiTest.AssertStatusCode(http.StatusNoContent); err != nil {
		return err
	}

	//check if the price is deleted successful

	row := c.Conn.QueryRow(context.Background(), "SELECT * FROM prices where id = $1", c.price.ID.String())
	var i db.Price
	GracePeriod := pgtype.Interval{}

	err = row.Scan(
		&i.ID,
		&i.Name,
		&i.ProductID,
		&i.CurrencyID,
		&i.Description,
		&i.Amount,
		&i.Expiration,
		&i.Frequency,
		&i.Status,
		&i.RecurringCycle,
		&i.FrequencyInterval,
		&i.CreatedAt,
		&i.UpdatedAt,
		&i.DeletedAt,
		&i.ImmediateCancellRequire,
		&GracePeriod,
	)
	if err != nil {
		c.Instance.Logger.Error(context.Background(),
			"error unable to get deleted price", zap.Error(err), zap.Any("PriceID", c.price.ID))
		return err
	}

	return c.apiTest.AssertEqual(i.DeletedAt.Valid, true)
}

func (c *deletePriceConfig) deletePriceConfigShouldBeFailed() error {
	var err error
	if err = c.apiTest.AssertStatusCode(http.StatusNotFound); err != nil {
		return err
	}
	return nil
}

func (c *deletePriceConfig) thePriceIsNotRegisteredInTheSystem() error {
	c.price.ID = uuid.New()
	return nil
}

func (c *deletePriceConfig) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^There is registered price configuration:$`,
		c.thereIsRegisteredPriceConfiguration)
	ctx.Step(`^when the user send delete price config request$`, c.whenTheUserSendsDeletePriceConfigRequest)
	ctx.Step(`^price config should be deleted$`, c.PriceConfigShouldBeDeleted)
	ctx.Step(`^delete price config should be failed$`, c.deletePriceConfigShouldBeFailed)
	ctx.Step(`^The price is not registered in the system$`, c.thePriceIsNotRegisteredInTheSystem)

	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := c.Instance.PersistDB.TruncateTable(context.Background(), c.Instance.Logger,
			[]string{"prices", "currencies", "products", "branches", "merchants"})
		if err != nil {
			c.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
