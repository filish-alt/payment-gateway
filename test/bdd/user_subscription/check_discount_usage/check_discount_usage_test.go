package checkdiscountusage

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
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
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type checkDiscountUsage struct {
	test.Instance
	apiTest                  src.ApiTest
	pgxSeeder                seed.DB
	merchant                 dto.Merchant
	product                  dto.Product
	customers                []dto.Customer
	price                    []dto.Price
	currency                 dto.Currency
	paymentMethod            dto.PaymentMethod
	userSubscription         []dto.UserSubscription
	discountCreated          []db.CreateMerchantDiscountnewRow
	automaticDiscountCreated []db.CreateMerchantAutomaticDiscountRow
	Discount                 []dto.CreateDiscountParams
	planName                 string
	customerID               uuid.UUID
	discountID               uuid.UUID
	result                   bool
}

func TestCheckDiscountUsage(t *testing.T) {
	p := &checkDiscountUsage{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("check-discount-usage-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "check Discount usage test",
		&src.TestOptions{
			Paths: []string{
				"feature/check_discount_usage.feature",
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

func (c *checkDiscountUsage) theMerchantHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
	body, err := c.apiTest.ReadRows(plans, []src.Type{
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
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           c.merchant,
	})
	if err != nil {
		return err
	}
	//seed test product data
	c.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multimedia",
		Description: "Sewasew music stream",
		MerchantID:  c.merchant.ID,
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          c.product.ID,
			"name":        c.product.Name,
			"merchant_id": c.product.MerchantID,
			"description": "Sewasew music stream",
		},
	})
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
		return err
	}

	//add test prices
	for i := 0; i < len(c.price); i++ {
		c.price[i].CurrencyID = c.currency.ID
		c.price[i].ProductID = c.product.ID
		c.price[i].ID = uuid.New()
		c.price[i].GracePeriod = "1 day 2 hour"
		c.price[i].ImmediateCancelRequire = constant.StatusBoolNO

		err = c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                       c.price[i].ID,
				"name":                     c.price[i].Name,
				"product_id":               c.price[i].ProductID,
				"currency_id":              c.price[i].CurrencyID,
				"description":              c.price[i].Description,
				"amount":                   c.price[i].Amount,
				"expiration":               c.price[i].Expiration,
				"frequency":                c.price[i].Frequency,
				"recurring_cycle":          c.price[i].RecurringCycle,
				"frequency_interval":       1,
				"grace_period":             c.price[i].GracePeriod,
				"immediate_cancel_require": c.price[i].ImmediateCancelRequire,
			},
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (c *checkDiscountUsage) theMerchantHasDiscountsWithTheFollowingDetails(discount *godog.Table) error {
	body, err := c.apiTest.ReadRows(discount, []src.Type{
		{
			Column: "max_redemption",
			Kind:   src.Number,
		},
		{
			Column: "max_redemption_per_user",
			Kind:   src.Number,
		},
		{
			Column: "discount_code",
			Kind:   src.String,
		},
		{
			Column: "is_automatic",
			Kind:   src.Bool,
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

	for i, d := range c.Discount {
		d.CurrencyID = c.currency.ID
		c.Discount[i].PriceAmount = []dto.PriceAmount{
			{
				PriceID: c.price[0].ID,
				Amount:  decimal.NewFromFloat(5),
			},
			{
				PriceID: c.price[1].ID,
				Amount:  decimal.NewFromFloat(10),
			},
			{
				PriceID: c.price[2].ID,
				Amount:  decimal.NewFromFloat(15),
			},
			{
				PriceID: c.price[3].ID,
				Amount:  decimal.NewFromFloat(20),
			},
		}

		if d.IsAutomatic {
			if err := c.createAutomaticDiscount(d, i); err != nil {
				return err
			}
		} else {
			if err := c.createManualDiscount(d, i); err != nil {
				return err
			}
		}
	}

	//test payment method data
	c.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "telebirrWallet",
		Name:                     constant.Telebirr,
		Logo:                     "tele",
		RequirePaymentInitiation: constant.StatusBoolNO,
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
		return err
	}

	return nil
}

func (c *checkDiscountUsage) thereAreAListOfRegisteredCustomers(customers *godog.Table) error {
	body, err := c.apiTest.ReadRows(customers, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &c.customers)
	if err != nil {
		return err
	}

	//seed test customers
	for i, v := range c.customers {
		c.customers[i].MerchantID = c.merchant.ID
		c.customers[i].ID = uuid.New()
		v.MerchantID = c.customers[i].MerchantID
		v.ID = c.customers[i].ID

		err = c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "customers",
			PrimaryKeyName: "id",
			Data:           v,
		})
		if err != nil {
			c.Logger.Error(context.Background(),
				"error unable to seed test customers", zap.Error(err))

			return err
		}
	}

	return nil
}

func (c *checkDiscountUsage) theCustomerSubscribesToUsingDiscountCode(customer, plan, code string) error {
	var customerID, priceID, discountID uuid.UUID

	for i, v := range c.customers {
		if v.FullName == customer {
			customerID = c.customers[i].ID
		}
	}

	for i, v := range c.price {
		if v.Name == plan {
			priceID = c.price[i].ID
		}
	}

	for i, v := range c.discountCreated {
		if v.MerchantDiscountCode.String == code {
			discountID = c.discountCreated[i].ID
		}
	}

	_, err := c.PersistDB.UpdateDiscount(context.Background(), db.UpdateDiscountParams{
		ID: discountID,
		Status: db.NullStatus{
			Status: db.StatusACTIVE,
			Valid:  true,
		},
	})
	if err != nil {
		return err
	}

	exist, err := c.Persistence.UserSubscription.CheckDiscountUsage(context.Background(), dto.CheckDiscountUsageParams{
		DiscountID: discountID,
		CustomerID: customerID,
		PriceID:    priceID,
	})
	if err != nil {
		return err
	}

	c.result = exist

	return nil
}

func (c *checkDiscountUsage) theDiscountShouldBeSuccessfullyAppliedToTheSubscription() error {
	return c.apiTest.AssertEqual(c.result, true)
}

func (c *checkDiscountUsage) theCustomerSubscribesToUsingAutomaticDiscount(customer, plan string) error {
	var customerID, priceID, discountID uuid.UUID

	discountID = c.automaticDiscountCreated[0].ID

	for i, v := range c.customers {
		if v.FullName == customer {
			customerID = c.customers[i].ID
		}
	}

	for i, v := range c.price {
		if v.Name == plan {
			priceID = c.price[i].ID
		}
	}

	_, err := c.PersistDB.UpdateDiscount(context.Background(), db.UpdateDiscountParams{
		ID: discountID,
		Status: db.NullStatus{
			Status: db.StatusACTIVE,
			Valid:  true,
		},
	})
	if err != nil {
		return err
	}

	exist, err := c.Persistence.UserSubscription.CheckDiscountUsage(context.Background(), dto.CheckDiscountUsageParams{
		DiscountID: discountID,
		CustomerID: customerID,
		PriceID:    priceID,
	})
	if err != nil {
		return err
	}

	c.result = exist

	return nil
}

func (c *checkDiscountUsage) theCustomerHasAlreadyUsedDiscountCodeFor(customer, code, plan string) error {
	for i, v := range c.discountCreated {
		if v.MerchantDiscountCode.String == code {
			c.discountID = c.discountCreated[i].ID
		}
	}

	_, err := c.PersistDB.UpdateDiscount(context.Background(), db.UpdateDiscountParams{
		ID: c.discountID,
		Status: db.NullStatus{
			Status: db.StatusACTIVE,
			Valid:  true,
		},
	})
	if err != nil {
		return err
	}

	userSubscription := dto.UserSubscription{
		ID:           uuid.New(),
		ThirdPartyID: uuid.NewString(),
		Status:       constant.StatusActive,
		DiscountID:   c.discountID,
	}

	for i, v := range c.customers {
		if v.FullName == customer {
			c.customerID = c.customers[i].ID
			userSubscription.Customer = dto.Customer{ID: c.customers[i].ID}
		}
	}

	for i, v := range c.price {
		if v.Name == plan {
			userSubscription.Price.ID = c.price[i].ID
		}
	}

	c.userSubscription = append(c.userSubscription, userSubscription)

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":             userSubscription.ID,
			"customer_id":    userSubscription.Customer.ID,
			"price_id":       userSubscription.Price.ID,
			"status":         userSubscription.Status,
			"third_party_id": userSubscription.ThirdPartyID,
			"call_back_url":  c.merchant.CallbackURL,
			"return_url":     c.merchant.ReturnURL,
			"discount_id":    userSubscription.DiscountID,
		},
	})
	if err != nil {
		return err
	}

	return nil
}

