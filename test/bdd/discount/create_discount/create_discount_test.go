package creatediscount_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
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
	Discount      *dto.CreateDiscountParams
	user          map[string]any
	acc           string
}

func TestCreateDiscount(t *testing.T) {
	p := &CreateDiscount{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("create-discount-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "create Discount test",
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
	c.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%v/discounts", c.merchant[0].ID)
	c.apiTest.Method = http.MethodPost
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	// send the request
	c.apiTest.SendRequest()

	return nil
}
func (c *CreateDiscount) theDiscountMustBeCreatedSuccessfully() error {
	err := c.apiTest.AssertStatusCode(http.StatusCreated)
	if err != nil {
		return err
	}

	return c.apiTest.AssertBodyColumnsMatch()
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
		TINNumber:       uuid.NewString(),
		Secret:          "1test12",
		Logo:            "1test.merchant.jpg",
		Recurring:       "1twofcapital.com",
		Detail:          "1this is test merchant info",
		ReturnURL:       "https://google.com",
		CallbackURL:     "https://google.com",
		Status:          constant.StatusActive,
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
		TINNumber:       uuid.NewString(),
		Secret:          "test12",
		Logo:            "test.merchant.jpg",
		Recurring:       "twofcapital.com",
		Detail:          "this is test merchant info",
		ReturnURL:       "https://twofcapital.com",
		CallbackURL:     "https://twofcapital.com",
		Status:          constant.StatusActive,
	}, merchant2)
	//seed test merchant data
	for _, m := range c.merchant {
		err = c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		})
		if err != nil {
			return err
		}

		if err := c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
			TenantName: m.ID.String(),
			DomainID:   c.State.AuthDomains.Merchant.ID,
		}); err != nil {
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
				"id":                       c.price[i].ID,
				"name":                     c.price[i].Name,
				"product_id":               c.price[i].ProductID,
				"currency_id":              c.price[i].CurrencyID,
				"description":              c.price[i].Description,
				"amount":                   c.price[i].Amount,
				"expiration":               c.price[i].Expiration,
				"frequency":                c.price[i].Frequency,
				"frequency_interval":       1,
				"recurring_cycle":          c.price[i].RecurringCycle,
				"immediate_cancel_require": c.price[i].ImmediateCancelRequire,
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

func (c *CreateDiscount) iAmLoggedInAsAMerchantUser() error {
	c.user = map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}

	err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           c.user,
	})
	if err != nil {
		return err
	}

	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	c.acc, err = sso.GetAccessTokenFor(user, &c.Platform.SSO)

	return err
}

func (c *CreateDiscount) iHaveThePermission(perm string) error {
	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := c.merchant[0].ID.String()

	_, err := c.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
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
			Column: "discount_code",
			Kind:   src.String,
		},
		{
			Column: "currency",
			Kind:   src.String,
		},
		{
			Column: "effective_to",
			Kind:   src.Any,
		},
		{
			Column: "effective_from",
			Kind:   src.Any,
		},
		{
			Column: "max_budget",
			Kind:   src.Number,
		},
		{
			Column: "is_automatic",
			Kind:   src.Bool,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &c.Discount)
	if err != nil {
		return err
	}

	currency, err := readCurrency(body)
	if err != nil {
		return err
	}

	if currency != "" {
		c.Discount.CurrencyID = c.currency.ID
	} else {
		c.Discount.CurrencyID = uuid.Nil
	}

	for i, v := range c.price {
		if i == 1 {
			continue
		}

		c.Discount.PriceAmount = append(c.Discount.PriceAmount, dto.PriceAmount{
			PriceID: v.ID,
			Amount:  decimal.NewFromFloat(10.00),
		})
	}

	reqbody, err := json.Marshal(c.Discount)
	if err != nil {
		return err
	}

	c.apiTest.Body = string(reqbody)

	return nil
}
func (c *CreateDiscount) theMerchantNeedsToCreateAutomaticDiscountWithTheFollowingDetails(discount *godog.Table) error {
	body, err := c.apiTest.ReadRow(discount, []src.Type{
		{
			Column: "is_automatic",
			Kind:   src.Bool,
		},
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
			Column: "currency",
			Kind:   src.String,
		},
		{
			Column: "effective_to",
			Kind:   src.Any,
		},
		{
			Column: "effective_from",
			Kind:   src.Any,
		},
		{
			Column: "max_budget",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &c.Discount)
	if err != nil {
		return err
	}

	currency, err := readCurrency(body)
	if err != nil {
		return err
	}

	if currency != "" {
		c.Discount.CurrencyID = c.currency.ID
	} else {
		c.Discount.CurrencyID = uuid.Nil
	}

	for i, v := range c.price {
		if i == 1 {
			continue
		}

		c.Discount.PriceAmount = append(c.Discount.PriceAmount, dto.PriceAmount{
			PriceID: v.ID,
			Amount:  decimal.NewFromFloat(10.00),
		})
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

	err = c.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
	if err != nil {
		return err
	}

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
func (c *CreateDiscount) theMerchantAddsSubscriptionPlansOfOtherMerchant() error {
	c.Discount.PriceAmount = append(c.Discount.PriceAmount, dto.PriceAmount{
		PriceID: c.price[1].ID,
		Amount:  decimal.NewFromFloat(10),
	})

	reqbody, err := json.Marshal(c.Discount)
	if err != nil {
		return err
	}

	c.apiTest.Body = string(reqbody)

	return nil
}
func (c *CreateDiscount) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^merchant send create discount request$`, c.merchantSendCreateDiscountRequest)
	ctx.Step(`^I am logged in as a merchant user$`,
		c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`,
		c.iHaveThePermission)
	ctx.Step(`^creating discount must be failed with message "([^"]*)"$`, c.creatingDiscountMustBeFailedWithMessage)
	ctx.Step(`^the discount must be created successfully$`, c.theDiscountMustBeCreatedSuccessfully)
	ctx.Step(`^the merchant has the following subscription plans:$`, c.theMerchantHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the merchant needs to create discount with the following details:$`,
		c.theMerchantNeedsToCreateDiscountWithTheFollowingDetails)
	ctx.Step(`^the merchant needs to create automatic discount with the following details:$`,
		c.theMerchantNeedsToCreateAutomaticDiscountWithTheFollowingDetails)
	ctx.Step(`^creating discount fails with error message "([^"]*)"$`, c.creatingDiscountFailsWithErrorMessage)
	ctx.Step(`^the merchant adds subscription plans of other merchant$`, c.theMerchantAddsSubscriptionPlansOfOtherMerchant)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := c.PersistDB.TruncateTable(context.Background(), c.Logger,
			[]string{"users", "discounts", "discount_codes", "user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			c.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		c.price = nil
		c.merchant = nil
		c.product = nil
		c.Discount.PriceAmount = nil
		c.Discount = nil
		c.user = nil

		return ctx, nil
	})
}

func readCurrency(jsonString string) (string, error) {
	var data map[string]interface{}

	err := json.Unmarshal([]byte(jsonString), &data)
	if err != nil {
		return "", err
	}

	currency, ok := data["currency"].(string)
	if !ok {
		return "", fmt.Errorf("currency not found or not a string")
	}

	return currency, nil
}
