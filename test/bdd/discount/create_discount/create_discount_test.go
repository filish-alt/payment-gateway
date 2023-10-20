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
	merchant      dto.Merchant
	branch        dto.Branch
	product       dto.Product
	price         []dto.Price
	customer      dto.Customer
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
	c.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/discount", c.merchant.ID)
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
	//seed test merchant data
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
		WalletID:        "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           c.merchant,
	})
	if err != nil {
		c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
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
		c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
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
		Data: map[string]interface{}{
			"id":          c.product.ID,
			"name":        c.product.Name,
			"branch_id":   c.branch.ID,
			"description": "Sewasew music stream",
			"merchant_id": c.product.MerchantID,
		},
	})
	if err != nil {
		c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
		return err
	}

	//seed test currency data
	c.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  c.merchant.ID,
		FullName:    "abebe kebede",
		PhoneNumber: "251999999999",
		Email:       "abebe@gmail.com",
		Status:      constant.StatusActive,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &c.customer,
	})

	if err != nil {
		c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))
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
		c.price[i].CurrencyID = c.currency.ID
		c.price[i].ProductID = c.product.ID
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
	c.Discount.MerchantID = c.merchant.ID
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
func (c *CreateDiscount) creatingDiscountFailsWithErrorMessage(message string) error {
	err := c.apiTest.AssertStatusCode(http.StatusBadRequest)
	if err != nil {
		return err
	}
	// err = c.apiTest.AssertPathValueOfBodyInResponse("error.message", message)
	// if err != nil {
	// 	return err
	// }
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
	c.Discount.MerchantID = c.merchant.ID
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
func (c *CreateDiscount) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^merchant send create discount request$`, c.merchantSendCreateDiscountRequest)
	// ctx.Step(`^merchant sends create discount request$`, c.merchantSendCreateDiscountRequest)
	ctx.Step(`^the discount must be created successfully$`, c.theDiscountMustBeCreatedSuccessfully)
	ctx.Step(`^the merchant has the following subscription plans:$`, c.theMerchantHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the merchant needs to create discount with the following details:$`, c.theMerchantNeedsToCreateDiscountWithTheFollowingDetails)
	ctx.Step(`^creating discount fails with error message "([^"]*)"$`, c.creatingDiscountFailsWithErrorMessage)
	ctx.Step(`^the merchant tries to create discount with the following details:$`, c.theMerchantTriesToCreateDiscountWithTheFollowingDetails)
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
