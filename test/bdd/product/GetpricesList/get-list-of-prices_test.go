package getpricesbymerchant

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type GetPricesList struct {
	test.Instance
	apiTest     src.ApiTest
	pgxSeeder   seed.DB
	merchant    dto.Merchant
	branch      dto.Branch
	product     dto.Product
	price       []dto.Price
	currency    dto.Currency
	merchantKey map[string]any
	token       string
}

func TestGetProductPricesList(t *testing.T) {
	p := &GetPricesList{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("create-user-subscription-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "create user subscription test",
		&src.TestOptions{
			Paths: []string{
				"feature/get-list-of-prices.feature",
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

func (p *GetPricesList) aCompanyHaveTheFollowingSubscriptions(plans *godog.Table) error {
	var err error
	body, err := p.apiTest.ReadRows(plans, []src.Type{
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
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &p.price)
	if err != nil {
		return err
	}

	p.merchant = dto.Merchant{
		ID:              uuid.New(),
		Name:            "Twof Capital",
		Email:           "test@twofcapital.com",
		PhoneNumber:     "0988888888",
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

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           p.merchant,
	})
	if err != nil {
		p.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	token, tokenID, err := p.Platform.Token.CreatePasetoToken(p.merchant.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}
	webHookSecret := p.Platform.Token.GenerateRandomKey()

	p.merchantKey = map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webHookSecret,
		"merchant_id":    p.merchant.ID,
		"status":         constant.StatusActive,
	}
	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           p.merchantKey,
	})
	if err != nil {
		p.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	p.token = token

	//seed test branch data
	p.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         p.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           p.branch,
	})
	if err != nil {
		p.Instance.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}
	//seed test product data
	p.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		BranchID:    p.branch.ID,
		Description: "Sewasew music stream",
		MerchantID:  p.merchant.ID,
	}
	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          p.product.ID,
			"name":        p.product.Name,
			"branch_id":   p.branch.ID,
			"merchant_id": p.product.MerchantID,
			"description": "Sewasew music stream",
		},
	})
	if err != nil {
		p.Instance.Logger.Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
		return err
	}
	//test currency data
	p.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           p.currency,
	})
	if err != nil {
		p.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	for i := range p.price {
		p.price[i].CurrencyID = p.currency.ID
		p.price[i].ProductID = p.product.ID
		p.price[i].ID = uuid.New()
		p.price[i].GracePeriod = "1 day 2 hour"
		p.price[i].Extra = map[string]interface{}{
			"extra": "extra info",
		}
		ext, err := json.Marshal(p.price[i].Extra)
		if err != nil {
			return err
		}
		err = p.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                       p.price[i].ID,
				"name":                     p.price[i].Name,
				"product_id":               p.price[i].ProductID,
				"currency_id":              p.price[i].CurrencyID,
				"description":              p.price[i].Description,
				"amount":                   p.price[i].Amount,
				"expiration":               p.price[i].Expiration,
				"frequency":                p.price[i].Frequency,
				"frequency_interval":       1,
				"recurring_cycle":          p.price[i].RecurringCycle,
				"grace_period":             p.price[i].GracePeriod,
				"immediate_cancel_require": p.price[i].ImmediateCancelRequire,
			},
		})
		if err != nil {
			p.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test prices", zap.Error(err))
			return err
		}
		if _, err = p.PersistDB.Queries.UpdatePriceConfig(context.Background(), db.UpdatePriceConfigParams{
			ID:    p.price[i].ID,
			Extra: sql.MapJSONOrNull(ext),
		}); err != nil {
			return err
		}
	}
	return nil
}

func (p *GetPricesList) merchantNeedsToGetThePriceList() error {
	p.apiTest.URL = "/v2/products/" + p.product.ID.String() + "/prices"
	p.apiTest.Method = http.MethodGet
	p.apiTest.SetHeader("Content-Type", "application/json")
	p.apiTest.SetHeader("Authorization", "Bearer "+p.token)
	p.apiTest.SendRequest()
	return nil
}

func (p *GetPricesList) theSystemShouldRespondAllPriceLists() error {
	var err error
	if err = p.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	pricesList := &[]dto.Price{}
	if err := p.apiTest.UnmarshalJSONAt(p.apiTest.ResponseBody, "data", pricesList); err != nil {
		return err
	}
	if len(p.price) != len(*pricesList) {
		return fmt.Errorf("some price data is missing")
	}
	return nil
}

func (p *GetPricesList) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a company have the following subscriptions:$`, p.aCompanyHaveTheFollowingSubscriptions)
	ctx.Step(`^merchant needs to get the price list$`, p.merchantNeedsToGetThePriceList)
	ctx.Step(`^the system should respond all price lists$`, p.theSystemShouldRespondAllPriceLists)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := p.Instance.PersistDB.TruncateTable(context.Background(), p.Instance.Logger,
			[]string{"prices", "products", "user_subscriptions"})
		if err != nil {
			p.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