func (c *checkDiscountUsage) theCustomerAttemptsToSubscribeToUsingTheSameDiscountCode(plan string) error {
	var priceID uuid.UUID

	for i, v := range c.price {
		if v.Name == plan {
			priceID = c.price[i].ID
		}
	}

	exist, err := c.Persistence.UserSubscription.CheckDiscountUsage(context.Background(), dto.CheckDiscountUsageParams{
		DiscountID: c.discountID,
		CustomerID: c.customerID,
		PriceID:    priceID,
	})
	if err != nil {
		return err
	}

	c.result = exist

	return nil
}

func (c *checkDiscountUsage) theDiscountCanNotApplyOnTheSubscription() error {
	return c.apiTest.AssertEqual(c.result, false)
}

func (c *checkDiscountUsage) subscribersSubscribeFromTheAboveGivenPlansWithDiscountCode(arg1 int, code string) error {
	for i, v := range c.discountCreated {
		if v.MerchantDiscountCode.String == code {
			c.discountID = c.discountCreated[i].ID
		}
	}

	_, err := c.PersistDB.UpdateDiscount(context.Background(), db.UpdateDiscountParams{
		ID: c.discountID,
		Status: db.NullStatus{
			Status: db.StatusACTIVE,
			Valid:  true,
		},
	})
	if err != nil {
		return err
	}

	for i := 0; i < arg1; i++ {
		c.userSubscription = append(c.userSubscription, dto.UserSubscription{
			ID:           uuid.New(),
			Price:        dto.Price{ID: c.price[i].ID},
			Customer:     dto.Customer{ID: c.customers[i].ID},
			Status:       constant.StatusActive,
			ThirdPartyID: uuid.NewString(),
			DiscountID:   c.discountID,
		})

		err := c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_subscriptions",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":             c.userSubscription[i].ID,
				"customer_id":    c.userSubscription[i].Customer.ID,
				"price_id":       c.userSubscription[i].Price.ID,
				"status":         c.userSubscription[i].Status,
				"third_party_id": c.userSubscription[i].ThirdPartyID,
				"call_back_url":  c.merchant.CallbackURL,
				"return_url":     c.merchant.ReturnURL,
				"discount_id":    c.userSubscription[i].DiscountID,
			},
		})
		if err != nil {
			er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
			c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"unable to create user subscription", zap.Error(er))

			return err
		}
	}

	return nil
}

