package validatediscount

import (
	"context"
	"encoding/json"
	"net/http"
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
)

type validateDiscount struct {
	test.Instance
	apiTest                  src.ApiTest
	pgxSeeder                seed.DB
	merchant                 dto.Merchant
	product                  dto.Product
	customer                 dto.Customer
	price                    []dto.Price
	currency                 dto.Currency
	paymentMethod            dto.PaymentMethod
	userSubscription         dto.UserSubscription
	discountCreated          []db.CreateMerchantDiscountnewRow
	automaticDiscountCreated []db.CreateMerchantAutomaticDiscountRow
	Discount                 []dto.CreateDiscountParams
	paymentID                uuid.UUID
	discountDetail           dto.DiscountApplicationDetail
}

func TestValidateDiscount(t *testing.T) {
	p := &validateDiscount{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("validate-discount-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "validate Discount test",
		&src.TestOptions{
			Paths: []string{
				"feature/validate_discount.feature",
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
func (v *validateDiscount) theMerchantHasDiscountsWithTheFollowingDetails(discount *godog.Table) error {
	body, err := v.apiTest.ReadRows(discount, []src.Type{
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

	err = json.Unmarshal([]byte(body), &v.Discount)
	if err != nil {
		return err
	}

	for i, d := range v.Discount {
		d.CurrencyID = v.currency.ID
		v.Discount[i].PriceAmount = []dto.PriceAmount{
			{
				PriceID: v.price[0].ID,
				Amount:  decimal.NewFromFloat(5),
			},
			{
				PriceID: v.price[1].ID,
				Amount:  decimal.NewFromInt(5),
			},
			{
				PriceID: v.price[2].ID,
				Amount:  decimal.NewFromFloat(5),
			},
		}

		if d.IsAutomatic {
			if err := v.createAutomaticDiscount(d, i); err != nil {
				return err
			}
		} else {
			if err := v.createManualDiscount(d, i); err != nil {
				return err
			}
		}
	}
	//test currency data
	v.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "telebirrWallet",
		Name:                     constant.Telebirr,
		Logo:                     "tele",
		RequirePaymentInitiation: constant.StatusBoolNO,
		// Status: constant.StatusBoolYES,
	}

	err = v.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    v.paymentMethod.ID,
			"label": v.paymentMethod.Label,
			"name":  v.paymentMethod.Name,
			"logo":  v.paymentMethod.Logo,
		},
	})
	if err != nil {
		return err
	}

	v.userSubscription = dto.UserSubscription{
		ID:    uuid.New(),
		Price: dto.Price{ID: v.price[0].ID},
		Customer: dto.Customer{
			ID:         v.customer.ID,
			MerchantID: v.merchant.ID,
		},
		Status:       constant.StatusPending,
		ThirdPartyID: uuid.NewString(),
	}

	err = v.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":             v.userSubscription.ID,
			"customer_id":    v.userSubscription.Customer.ID,
			"price_id":       v.userSubscription.Price.ID,
			"status":         v.userSubscription.Status,
			"third_party_id": v.userSubscription.ThirdPartyID,
			"call_back_url":  v.merchant.CallbackURL,
			"return_url":     v.merchant.ReturnURL,
		},
	})
	if err != nil {
		return errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
	}

	return nil
}

