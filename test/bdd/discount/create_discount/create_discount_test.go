package creatediscount_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type CreateDiscount struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	merchant      []dto.Merchant
	product       []dto.Product
	price         []dto.Price
	currency      dto.Currency
	paymentMethod dto.PaymentMethod
	Discount      dto.CreateDiscountParams
}

func TestCreateSubscriptionPriceConfig(t *testing.T) {
	p := &CreateDiscount{}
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
				"feature/create_discount.feature",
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

func (c *CreateDiscount) merchantSendCreateDiscountRequest() error {
	c.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/discount", c.merchant[0].ID)
	c.apiTest.Method = http.MethodPost
	c.apiTest.SetHeader("Content-Type", "application/json")
	// send the request
	c.apiTest.SendRequest()
	return nil
}
func (c *CreateDiscount) theDiscountMustBeCreatedSuccessfully() error {
	err := c.apiTest.AssertStatusCode(http.StatusCreated)
	if err != nil {
		return err
	}
	return nil
}

func (c *CreateDiscount) theMerchantHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
	body, err := c.apiTest.ReadRows(plans, []src.Type{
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

	err = json.Unmarshal([]byte(body), &c.price)
	if err != nil {
		return err
	}
	merchant2 := dto.Merchant{
		ID:              uuid.New(),
		Name:            "1Twof Capital",
		Email:           "1test@twofcapital.com",
		PhoneNumber:     "251983888888",
		Address:         "1Bole, Addis Ababa, Ethiopia",
		MerchantName:    "1test one merchant",
		LicenseDocument: "1testmerchant.jpg",
		LicenseNumber:   "1123456789",
		TINNumber:       "123456789",
		Secret:          "1test12",
		Logo:            "1test.merchant.jpg",
		Recurring:       "1twofcapital.com",
		Detail:          "1this is test merchant info",
		ReturnURL:       "https://google.com",
		CallbackURL:     "https://google.com",
		Status:          constant.StatusActive,
		WalletID:        "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
	}
	c.merchant = append(c.merchant, dto.Merchant{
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
		WalletID:        "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
	}, merchant2)
	//seed test merchant data
	for _, m := range c.merchant {
		err = c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		})
		if err != nil {
			c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test merchant", zap.Error(err))
			return err
		}
		if err != nil {
			c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test branch", zap.Error(err))
			return err
		}
	}

	product2 := dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		Description: "Sewasew music stream",
		MerchantID:  c.merchant[1].ID,
	}
	//seed test product data
	c.product = append(c.product, dto.Product{
		ID:          uuid.New(),
		Name:        "1sewasew multi midea",
		Description: "1Sewasew music stream",
		MerchantID:  c.merchant[0].ID,
	}, product2)
	for _, v := range c.product {
		err = c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "products",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":          v.ID,
				"name":        v.Name,
				"description": "Sewasew music stream" + v.Name,
				"merchant_id": v.MerchantID,
			},
		})
	}
	if err != nil {
		c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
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
		c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	//add test  prices
	for i := range c.price {
		n := i
		if i >= 2 {
			n = 0
		}
		c.price[i].CurrencyID = c.currency.ID
		c.price[i].ProductID = c.product[n].ID
		c.price[i].ID = uuid.New()
		c.price[i].ImmediateCancelRequire = constant.StatusBoolNO

		err = c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                        c.price[i].ID,
				"name":                      c.price[i].Name,
				"product_id":                c.price[i].ProductID,
				"currency_id":               c.price[i].CurrencyID,
				"description":               c.price[i].Description,
				"amount":                    c.price[i].Amount,
				"expiration":                c.price[i].Expiration,
				"frequency":                 c.price[i].Frequency,
				"recurring_cycle":           c.price[i].RecurringCycle,
				"immediate_cancell_require": c.price[i].ImmediateCancelRequire,
			},
		})
		if err != nil {
			c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test prices", zap.Error(err))
			return err
		}
	}
	//test currency data
	c.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "telebirrWallet",
		Name:                     constant.Telebirr,
		Logo:                     "tele",
		RequirePaymentInitiation: constant.StatusBoolNO,
		// Status: constant.StatusBoolYES,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    c.paymentMethod.ID,
			"label": c.paymentMethod.Label,
			"name":  c.paymentMethod.Name,
			"logo":  c.paymentMethod.Logo,
		},
	})
	if err != nil {
		c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	return nil
}