func (c *checkDiscountUsage) subscribersSubscribeFromTheAboveGivenPlansWithAutomaticDiscount(arg1 int) error {
	c.discountID = c.automaticDiscountCreated[0].ID

	_, err := c.PersistDB.UpdateDiscount(context.Background(), db.UpdateDiscountParams{
		ID: c.discountID,
		Status: db.NullStatus{
			Status: db.StatusACTIVE,
			Valid:  true,
		},
	})
	if err != nil {
		return err
	}

	for i := 0; i < arg1; i++ {
		c.userSubscription = append(c.userSubscription, dto.UserSubscription{
			ID:           uuid.New(),
			Price:        dto.Price{ID: c.price[i].ID},
			Customer:     dto.Customer{ID: c.customers[i].ID},
			Status:       constant.StatusActive,
			ThirdPartyID: uuid.NewString(),
			DiscountID:   c.discountID,
		})

		err := c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_subscriptions",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":             c.userSubscription[i].ID,
				"customer_id":    c.userSubscription[i].Customer.ID,
				"price_id":       c.userSubscription[i].Price.ID,
				"status":         c.userSubscription[i].Status,
				"third_party_id": c.userSubscription[i].ThirdPartyID,
				"call_back_url":  c.merchant.CallbackURL,
				"return_url":     c.merchant.ReturnURL,
				"discount_id":    c.userSubscription[i].DiscountID,
			},
		})
		if err != nil {
			er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
			c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"unable to create user subscription", zap.Error(er))

			return err
		}
	}

	return nil
}

func (c *checkDiscountUsage) theCustomerTriesToSubscribeToUsingTheSameDiscountCode(customer, plan string) error {
	var priceID, customerID uuid.UUID

	for i, v := range c.price {
		if v.Name == plan {
			priceID = c.price[i].ID
		}
	}

	for i, v := range c.customers {
		if v.FullName == customer {
			customerID = c.customers[i].ID
		}
	}

	exist, err := c.Persistence.UserSubscription.CheckDiscountUsage(context.Background(), dto.CheckDiscountUsageParams{
		DiscountID: c.discountID,
		CustomerID: customerID,
		PriceID:    priceID,
	})
	if err != nil {
		return err
	}

	c.result = exist

	return nil
}

