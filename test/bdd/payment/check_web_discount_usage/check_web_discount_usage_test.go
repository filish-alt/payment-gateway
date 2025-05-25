package checkwebdiscountusage

import (
	"context"
	"encoding/json"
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
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type checkWebDiscountUsage struct {
	test.Instance
	apiTest                  src.ApiTest
	pgxSeeder                seed.DB
	merchant                 dto.Merchant
	customers                []dto.Customer
	currency                 dto.Currency
	paymentIntent            []dto.PaymentIntent
	paymentMethod            dto.PaymentMethod
	discountCreated          []db.CreateMerchantDiscountnewRow
	automaticDiscountCreated []db.CreateMerchantAutomaticDiscountRow
	Discount                 []dto.CreateDiscountParams
	customerID               uuid.UUID
	discountID               uuid.UUID
	result                   bool
}

func TestCheckWebDiscountUsage(t *testing.T) {
	p := &checkWebDiscountUsage{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("check-web-discount-usage-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "check Web Discount usage test",
		&src.TestOptions{
			Paths: []string{
				"feature/check_web_discount_usage.feature",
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

func (c *checkWebDiscountUsage) aMerchantIsRegisteredInTheSystemWithTheFollowingDetails(merchant *godog.Table) error {
	body, err := c.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}
	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}
	m.ID = uuid.New()

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           m,
	})

	if err != nil {
		c.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	c.merchant = m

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

	return nil
}

func (c *checkWebDiscountUsage) theMerchantHasDiscountsWithTheFollowingDetails(discount *godog.Table) error {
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
			Column: "amount",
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
		if d.IsAutomatic {
			autodiscountCreated, err := c.PersistDB.CreateMerchantAutomaticDiscount(context.Background(),
				db.CreateMerchantAutomaticDiscountParams{
					MerchantID:           c.merchant.ID,
					PaymentMethodIds:     nil,
					MaxBudget:            sql.Int64OrNull(d.MaxBudget),
					MaxRedemption:        sql.Int64OrNull(d.MaxRedemption),
					MaxRedemptionPerUser: d.MaxRedemptionPerUser,
					EffectiveTo:          time.Now().Add(48 * time.Hour),
					EffectiveFrom:        time.Now().Add(-2 * time.Hour),
					Duration:             db.DurationEnum(d.Duration),
					NumberOfCycles:       sql.Int64OrNull(d.NumberOfCycles),
					DiscountType:         db.AmountType(d.DiscountType),
					Amount:               d.Amount,
					CurrencyID:           d.CurrencyID,
					PaymentType:          string(d.PaymentType),
				})
			if err != nil {
				return err
			}
			c.automaticDiscountCreated = append(c.automaticDiscountCreated, autodiscountCreated)
		} else {
			discountCreated, err := c.PersistDB.CreateMerchantDiscountnew(context.Background(),
				db.CreateMerchantDiscountnewParams{
					Code:                 sql.StringOrNull(d.DiscountCode),
					MerchantID:           c.merchant.ID,
					PaymentMethodIds:     nil,
					MaxBudget:            sql.Int64OrNull(d.MaxBudget),
					MaxRedemption:        sql.Int64OrNull(d.MaxRedemption),
					MaxRedemptionPerUser: d.MaxRedemptionPerUser,
					EffectiveTo:          time.Now().Add(48 * time.Hour),
					EffectiveFrom:        time.Now().Add(-2 * time.Hour),
					Duration:             db.DurationEnum(d.Duration),
					NumberOfCycles:       sql.Int64OrNull(d.NumberOfCycles),
					DiscountType:         db.AmountType(d.DiscountType),
					Amount:               d.Amount,
					CurrencyID:           d.CurrencyID,
					PaymentType:          string(d.PaymentType),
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

func (c *checkWebDiscountUsage) thereAreTheFollowingRegisteredCustomers(customers *godog.Table) error {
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

func (c *checkWebDiscountUsage) theCustomerCreatesAPaymentIntentUsingTheDiscountCode(customer, code string) error {
	var customerID, discountID uuid.UUID
	for i, v := range c.customers {
		if v.FullName == customer {
			customerID = c.customers[i].ID
		}
	}
	for i, v := range c.discountCreated {
		if v.MerchantDiscountCode.String == code {
			discountID = c.discountCreated[i].ID
		}
	}

	paymentIntent := dto.PaymentIntent{
		ID:                  uuid.New(),
		Amount:              decimal.NewFromInt(100),
		MerchantID:          c.merchant.ID,
		CurrencyID:          c.currency.ID,
		Description:         "test payment intent",
		Customer:            &dto.Customer{ID: customerID},
		BillRefNO:           "1234567",
		Status:              constant.StatusProcessing,
		PaymentType:         constant.PaymentTypeOneTime,
		ThirdPartyPaymentID: uuid.NewString(),
	}
	c.paymentIntent = append(c.paymentIntent, paymentIntent)
	err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     paymentIntent.ID,
			"amount":                 paymentIntent.Amount,
			"currency_id":            paymentIntent.CurrencyID,
			"customer_id":            paymentIntent.Customer.ID,
			"merchant_id":            paymentIntent.MerchantID,
			"status":                 paymentIntent.Status,
			"bill_ref_no":            paymentIntent.BillRefNO,
			"description":            paymentIntent.Description,
			"return_url":             c.merchant.ReturnURL,
			"callback_url":           c.merchant.CallbackURL,
			"payment_type":           paymentIntent.PaymentType,
			"third_party_payment_id": paymentIntent.ThirdPartyPaymentID,
		},
	})

	if err != nil {
		return err
	}
	_, err = c.PersistDB.UpdateDiscount(context.Background(), db.UpdateDiscountParams{
		ID: discountID,
		Status: db.NullStatus{
			Status: db.StatusACTIVE,
			Valid:  true,
		},
	})

	if err != nil {
		return err
	}

	exist, err := c.Persistence.PaymentIntent.CheckWebDiscountUsage(context.Background(), dto.CheckWebDiscountUsageParams{
		ID:         paymentIntent.ID,
		DiscountID: discountID,
		CustomerID: customerID,
	})

	if err != nil {
		return err
	}
	c.result = exist
	return nil
}

func (c *checkWebDiscountUsage) theDiscountShouldBeSuccessfullyAppliedToThePaymentIntent() error {
	return c.apiTest.AssertEqual(c.result, true)
}

func (c *checkWebDiscountUsage) theCustomerCreatesAPaymentIntentUsingAutomaticDiscount(customer string) error {
	var customerID, discountID uuid.UUID
	discountID = c.automaticDiscountCreated[0].ID
	for i, v := range c.customers {
		if v.FullName == customer {
			customerID = c.customers[i].ID
		}
	}

	paymentIntent := dto.PaymentIntent{
		ID:                  uuid.New(),
		Amount:              decimal.NewFromInt(100),
		MerchantID:          c.merchant.ID,
		CurrencyID:          c.currency.ID,
		Description:         "test payment intent",
		Customer:            &dto.Customer{ID: customerID},
		BillRefNO:           "1234567",
		Status:              constant.StatusProcessing,
		PaymentType:         constant.PaymentTypeOneTime,
		ThirdPartyPaymentID: uuid.NewString(),
	}
	c.paymentIntent = append(c.paymentIntent, paymentIntent)
	err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     paymentIntent.ID,
			"amount":                 paymentIntent.Amount,
			"currency_id":            paymentIntent.CurrencyID,
			"customer_id":            paymentIntent.Customer.ID,
			"merchant_id":            paymentIntent.MerchantID,
			"status":                 paymentIntent.Status,
			"bill_ref_no":            paymentIntent.BillRefNO,
			"description":            paymentIntent.Description,
			"return_url":             c.merchant.ReturnURL,
			"callback_url":           c.merchant.CallbackURL,
			"payment_type":           paymentIntent.PaymentType,
			"third_party_payment_id": paymentIntent.ThirdPartyPaymentID,
		},
	})

	if err != nil {
		return err
	}
	_, err = c.PersistDB.UpdateDiscount(context.Background(), db.UpdateDiscountParams{
		ID: discountID,
		Status: db.NullStatus{
			Status: db.StatusACTIVE,
			Valid:  true,
		},
	})

	if err != nil {
		return err
	}

	exist, err := c.Persistence.PaymentIntent.CheckWebDiscountUsage(context.Background(), dto.CheckWebDiscountUsageParams{
		ID:         paymentIntent.ID,
		DiscountID: discountID,
		CustomerID: customerID,
	})

	if err != nil {
		return err
	}
	c.result = exist
	return nil
}

func (c *checkWebDiscountUsage) theCustomerHasAlreadyUsedTheDiscountCode(customer, code string) error {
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

	paymentIntent := dto.PaymentIntent{
		ID:                  uuid.New(),
		Amount:              decimal.NewFromInt(100),
		MerchantID:          c.merchant.ID,
		CurrencyID:          c.currency.ID,
		Description:         "test payment intent",
		BillRefNO:           "123456",
		Status:              constant.StatusSucceeded,
		PaymentType:         constant.PaymentTypeOneTime,
		ThirdPartyPaymentID: uuid.NewString(),
		DiscountID:          c.discountID,
	}
	for i, v := range c.customers {
		if v.FullName == customer {
			c.customerID = c.customers[i].ID
			paymentIntent.Customer = &dto.Customer{ID: c.customers[i].ID}
		}
	}

	c.paymentIntent = append(c.paymentIntent, paymentIntent)
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     paymentIntent.ID,
			"amount":                 paymentIntent.Amount,
			"currency_id":            paymentIntent.CurrencyID,
			"customer_id":            paymentIntent.Customer.ID,
			"merchant_id":            paymentIntent.MerchantID,
			"status":                 paymentIntent.Status,
			"bill_ref_no":            paymentIntent.BillRefNO,
			"description":            paymentIntent.Description,
			"return_url":             c.merchant.ReturnURL,
			"callback_url":           c.merchant.CallbackURL,
			"payment_type":           paymentIntent.PaymentType,
			"third_party_payment_id": paymentIntent.ThirdPartyPaymentID,
			"discount_id":            paymentIntent.DiscountID,
		},
	})

	if err != nil {
		return err
	}

	return nil
}