func (c *CreateDiscount) theMerchantNeedsToCreateDiscountWithTheFollowingDetails(discount *godog.Table) error {
	body, err := c.apiTest.ReadRow(discount, []src.Type{
		{
			Column: "max_redemption",
			Kind:   src.Number,
		},
		{
			Column: "max_redemption_per_user",
			Kind:   src.Number,
		},
		{
			Column: "number_of_cycles",
			Kind:   src.Number,
		},
		{
			Column: "amount_off",
			Kind:   src.Number,
		},
		{
			Column: "discount_code",
			Kind:   src.String,
		},
		{
			Column: "currency",
			Kind:   src.String,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &c.Discount)
	if err != nil {
		return err
	}
	c.Discount.MerchantID = c.merchant[0].ID
	c.Discount.CurrencyID = c.currency.ID
	c.Discount.EffectiveFrom = time.Now()
	c.Discount.EffectiveTo = time.Now().Add(time.Hour * 24)
	c.Discount.PercentageOff = decimal.NewFromInt(0)
	for i, v := range c.price {
		if i == 1 {
			continue
		}
		c.Discount.PriceIds = append(c.Discount.PriceIds, v.ID)
	}
	reqbody, err := json.Marshal(c.Discount)
	if err != nil {
		return err
	}
	c.apiTest.Body = string(reqbody)
	return nil
}
func (c *CreateDiscount) creatingDiscountFailsWithErrorMessage(message string) error {
	err := c.apiTest.AssertStatusCode(http.StatusBadRequest)
	if err != nil {
		return err
	}
	fmt.Println(string(c.apiTest.ResponseBody))
	err = c.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
	if err != nil {
		return err
	}
	return nil
}

func (c *CreateDiscount) theMerchantTriesToCreateDiscountWithTheFollowingDetails(discount *godog.Table) error {
	body, err := c.apiTest.ReadRow(discount, []src.Type{
		{
			Column: "max_redemption",
			Kind:   src.Number,
		},
		{
			Column: "max_budget",
			Kind:   src.Number,
		},
		{
			Column: "percentage_off",
			Kind:   src.Number,
		},

		{
			Column: "max_redemption_per_user",
			Kind:   src.Number,
		},
		{
			Column: "number_of_cycles",
			Kind:   src.Number,
		},
		{
			Column: "amount_off",
			Kind:   src.Number,
		},
		{
			Column: "discount_code",
			Kind:   src.String,
		},
		{
			Column: "currency",
			Kind:   src.String,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &c.Discount)
	if err != nil {
		return err
	}
	c.Discount.MerchantID = c.merchant[0].ID
	c.Discount.CurrencyID = c.currency.ID
	c.Discount.EffectiveFrom = time.Now()
	c.Discount.EffectiveTo = time.Now().Add(time.Hour * 24)
	for _, v := range c.price {
		c.Discount.PriceIds = append(c.Discount.PriceIds, v.ID)
	}
	reqbody, err := json.Marshal(c.Discount)
	if err != nil {
		return err
	}
	c.apiTest.Body = string(reqbody)
	return nil
}
func (c *CreateDiscount) creatingDiscountMustBeFailedWithMessage(message string) error {
	err := c.apiTest.AssertStatusCode(http.StatusBadRequest)
	if err != nil {
		return err
	}
	err = c.apiTest.AssertStringValueOnPathInResponse("error.message", message)
	if err != nil {
		return err
	}
	return nil
}

func (c *CreateDiscount,
) theMerchantNeedsToCreateDiscountWithTheFollowingDetailsAndPricesFromOtherMerchant(
	discount *godog.Table) error {
	body, err := c.apiTest.ReadRow(discount, []src.Type{
		{
			Column: "max_redemption",
			Kind:   src.Number,
		},
		{
			Column: "max_redemption_per_user",
			Kind:   src.Number,
		},
		{
			Column: "number_of_cycles",
			Kind:   src.Number,
		},
		{
			Column: "amount_off",
			Kind:   src.Number,
		},
		{
			Column: "discount_code",
			Kind:   src.String,
		},
		{
			Column: "currency",
			Kind:   src.String,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &c.Discount)
	if err != nil {
		return err
	}
	c.Discount.MerchantID = c.merchant[0].ID
	c.Discount.CurrencyID = c.currency.ID
	c.Discount.EffectiveFrom = time.Now()
	c.Discount.EffectiveTo = time.Now().Add(time.Hour * 24)
	c.Discount.PercentageOff = decimal.NewFromInt(0)
	for _, v := range c.price {
		c.Discount.PriceIds = append(c.Discount.PriceIds, v.ID)
	}
	reqbody, err := json.Marshal(c.Discount)
	if err != nil {
		return err
	}
	c.apiTest.Body = string(reqbody)
	return nil
}
func (c *CreateDiscount) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^merchant send create discount request$`, c.merchantSendCreateDiscountRequest)
	ctx.Step(`^creating discount must be failed with message "([^"]*)"$`, c.creatingDiscountMustBeFailedWithMessage)
	ctx.Step(`^the merchant needs to create discount with the following details and prices from other merchant:$`,
		c.theMerchantNeedsToCreateDiscountWithTheFollowingDetailsAndPricesFromOtherMerchant)
	ctx.Step(`^the discount must be created successfully$`, c.theDiscountMustBeCreatedSuccessfully)
	ctx.Step(`^the merchant has the following subscription plans:$`, c.theMerchantHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the merchant needs to create discount with the following details:$`,
		c.theMerchantNeedsToCreateDiscountWithTheFollowingDetails)
	ctx.Step(`^creating discount fails with error message "([^"]*)"$`, c.creatingDiscountFailsWithErrorMessage)
	ctx.Step(`^the merchant tries to create discount with the following details:$`,
		c.theMerchantTriesToCreateDiscountWithTheFollowingDetails)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := c.Instance.PersistDB.TruncateTable(context.Background(), c.Instance.Logger,
			[]string{"discount", "merchant_discount", "user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants", "merchant_discount", "discount"})
		if err != nil {
			c.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