func (v *validateDiscount) theMerchantHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
	body, err := v.apiTest.ReadRows(plans, []src.Type{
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

	err = json.Unmarshal([]byte(body), &v.price)
	if err != nil {
		return err
	}
	//seed test merchant data
	v.merchant = dto.Merchant{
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

	err = v.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           v.merchant,
	})
	if err != nil {
		return err
	}

	if _, err := v.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  v.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	//seed test product data
	v.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		Description: "Sewasew music stream",
		MerchantID:  v.merchant.ID,
	}

	err = v.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          v.product.ID,
			"name":        v.product.Name,
			"merchant_id": v.product.MerchantID,

			"description": "Sewasew music stream",
		},
	})
	if err != nil {
		return err
	}

	//seed test currency data
	v.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  v.merchant.ID,
		FullName:    "abebe kebede",
		PhoneNumber: "251999999999",
		Email:       "abebe@gmail.com",
		Status:      constant.StatusActive,
	}

	err = v.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &v.customer,
	})
	if err != nil {
		return err
	}

	//test currency data
	v.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	err = v.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           v.currency,
	})
	if err != nil {
		return err
	}

	//add test  prices
	for i := 0; i < len(v.price); i++ {
		v.price[i].CurrencyID = v.currency.ID
		v.price[i].ProductID = v.product.ID
		v.price[i].ID = uuid.New()
		v.price[i].GracePeriod = "1 day 2 hour"
		v.price[i].ImmediateCancelRequire = constant.StatusBoolNO

		err = v.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                       v.price[i].ID,
				"name":                     v.price[i].Name,
				"product_id":               v.price[i].ProductID,
				"currency_id":              v.price[i].CurrencyID,
				"description":              v.price[i].Description,
				"amount":                   v.price[i].Amount,
				"expiration":               v.price[i].Expiration,
				"frequency":                v.price[i].Frequency,
				"recurring_cycle":          v.price[i].RecurringCycle,
				"frequency_interval":       1,
				"grace_period":             v.price[i].GracePeriod,
				"immediate_cancel_require": v.price[i].ImmediateCancelRequire,
			},
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (v *validateDiscount) theMerchantSendsADiscountCodeThatIsNotCurrentlyActive() error {
	_, err := v.PersistDB.UpdateDiscount(context.Background(), db.UpdateDiscountParams{
		ID: v.discountCreated[0].ID,
		Status: db.NullStatus{
			Status: db.StatusPENDING,
			Valid:  true,
		},
	})
	if err != nil {
		return err
	}

	req := dto.ValidateDiscount{
		PaymentType:  v.Discount[0].PaymentType,
		DiscountCode: v.Discount[0].DiscountCode,
		ID:           v.userSubscription.ID,
	}

	reqbody, err := json.Marshal(req)
	if err != nil {
		return err
	}

	v.apiTest.Body = string(reqbody)
	v.apiTest.URL = "/api/v2/checkout/discounts/validate"
	v.apiTest.Method = http.MethodPatch
	v.apiTest.SetHeader("Content-Type", "application/json")
	// send the request
	v.apiTest.SendRequest()

	return nil
}

func (v *validateDiscount) theMerchantSendsARequestToValidateAnActiveDiscountCode() error {
	_, err := v.PersistDB.UpdateDiscount(context.Background(), db.UpdateDiscountParams{
		ID: v.discountCreated[0].ID,
		Status: db.NullStatus{
			Status: db.StatusACTIVE,
			Valid:  true,
		},
	})
	if err != nil {
		return err
	}

	req := dto.ValidateDiscount{
		PaymentType:  v.Discount[0].PaymentType,
		DiscountCode: v.Discount[0].DiscountCode,
		ID:           v.userSubscription.ID,
	}

	reqbody, err := json.Marshal(req)
	if err != nil {
		return err
	}

	v.apiTest.Body = string(reqbody)
	v.apiTest.URL = "/api/v2/checkout/discounts/validate"
	v.apiTest.Method = http.MethodPatch
	v.apiTest.SetHeader("Content-Type", "application/json")
	// send the request
	v.apiTest.SendRequest()

	return nil
}

func (v *validateDiscount) theSystemShouldReturnAMessageSaying(message string) error {
	if err := v.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return v.apiTest.AssertStringValueOnPathInResponse("error.message", message)
}