func (c *checkDiscountUsage) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^the merchant has the following subscription plans:$`,
		c.theMerchantHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the merchant has discounts with the following details:$`,
		c.theMerchantHasDiscountsWithTheFollowingDetails)
	ctx.Step(`^there are a list of registered customers:$`,
		c.thereAreAListOfRegisteredCustomers)
	ctx.Step(`^the customer "([^"]*)" subscribes to "([^"]*)" using discount code "([^"]*)"$`,
		c.theCustomerSubscribesToUsingDiscountCode)
	ctx.Step(`^the discount should be successfully applied to the subscription$`,
		c.theDiscountShouldBeSuccessfullyAppliedToTheSubscription)
	ctx.Step(`^the customer "([^"]*)" subscribes to "([^"]*)" using automatic discount$`,
		c.theCustomerSubscribesToUsingAutomaticDiscount)
	ctx.Step(`^the customer "([^"]*)" has already used discount code "([^"]*)" for "([^"]*)"$`,
		c.theCustomerHasAlreadyUsedDiscountCodeFor)
	ctx.Step(`^the customer attempts to subscribe to "([^"]*)" using the same discount code$`,
		c.theCustomerAttemptsToSubscribeToUsingTheSameDiscountCode)
	ctx.Step(`^the discount cannot apply on the subscription$`,
		c.theDiscountCanNotApplyOnTheSubscription)
	ctx.Step(`^(\d+) subscribers subscribe from the above given plans with discount code "([^"]*)"$`,
		c.subscribersSubscribeFromTheAboveGivenPlansWithDiscountCode)
	ctx.Step(`^(\d+) subscribers subscribe from the above given plans with automatic discount$`,
		c.subscribersSubscribeFromTheAboveGivenPlansWithAutomaticDiscount)
	ctx.Step(`^the customer "([^"]*)" tries to subscribe to "([^"]*)" using the same discount code$`,
		c.theCustomerTriesToSubscribeToUsingTheSameDiscountCode)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := c.PersistDB.TruncateTable(context.Background(), c.Logger,
			[]string{"discounts", "discount_codes", "user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			c.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		c.userSubscription = nil
		c.discountCreated = nil
		c.Discount = nil
		c.price = nil
		c.planName = ""
		c.customerID = uuid.Nil
		c.discountID = uuid.Nil
		c.automaticDiscountCreated = nil
		c.result = false

		return ctx, nil
	})
}

func (c *checkDiscountUsage) createAutomaticDiscount(discount dto.CreateDiscountParams, i int) error {
	autodiscountCreated, err := c.PersistDB.CreateMerchantAutomaticDiscount(context.Background(),
		db.CreateMerchantAutomaticDiscountParams{
			MerchantID:           c.merchant.ID,
			PaymentMethodIds:     nil,
			MaxBudget:            sql.Int64OrNull(discount.MaxBudget),
			MaxRedemption:        sql.Int64OrNull(discount.MaxRedemption),
			MaxRedemptionPerUser: discount.MaxRedemptionPerUser,
			EffectiveTo:          time.Now().Add(48 * time.Hour),
			EffectiveFrom:        time.Now().Add(-2 * time.Hour),
			Duration:             db.DurationEnum(discount.Duration),
			NumberOfCycles:       sql.Int64OrNull(discount.NumberOfCycles),
			DiscountType:         db.AmountType(discount.DiscountType),
			Amount:               c.Discount[0].PriceAmount[0].Amount,
			CurrencyID:           discount.CurrencyID,
			PaymentType:          string(discount.PaymentType),
		})
	if err != nil {
		return err
	}

	if err := c.Persistence.Discount.CreatePriceDiscountAmounts(context.Background(),
		dto.CreatePlanDiscount{
			DiscountID: autodiscountCreated.ID,
			PlanAmount: c.Discount[i].PriceAmount,
		}); err != nil {
		return err
	}

	c.automaticDiscountCreated = append(c.automaticDiscountCreated, autodiscountCreated)

	return nil
}

func (c *checkDiscountUsage) createManualDiscount(discount dto.CreateDiscountParams, i int) error {
	discountCreated, err := c.PersistDB.CreateMerchantDiscountnew(context.Background(),
		db.CreateMerchantDiscountnewParams{
			Code:                 sql.StringOrNull(discount.DiscountCode),
			MerchantID:           c.merchant.ID,
			PaymentMethodIds:     nil,
			MaxBudget:            sql.Int64OrNull(discount.MaxBudget),
			MaxRedemption:        sql.Int64OrNull(discount.MaxRedemption),
			MaxRedemptionPerUser: discount.MaxRedemptionPerUser,
			EffectiveTo:          time.Now().Add(48 * time.Hour),
			EffectiveFrom:        time.Now().Add(-2 * time.Hour),
			Duration:             db.DurationEnum(discount.Duration),
			NumberOfCycles:       sql.Int64OrNull(discount.NumberOfCycles),
			DiscountType:         db.AmountType(discount.DiscountType),
			Amount:               c.Discount[0].PriceAmount[0].Amount,
			CurrencyID:           discount.CurrencyID,
			PaymentType:          string(discount.PaymentType),
		})
	if err != nil {
		return err
	}

	if err := c.Persistence.Discount.CreatePriceDiscountAmounts(context.Background(),
		dto.CreatePlanDiscount{
			DiscountID: discountCreated.ID,
			PlanAmount: c.Discount[i].PriceAmount,
		}); err != nil {
		return err
	}

	c.discountCreated = append(c.discountCreated, discountCreated)

	return nil
}