func (c *checkWebDiscountUsage) theCustomerAttemptsToCreateAPaymentIntentUsingTheSameDiscountCode() error {
	paymentIntent := dto.PaymentIntent{
		ID:                  uuid.New(),
		Amount:              decimal.NewFromInt(100),
		MerchantID:          c.merchant.ID,
		CurrencyID:          c.currency.ID,
		Description:         "test payment intent",
		Customer:            &dto.Customer{ID: c.customerID},
		BillRefNO:           "1234567",
		Status:              constant.StatusProcessing,
		PaymentType:         constant.PaymentTypeOneTime,
		ThirdPartyPaymentID: uuid.NewString(),
	}
	c.paymentIntent = append(c.paymentIntent, paymentIntent)
	err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     paymentIntent.ID,
			"amount":                 paymentIntent.Amount,
			"currency_id":            paymentIntent.CurrencyID,
			"customer_id":            paymentIntent.Customer.ID,
			"merchant_id":            paymentIntent.MerchantID,
			"status":                 paymentIntent.Status,
			"bill_ref_no":            paymentIntent.BillRefNO,
			"description":            paymentIntent.Description,
			"return_url":             c.merchant.ReturnURL,
			"callback_url":           c.merchant.CallbackURL,
			"payment_type":           paymentIntent.PaymentType,
			"third_party_payment_id": paymentIntent.ThirdPartyPaymentID,
		},
	})

	if err != nil {
		return err
	}
	exist, err := c.Persistence.PaymentIntent.CheckWebDiscountUsage(context.Background(), dto.CheckWebDiscountUsageParams{
		ID:         paymentIntent.ID,
		DiscountID: c.discountID,
		CustomerID: c.customerID,
	})
	if err != nil {
		return err
	}
	c.result = exist
	return nil
}