func (v *validateDiscount) theSystemShouldReturnPaymentDetailsAfterApplyingTheDiscount() error {
	resp := dto.DiscountedSubscriptionDetail{
		Discount:         dto.Discount{},
		OldAmount:        v.price[0].Amount,
		DiscountedAmount: v.price[0].Amount.Sub(v.Discount[0].PriceAmount[0].Amount),
	}

	if err := v.apiTest.AssertBodyColumnsMatch(); err != nil {
		return err
	}

	if err := v.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	if err := v.apiTest.AssertStringValueOnPathInResponse("data.old_amount",
		resp.OldAmount.String()); err != nil {
		return err
	}

	return v.apiTest.AssertStringValueOnPathInResponse("data.discounted_amount",
		resp.DiscountedAmount.String())
}
func (v *validateDiscount) theMerchantSendsARequestToValidateAnActiveAutomaticDiscountCodeForRecurring() error {
	_, err := v.PersistDB.UpdateDiscount(context.Background(), db.UpdateDiscountParams{
		ID: v.automaticDiscountCreated[0].ID,
		Status: db.NullStatus{
			Status: db.StatusACTIVE,
			Valid:  true,
		},
	})
	if err != nil {
		return err
	}

	sub, err := v.Persistence.UserSubscription.GetUserSubscriptionDetailByID(context.Background(),
		v.userSubscription.ID)
	if err != nil {
		return err
	}

	discountDetail, err := v.Module.UserSubscription.ValidateAutomaticSubscriptionDiscount(
		context.Background(), *sub)
	if err != nil {
		return err
	}

	v.discountDetail = *discountDetail

	return nil
}
func (v *validateDiscount) theMerchantSendsARequestToValidateAnActiveAutomaticDiscountCodeForOnetime() error {
	v.paymentID = uuid.New()

	wallet, err := v.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), v.merchant.ID)
	if err != nil {
		return err
	}

	err = v.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     v.paymentID,
			"amount":                 10,
			"currency_id":            v.currency.ID,
			"customer_id":            v.customer.ID,
			"merchant_id":            v.merchant.ID,
			"split_bill":             "YES",
			"status":                 constant.StatusPending,
			"bill_ref_no":            "124uu857ythg9thg",
			"description":            "test web discount",
			"return_url":             "https://example.com",
			"callback_url":           "https://example.com",
			"payment_type":           "ONETIME",
			"third_party_payment_id": uuid.NewString(),
			"wallet_id":              wallet.ID,
		},
	})
	if err != nil {
		return err
	}

	_, err = v.PersistDB.UpdateDiscount(context.Background(), db.UpdateDiscountParams{
		ID: v.automaticDiscountCreated[1].ID,
		Status: db.NullStatus{
			Status: db.StatusACTIVE,
			Valid:  true,
		},
	})
	if err != nil {
		return err
	}

	payment, err := v.Persistence.PaymentIntent.GetPaymentIntentDetail(context.Background(),
		v.paymentID, uuid.Nil)
	if err != nil {
		return err
	}

	discountDetail, err := v.Module.PaymentIntent.ValidateAutomaticWebDiscount(context.Background(), *payment)
	if err != nil {
		return err
	}

	v.discountDetail = *discountDetail

	return nil
}
func (v *validateDiscount) theSystemShouldReturnDiscountApplicationDetailsAfterApplyingTheDiscount() error {
	return v.apiTest.AssertEqual(v.discountDetail.Applied, constant.StatusBoolYes)
}
func (v *validateDiscount) thenTheSystemShouldReturnAErrorMessageSaying(message string) error {
	if err := v.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return v.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
}
func (v *validateDiscount) theMerchantSendsADiscountCodeThatWithSubscriptionPlanThatDoesNotIncludeDiscount() error {
	_, err := v.Conn.Exec(context.Background(), updateUserSubscription,
		v.price[1].ID, v.userSubscription.ID)
	if err != nil {
		return err
	}

	req := dto.ValidateDiscount{
		PaymentType:  v.Discount[0].PaymentType,
		DiscountCode: v.Discount[0].DiscountCode,
		ID:           v.userSubscription.ID,
	}

	reqbody, err := json.Marshal(req)
	if err != nil {
		return err
	}

	v.apiTest.Body = string(reqbody)
	v.apiTest.URL = "/api/v2/checkout/discounts/validate"
	v.apiTest.Method = http.MethodPatch
	v.apiTest.SetHeader("Content-Type", "application/json")
	// send the request
	v.apiTest.SendRequest()

	return nil
}
func (v *validateDiscount,
) theMerchantSendsARequestToValidateAnActiveDiscountCodeWithTheFollowingDetails(validate *godog.Table) error {
	body, err := v.apiTest.ReadRow(validate, []src.Type{
		{
			Column: "id",
			Kind:   src.Any,
		},
	}, true)
	if err != nil {
		return err
	}

	req := dto.ValidateDiscount{}

	err = json.Unmarshal([]byte(body), &req)
	if err != nil {
		return err
	}

	reqbody, err := json.Marshal(req)
	if err != nil {
		return err
	}

	v.apiTest.Body = string(reqbody)
	v.apiTest.URL = "/api/v2/checkout/discounts/validate"
	v.apiTest.Method = http.MethodPatch
	v.apiTest.SetHeader("Content-Type", "application/json")
	// send the request
	v.apiTest.SendRequest()

	return nil
}

