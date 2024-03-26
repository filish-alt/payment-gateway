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
	d := &deletePriceConfig{}
	instance, cleanDB := test.Initiate("../../../../")
	d.Instance = instance
	d.Instance.Logger.Named("delete-price-config-test")
	d.pgxSeeder = &test.PgxSeeder{
		DB: d.Instance.Conn,
	}
	d.apiTest.InitializeServer(d.Instance.Server)
	d.apiTest.RunTest(t, "delete price config test",
		&src.TestOptions{
			Paths: []string{
				"feature/delete.feature",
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
func (d *deletePriceConfig) thereIsRegisteredPriceConfiguration(plan *godog.Table) error {
	var err error
	// seed test merchant data
	d.merchant = dto.Merchant{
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
	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           d.merchant,
	})
	if err != nil {
		d.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	//seed test branch data
	d.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         d.merchant.ID,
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
		MerchantID:  d.merchant.ID,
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
			"amount":             d.price.Amount,
			"recurring_cycle":    d.price.RecurringCycle,
			"frequency_interval": d.price.FrequencyInterval,
		},
	})
}
func (d *deletePriceConfig) whenTheUserSendsDeletePriceConfigRequest() error {
	d.apiTest.URL = "/v2/merchants/" + d.merchant.ID.String() + "/prices/" + d.price.ID.String()
	d.apiTest.Method = http.MethodDelete
	d.apiTest.SendRequest()
	return nil
}
func (d *deletePriceConfig) PriceConfigShouldBeDeleted() error {
	var err error
	if err = d.apiTest.AssertStatusCode(http.StatusNoContent); err != nil {
		return err
	}

	//check if the price is deleted successful

	row := d.Conn.QueryRow(context.Background(), "SELECT * FROM prices where id = $1", d.price.ID.String())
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
		&i.ImmediateCancelRequire,
		&GracePeriod,
		&i.SurchargeMerchant,
		&i.Extra,
		&i.ServiceID,
	)
	if err != nil {
		d.Instance.Logger.Error(context.Background(),
			"error unable to get deleted price", zap.Error(err), zap.Any("PriceID", d.price.ID))
		return err
	}

	return d.apiTest.AssertEqual(i.DeletedAt.Valid, true)
}

func (d *deletePriceConfig) theRequestForDeletePriceConfigShouldBeFailed() error {
	return d.apiTest.AssertStatusCode(http.StatusNotFound)
}

func (d *deletePriceConfig) thePriceIsNotRegisteredInTheSystem() error {
	d.price.ID = uuid.New()
	return nil
}

func (d *deletePriceConfig) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^There is registered price configuration:$`,
		d.thereIsRegisteredPriceConfiguration)
	ctx.Step(`^when the user send delete price config request$`, d.whenTheUserSendsDeletePriceConfigRequest)
	ctx.Step(`^price config should be deleted$`, d.PriceConfigShouldBeDeleted)
	ctx.Step(`^the request for delete price config should be failed$`, d.theRequestForDeletePriceConfigShouldBeFailed)
	ctx.Step(`^The price is not registered in the system$`, d.thePriceIsNotRegisteredInTheSystem)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := d.Instance.PersistDB.TruncateTable(context.Background(), d.Instance.Logger,
			[]string{"prices", "currencies", "products", "branches", "merchants"})
		if err != nil {
			d.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