func (c *checkWebDiscountUsage) theDiscountCanNotAppliedToThePaymentIntent() error {
	return c.apiTest.AssertEqual(c.result, false)
}

func (c *checkWebDiscountUsage) customersHaveCreatedPaymentIntentsUsingTheDiscountCode(arg1 int, code string) error {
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
		paymentIntent := dto.PaymentIntent{
			ID:                  uuid.New(),
			Amount:              decimal.NewFromInt(100),
			MerchantID:          c.merchant.ID,
			CurrencyID:          c.currency.ID,
			Description:         "test payment intent",
			Customer:            &dto.Customer{ID: c.customers[i].ID},
			BillRefNO:           "123456",
			Status:              constant.StatusSucceeded,
			PaymentType:         constant.PaymentTypeOneTime,
			ThirdPartyPaymentID: uuid.NewString(),
			DiscountID:          c.discountID,
		}
		c.paymentIntent = append(c.paymentIntent, paymentIntent)
		err = c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                     paymentIntent.ID,
				"amount":                 paymentIntent.Amount,
				"currency_id":            paymentIntent.CurrencyID,
				"customer_id":            paymentIntent.Customer.ID,
				"merchant_id":            paymentIntent.MerchantID,
				"status":                 paymentIntent.Status,
				"bill_ref_no":            paymentIntent.BillRefNO,
				"description":            paymentIntent.Description,
				"return_url":             c.merchant.ReturnURL,
				"callback_url":           c.merchant.CallbackURL,
				"payment_type":           paymentIntent.PaymentType,
				"third_party_payment_id": paymentIntent.ThirdPartyPaymentID,
				"discount_id":            paymentIntent.DiscountID,
			},
		})

		if err != nil {
			return err
		}
	}
	return nil
}