func (v *validateDiscount) theMerchantSendsARequestToValidateAnActiveDiscountCodeForONETIME() error {
	v.paymentID = uuid.New()

	wallet, err := v.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), v.merchant.ID)
	if err != nil {
		return err
	}

	err = v.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     v.paymentID,
			"amount":                 10,
			"currency_id":            v.currency.ID,
			"customer_id":            v.customer.ID,
			"merchant_id":            v.merchant.ID,
			"split_bill":             "YES",
			"status":                 constant.StatusPending,
			"bill_ref_no":            "124uu857ythg9thg",
			"description":            "test web discount",
			"return_url":             "https://example.com",
			"callback_url":           "https://example.com",
			"payment_type":           "ONETIME",
			"third_party_payment_id": uuid.NewString(),
			"wallet_id":              wallet.ID,
		},
	})
	if err != nil {
		return err
	}

	_, err = v.PersistDB.UpdateDiscount(context.Background(), db.UpdateDiscountParams{
		ID: v.discountCreated[1].ID,
		Status: db.NullStatus{
			Status: db.StatusACTIVE,
			Valid:  true,
		},
	})
	if err != nil {
		return err
	}

	req := dto.ValidateDiscount{
		PaymentType:  v.Discount[1].PaymentType,
		DiscountCode: v.Discount[1].DiscountCode,
		ID:           v.paymentID,
	}

	reqbody, err := json.Marshal(req)
	if err != nil {
		return err
	}

	v.apiTest.Body = string(reqbody)
	v.apiTest.URL = "/api/v2/checkout/discounts/validate"
	v.apiTest.Method = http.MethodPatch
	v.apiTest.SetHeader("Content-Type", "application/json")
	// send the request
	v.apiTest.SendRequest()

	return nil
}

func (v *validateDiscount) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^the merchant has discounts with the following details:$`,
		v.theMerchantHasDiscountsWithTheFollowingDetails)
	ctx.Step(`^the merchant has the following subscription plans:$`,
		v.theMerchantHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the merchant sends a discount code that is not currently active$`,
		v.theMerchantSendsADiscountCodeThatIsNotCurrentlyActive)
	ctx.Step(`^the merchant sends a request to validate an active discount code$`,
		v.theMerchantSendsARequestToValidateAnActiveDiscountCode)
	ctx.Step(`^the system should return payment details after applying the discount\.$`,
		v.theSystemShouldReturnPaymentDetailsAfterApplyingTheDiscount)
	ctx.Step(`^the merchant sends a request to validate an active automatic discount code for RECURRING$`,
		v.theMerchantSendsARequestToValidateAnActiveAutomaticDiscountCodeForRecurring)
	ctx.Step(`^the merchant sends a request to validate an active automatic discount code for ONETIME$`,
		v.theMerchantSendsARequestToValidateAnActiveAutomaticDiscountCodeForOnetime)
	ctx.Step(`^the system should return discount application details after applying the discount.$`,
		v.theSystemShouldReturnDiscountApplicationDetailsAfterApplyingTheDiscount)
	ctx.Step(`^the system should return a message saying "([^"]*)"$`,
		v.theSystemShouldReturnAMessageSaying)
	ctx.Step(`^the merchant sends a request to validate an active discount code with the following details:$`,
		v.theMerchantSendsARequestToValidateAnActiveDiscountCodeWithTheFollowingDetails)
	ctx.Step(`^Then the system should return an error message saying "([^"]*)"$`,
		v.thenTheSystemShouldReturnAErrorMessageSaying)
	ctx.Step(`^the merchant sends a request to validate an active discount code for ONETIME$`,
		v.theMerchantSendsARequestToValidateAnActiveDiscountCodeForONETIME)
	ctx.Step(`^the merchant sends a discount code that with subscription plan that does not include discount$`,
		v.theMerchantSendsADiscountCodeThatWithSubscriptionPlanThatDoesNotIncludeDiscount)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := v.PersistDB.TruncateTable(context.Background(), v.Logger,
			[]string{"discounts", "discount_codes", "user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			v.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		v.discountCreated = nil
		v.automaticDiscountCreated = nil
		v.Discount = nil
		v.price = nil
		v.discountDetail = dto.DiscountApplicationDetail{}
		v.userSubscription = dto.UserSubscription{}

		return ctx, nil
	})
}

const updateUserSubscription = `update user_subscriptions set price_id = $1 where id = $2`

func (v *validateDiscount) createAutomaticDiscount(discount dto.CreateDiscountParams, i int) error {
	autodiscountCreated, err := v.PersistDB.CreateMerchantAutomaticDiscount(context.Background(),
		db.CreateMerchantAutomaticDiscountParams{
			MerchantID:           v.merchant.ID,
			PaymentMethodIds:     nil,
			MaxBudget:            sql.Int64OrNull(discount.MaxBudget),
			MaxRedemption:        sql.Int64OrNull(discount.MaxRedemption),
			MaxRedemptionPerUser: discount.MaxRedemptionPerUser,
			EffectiveTo:          time.Now().Add(48 * time.Hour),
			EffectiveFrom:        time.Now().Add(-2 * time.Hour),
			Duration:             db.DurationEnum(discount.Duration),
			NumberOfCycles:       sql.Int64OrNull(discount.NumberOfCycles),
			DiscountType:         db.AmountType(discount.DiscountType),
			Amount:               v.Discount[0].PriceAmount[0].Amount,
			CurrencyID:           discount.CurrencyID,
			PaymentType:          string(discount.PaymentType),
		})
	if err != nil {
		return err
	}

	if err := v.Persistence.Discount.CreatePriceDiscountAmounts(context.Background(),
		dto.CreatePlanDiscount{
			DiscountID: autodiscountCreated.ID,
			PlanAmount: v.Discount[i].PriceAmount,
		}); err != nil {
		return err
	}

	v.automaticDiscountCreated = append(v.automaticDiscountCreated, autodiscountCreated)

	return nil
}

func (v *validateDiscount) createManualDiscount(discount dto.CreateDiscountParams, i int) error {
	discountCreated, err := v.PersistDB.CreateMerchantDiscountnew(context.Background(),
		db.CreateMerchantDiscountnewParams{
			Code:                 sql.StringOrNull(discount.DiscountCode),
			MerchantID:           v.merchant.ID,
			PaymentMethodIds:     nil,
			MaxBudget:            sql.Int64OrNull(discount.MaxBudget),
			MaxRedemption:        sql.Int64OrNull(discount.MaxRedemption),
			MaxRedemptionPerUser: discount.MaxRedemptionPerUser,
			EffectiveTo:          time.Now().Add(48 * time.Hour),
			EffectiveFrom:        time.Now().Add(-2 * time.Hour),
			Duration:             db.DurationEnum(discount.Duration),
			NumberOfCycles:       sql.Int64OrNull(discount.NumberOfCycles),
			DiscountType:         db.AmountType(discount.DiscountType),
			Amount:               v.Discount[0].PriceAmount[0].Amount,
			CurrencyID:           discount.CurrencyID,
			PaymentType:          string(discount.PaymentType),
		})
	if err != nil {
		return err
	}

	if err := v.Persistence.Discount.CreatePriceDiscountAmounts(context.Background(),
		dto.CreatePlanDiscount{
			DiscountID: discountCreated.ID,
			PlanAmount: v.Discount[i].PriceAmount,
		}); err != nil {
		return err
	}

	v.discountCreated = append(v.discountCreated, discountCreated)

	return nil
}