func (c *checkWebDiscountUsage) customersHaveCreatedPaymentIntentsUsingAutomaticDiscount(arg1 int) error {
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
		paymentIntent := dto.PaymentIntent{
			ID:                  uuid.New(),
			Amount:              decimal.NewFromInt(100),
			MerchantID:          c.merchant.ID,
			CurrencyID:          c.currency.ID,
			Description:         "test payment intent",
			Customer:            &dto.Customer{ID: c.customers[i].ID},
			BillRefNO:           "123456",
			Status:              constant.StatusSucceeded,
			PaymentType:         constant.PaymentTypeOneTime,
			ThirdPartyPaymentID: uuid.NewString(),
			DiscountID:          c.discountID,
		}
		c.paymentIntent = append(c.paymentIntent, paymentIntent)
		err = c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                     paymentIntent.ID,
				"amount":                 paymentIntent.Amount,
				"currency_id":            paymentIntent.CurrencyID,
				"customer_id":            paymentIntent.Customer.ID,
				"merchant_id":            paymentIntent.MerchantID,
				"status":                 paymentIntent.Status,
				"bill_ref_no":            paymentIntent.BillRefNO,
				"description":            paymentIntent.Description,
				"return_url":             c.merchant.ReturnURL,
				"callback_url":           c.merchant.CallbackURL,
				"payment_type":           paymentIntent.PaymentType,
				"third_party_payment_id": paymentIntent.ThirdPartyPaymentID,
				"discount_id":            paymentIntent.DiscountID,
			},
		})

		if err != nil {
			return err
		}
	}
	return nil
}

func (c *checkWebDiscountUsage) theCustomerTriesToCreateAPaymentIntentUsingTheSameDiscountCode(customer string) error {
	var customerID uuid.UUID
	for i, v := range c.customers {
		if v.FullName == customer {
			customerID = c.customers[i].ID
		}
	}
	paymentIntent := dto.PaymentIntent{
		ID:                  uuid.New(),
		Amount:              decimal.NewFromInt(100),
		MerchantID:          c.merchant.ID,
		CurrencyID:          c.currency.ID,
		Description:         "test payment intent",
		Customer:            &dto.Customer{ID: customerID},
		BillRefNO:           "1234567",
		Status:              constant.StatusProcessing,
		PaymentType:         constant.PaymentTypeOneTime,
		ThirdPartyPaymentID: uuid.NewString(),
	}
	c.paymentIntent = append(c.paymentIntent, paymentIntent)
	err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     paymentIntent.ID,
			"amount":                 paymentIntent.Amount,
			"currency_id":            paymentIntent.CurrencyID,
			"customer_id":            paymentIntent.Customer.ID,
			"merchant_id":            paymentIntent.MerchantID,
			"status":                 paymentIntent.Status,
			"bill_ref_no":            paymentIntent.BillRefNO,
			"description":            paymentIntent.Description,
			"return_url":             c.merchant.ReturnURL,
			"callback_url":           c.merchant.CallbackURL,
			"payment_type":           paymentIntent.PaymentType,
			"third_party_payment_id": paymentIntent.ThirdPartyPaymentID,
		},
	})

	if err != nil {
		return err
	}
	exist, err := c.Persistence.PaymentIntent.CheckWebDiscountUsage(context.Background(), dto.CheckWebDiscountUsageParams{
		ID:         paymentIntent.ID,
		DiscountID: c.discountID,
		CustomerID: customerID,
	})
	if err != nil {
		return err
	}
	c.result = exist
	return nil
}

func (c *checkWebDiscountUsage) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant is registered in the system with the following details:$`,
		c.aMerchantIsRegisteredInTheSystemWithTheFollowingDetails)
	ctx.Step(`^the merchant has discounts with the following details:$`,
		c.theMerchantHasDiscountsWithTheFollowingDetails)
	ctx.Step(`^there are the following registered customers:$`,
		c.thereAreTheFollowingRegisteredCustomers)
	ctx.Step(`^the customer "([^"]*)" creates a payment intent using the discount code "([^"]*)"$`,
		c.theCustomerCreatesAPaymentIntentUsingTheDiscountCode)
	ctx.Step(`^the discount should be successfully applied to the payment intent$`,
		c.theDiscountShouldBeSuccessfullyAppliedToThePaymentIntent)
	ctx.Step(`^the customer "([^"]*)" creates a payment intent using automatic discount$`,
		c.theCustomerCreatesAPaymentIntentUsingAutomaticDiscount)
	ctx.Step(`^the customer "([^"]*)" has already used the discount code "([^"]*)"$`,
		c.theCustomerHasAlreadyUsedTheDiscountCode)
	ctx.Step(`^the customer attempts to create a payment intent using the same discount code$`,
		c.theCustomerAttemptsToCreateAPaymentIntentUsingTheSameDiscountCode)
	ctx.Step(`^the discount cannot be applied to the payment intent$`,
		c.theDiscountCanNotAppliedToThePaymentIntent)
	ctx.Step(`^(\d+) customers have successfully created payment intents using the discount code "([^"]*)"$`,
		c.customersHaveCreatedPaymentIntentsUsingTheDiscountCode)
	ctx.Step(`^(\d+) customers have successfully created payment intents using automatic discount$`,
		c.customersHaveCreatedPaymentIntentsUsingAutomaticDiscount)
	ctx.Step(`^the customer "([^"]*)" tries to create a payment intent using the same discount code$`,
		c.theCustomerTriesToCreateAPaymentIntentUsingTheSameDiscountCode)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := c.PersistDB.TruncateTable(context.Background(), c.Logger,
			[]string{"payment_intents", "discounts", "discount_codes",
				"currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			c.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		c.discountCreated = nil
		c.Discount = nil
		c.paymentIntent = nil
		c.customerID = uuid.Nil
		c.discountID = uuid.Nil
		c.automaticDiscountCreated = nil
		c.result = false
		return ctx, nil
	})
}
