package recurringpayment_test

import (
	"context"
	"encoding/json"
	"fmt"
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
	"go.uber.org/zap"
)

type RecurringSubscription struct {
	test.Instance
	apiTest                       src.ApiTest
	pgxSeeder                     seed.DB
	merchant                      dto.Merchant
	branch                        dto.Branch
	product                       dto.Product
	price                         []dto.Price
	customer                      dto.Customer
	currency                      dto.Currency
	paymentMethod                 dto.PaymentMethod
	userSubscription              []UserSubscription
	usermandate                   []dto.Mandate
	paymentIntent                 []dto.CreatePaymentIntent
	userSubscriptionPaymentMethod []dto.UserSubscriptionPaymentMethod
}

func TestRecurringSubscription(t *testing.T) {
	p := &RecurringSubscription{}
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
				"feature/reccuring_payment.feature", //nolint:all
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

//nolint:all
func (r *RecurringSubscription) subscribersSubscribeFromTheAboveGivenPlansAtDifferentTimeWithSuccessfulFirstPayment(arg1 int) error {
	for i := 0; i < arg1; i++ {
		r.userSubscription = append(r.userSubscription, UserSubscription{
			ID:                  uuid.New(),
			Price:               dto.Price{ID: r.price[i].ID},
			Customer:            dto.Customer{ID: r.customer.ID},
			Status:              constant.StatusActive,
			ThirdPartyID:        uuid.NewString(),
			NextPaymentExpected: time.Now().Add(-24 * time.Hour),
		})
		err := r.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_subscriptions",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                    r.userSubscription[i].ID,
				"customer_id":           r.userSubscription[i].Customer.ID,
				"price_id":              r.userSubscription[i].Price.ID,
				"status":                r.userSubscription[i].Status,
				"third_party_id":        r.userSubscription[i].ThirdPartyID,
				"next_payment_expected": r.userSubscription[i].NextPaymentExpected,
				"call_back_url":         r.merchant.CallbackURL,
				"return_url":            r.merchant.ReturnURL,
			},
		})

		if err != nil {
			er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
			r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"unable to create user subscription", zap.Error(er))
			return err
		}

		r.userSubscriptionPaymentMethod = append(r.userSubscriptionPaymentMethod, dto.UserSubscriptionPaymentMethod{
			ID:                 uuid.New(),
			UserSubscriptionID: r.userSubscription[i].ID,
			PaymentMethodID:    r.paymentMethod.ID,
			Status:             constant.StatusActive,
		})
		err = r.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_subscription_payment_methods",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                   r.userSubscriptionPaymentMethod[i].ID,
				"user_subscription_id": r.userSubscriptionPaymentMethod[i].UserSubscriptionID,
				"payment_method_id":    r.userSubscriptionPaymentMethod[i].PaymentMethodID,
				"status":               r.userSubscriptionPaymentMethod[i].Status,
			},
		})
		if err != nil {
			r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test paymentMethod", zap.Error(err))
			return err
		}
		r.usermandate = append(r.usermandate, dto.Mandate{
			ID:              uuid.New(),
			PaymentMethodID: r.userSubscriptionPaymentMethod[i].ID,
			Status:          constant.StatusActive,
		})
		err = r.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_mandate",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                r.usermandate[i].ID,
				"payment_method_id": r.usermandate[i].PaymentMethodID,
				"status":            r.usermandate[i].Status,
			},
		})
		if err != nil {
			r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test paymentMethod", zap.Error(err))
			return err
		}
		r.paymentIntent = append(r.paymentIntent, dto.CreatePaymentIntent{
			ID:                       uuid.New(),
			ThirdPartyPaymentID:      uuid.New().String(),
			UserSubscriptionMethodID: r.userSubscriptionPaymentMethod[i].ID,
			PaymentType:              "recurring",
			Amount:                   r.price[0].Amount,
			CallBackURL:              r.merchant.CallbackURL,
			ReturnURL:                r.merchant.ReturnURL,
			CurrencyID:               r.price[0].CurrencyID,
			Status:                   constant.StatusSucceeded,
			BranchID:                 r.branch.ID,
			BillRefNO:                uuid.NewString(),
			CustomerID:               r.customer.ID,
			SplitBill:                constant.StatusBoolNO,
			MerchantID:               r.merchant.ID,
		})
		err = r.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                          r.paymentIntent[i].ID,
				"third_party_payment_id":      r.paymentIntent[i].ThirdPartyPaymentID,
				"user_subscription_method_id": r.paymentIntent[i].UserSubscriptionMethodID,
				"payment_type":                r.paymentIntent[i].PaymentType,
				"amount":                      r.paymentIntent[i].Amount,
				"callback_url":                r.paymentIntent[i].CallBackURL,
				"return_url":                  r.paymentIntent[i].ReturnURL,
				"currency_id":                 r.paymentIntent[i].CurrencyID,
				"status":                      r.paymentIntent[i].Status,
				"branch_id":                   r.paymentIntent[i].BranchID,
				"bill_ref_no":                 r.paymentIntent[i].BillRefNO,
				"customer_id":                 r.paymentIntent[i].CustomerID,
				"merchant_id":                 r.paymentIntent[i].MerchantID,
				"split_bill":                  r.paymentIntent[i].SplitBill,
			},
		})
		if err != nil {
			r.Instance.Logger.Named("Create Payment Intent Test").Error(context.Background(),
				"error unable to seed test paymentMethod", zap.Error(err))
			return err
		}
	}
	return nil
}
func (r *RecurringSubscription) theProductHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
	r.price = []dto.Price{}
	r.userSubscription = []UserSubscription{}

	body, err := r.apiTest.ReadRows(plans, []src.Type{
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

	err = json.Unmarshal([]byte(body), &r.price)
	if err != nil {
		return err
	}
	//seed test merchant data
	r.merchant = dto.Merchant{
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

	err = r.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           r.merchant,
	})
	if err != nil {
		r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	//seed test branch data
	r.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         r.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = r.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           r.branch,
	})
	if err != nil {
		r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}
	//seed test product data
	r.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		BranchID:    r.branch.ID,
		Description: "Sewasew music stream",
		MerchantID:  r.merchant.ID,
	}
	err = r.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":          r.product.ID,
			"name":        r.product.Name,
			"branch_id":   r.product.BranchID,
			"merchant_id": r.product.MerchantID,
			"description": "Sewasew music stream",
		},
	})
	if err != nil {
		r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
		return err
	}

	//seed test currency data
	r.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  r.merchant.ID,
		FullName:    "abebe kebede",
		PhoneNumber: "0999999999",
		Email:       "abebe@gmail.com",
		Status:      constant.StatusActive,
	}
	err = r.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &r.customer,
	})

	if err != nil {
		r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))
		return err
	}

	//test currency data
	r.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = r.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           r.currency,
	})
	if err != nil {
		r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	//add test  prices
	for i := range r.price {
		r.price[i].CurrencyID = r.currency.ID
		r.price[i].ProductID = r.product.ID
		r.price[i].ID = uuid.New()
		r.price[i].GracePeriod = "48h30m5s"

		err = r.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                        r.price[i].ID,
				"name":                      r.price[i].Name,
				"product_id":                r.price[i].ProductID,
				"currency_id":               r.price[i].CurrencyID,
				"description":               r.price[i].Description,
				"amount":                    r.price[i].Amount,
				"expiration":                r.price[i].Expiration,
				"frequency":                 r.price[i].Frequency,
				"recurring_cycle":           r.price[i].RecurringCycle,
				"grace_period":              r.price[i].GracePeriod,
				"frequency_interval":        1,
				"immediate_cancell_require": r.price[i].ImmediateCancelRequire,
			},
		})
		if err != nil {
			r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test prices", zap.Error(err))
			return err
		}
	}
	//test currency data
	r.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "telebirrWallet",
		Name:                     constant.Telebirr,
		Logo:                     "tele",
		RequirePaymentInitiation: constant.StatusBoolYes,
		// Status: dto.StatusBoolYES,
	}
	err = r.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                         r.paymentMethod.ID,
			"label":                      r.paymentMethod.Label,
			"name":                       r.paymentMethod.Name,
			"logo":                       r.paymentMethod.Logo,
			"require_payment_initiation": r.paymentMethod.RequirePaymentInitiation,
		},
	})
	if err != nil {
		r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	return nil
}

func (r *RecurringSubscription) theTimeToPayNextTimeReaches() error {
	r.Instance.Module.UserSubscription.InitiateRecurringPayment(context.Background())
	//module.UserSubscription.TelebirrDDMRecurring(r.Instance.Module, context.Background())
	return nil
}

const getPaymentIntentByUserSubscriptionMethodID = `
SELECT "id",
  "third_party_payment_id",
  "user_subscription_method_id",
  "payment_type",
  "amount",
  "status",
  "reason_failed",
  "currency_id",
  "callback_url",
  "return_url",
  "branch_id",
  "description",
  "extra",
  "customer_id",
  "split_bill",
  "bill_ref_no",
  "created_at",
  "accounting_transaction_id",
  "updated_at",
  "merchant_id"
FROM payment_intents
where id = $1
  or (
    user_subscription_method_id = $2
    and "status" = 'PROCESSING'
  )`

func (r *RecurringSubscription) thereMustBePaymentIntentForThoseSubscriptions() error {
	for i := 0; i < 3; i++ {
		rows, err := r.Conn.Query(
			context.Background(),
			getPaymentIntentByUserSubscriptionMethodID,
			uuid.Nil,
			r.userSubscriptionPaymentMethod[i].ID)
		if err != nil {
			return err
		}

		defer rows.Close()

	}
	return nil
}
func (r *RecurringSubscription) firstUserCancelsSubscriptionAndTheSubscriptionIgnoreImmediateCancellation() error {
	_, err := r.PersistDB.Queries.UpdateUserSubscription(context.Background(), db.UpdateUserSubscriptionParams{
		ID: r.userSubscription[0].ID,
		CancelAtPeriodEnd: db.NullStatusBool{
			StatusBool: db.StatusBool(constant.StatusBoolYes),
			Valid:      true,
		},
		CancellationDetail: sql.MapJSONOrNull(nil),
	})
	if err != nil {
		return err
	}
	_, err = r.PersistDB.Queries.UpdateUserSubscriptionMethods(context.Background(),
		db.UpdateUserSubscriptionMethodsParams{
			ID:     r.userSubscriptionPaymentMethod[0].ID,
			Status: db.SubscriptionStatus(constant.StatusCancelled),
		})
	if err != nil {
		return err
	}
	return nil
}

func (r *RecurringSubscription) subscribersSubscribeFromTheAboveGivenPlansAndTheGraceperiodIsPassed(arg1 int) error {
	for i := 0; i < arg1; i++ {
		r.userSubscription = append(r.userSubscription, UserSubscription{
			ID:                  uuid.New(),
			Price:               dto.Price{ID: r.price[i].ID},
			Customer:            dto.Customer{ID: r.customer.ID},
			Status:              constant.StatusActive,
			ThirdPartyID:        uuid.NewString(),
			NextPaymentExpected: time.Now().Add(-96 * time.Hour),
		})
		err := r.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_subscriptions",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                    r.userSubscription[i].ID,
				"customer_id":           r.userSubscription[i].Customer.ID,
				"price_id":              r.userSubscription[i].Price.ID,
				"status":                r.userSubscription[i].Status,
				"third_party_id":        r.userSubscription[i].ThirdPartyID,
				"next_payment_expected": r.userSubscription[i].NextPaymentExpected,
				"call_back_url":         r.merchant.CallbackURL,
				"return_url":            r.merchant.ReturnURL,
			},
		})

		if err != nil {
			er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
			r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"unable to create user subscription", zap.Error(er))
			return err
		}

		r.userSubscriptionPaymentMethod = append(r.userSubscriptionPaymentMethod, dto.UserSubscriptionPaymentMethod{
			ID:                 uuid.New(),
			UserSubscriptionID: r.userSubscription[i].ID,
			PaymentMethodID:    r.paymentMethod.ID,
			Status:             constant.StatusActive,
		})
		err = r.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_subscription_payment_methods",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                   r.userSubscriptionPaymentMethod[i].ID,
				"user_subscription_id": r.userSubscriptionPaymentMethod[i].UserSubscriptionID,
				"payment_method_id":    r.userSubscriptionPaymentMethod[i].PaymentMethodID,
				"status":               r.userSubscriptionPaymentMethod[i].Status,
			},
		})
		if err != nil {
			r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test paymentMethod", zap.Error(err))
			return err
		}
		r.usermandate = append(r.usermandate, dto.Mandate{
			ID:              uuid.New(),
			PaymentMethodID: r.userSubscriptionPaymentMethod[i].ID,
			Status:          constant.StatusActive,
		})
		err = r.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_mandate",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                r.usermandate[i].ID,
				"payment_method_id": r.usermandate[i].PaymentMethodID,
				"status":            r.usermandate[i].Status,
			},
		})
		if err != nil {
			r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test paymentMethod", zap.Error(err))
			return err
		}
		r.paymentIntent = append(r.paymentIntent, dto.CreatePaymentIntent{
			ID:                       uuid.New(),
			ThirdPartyPaymentID:      uuid.New().String(),
			UserSubscriptionMethodID: r.userSubscriptionPaymentMethod[i].ID,
			PaymentType:              "recurring",
			Amount:                   r.price[0].Amount,
			CallBackURL:              r.merchant.CallbackURL,
			ReturnURL:                r.merchant.ReturnURL,
			CurrencyID:               r.price[0].CurrencyID,
			Status:                   constant.StatusSucceeded,
			BranchID:                 r.branch.ID,
			BillRefNO:                uuid.NewString(),
			CustomerID:               r.customer.ID,
			SplitBill:                constant.StatusBoolNO,
			MerchantID:               r.branch.MerchantID,
		})
		err = r.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                          r.paymentIntent[i].ID,
				"third_party_payment_id":      r.paymentIntent[i].ThirdPartyPaymentID,
				"user_subscription_method_id": r.paymentIntent[i].UserSubscriptionMethodID,
				"payment_type":                r.paymentIntent[i].PaymentType,
				"amount":                      r.paymentIntent[i].Amount,
				"callback_url":                r.paymentIntent[i].CallBackURL,
				"return_url":                  r.paymentIntent[i].ReturnURL,
				"currency_id":                 r.paymentIntent[i].CurrencyID,
				"status":                      r.paymentIntent[i].Status,
				"branch_id":                   r.paymentIntent[i].BranchID,
				"bill_ref_no":                 r.paymentIntent[i].BillRefNO,
				"customer_id":                 r.paymentIntent[i].CustomerID,
				"split_bill":                  r.paymentIntent[i].SplitBill,
				"merchant_id":                 r.paymentIntent[i].MerchantID,
			},
		})
		if err != nil {
			r.Instance.Logger.Named("Create Payment Intent Test").Error(context.Background(),
				"error unable to seed test paymentMethod", zap.Error(err))
			return err
		}
	}
	return nil
}

func (r *RecurringSubscription) theFirstUserSubscriptionCouldNotHavePaymentIntentWithProcessingStatus() error {
	sub, err := r.PersistDB.Queries.GetUserSubscriptionByID(context.Background(),
		db.GetUserSubscriptionByIDParams{
			ID: r.userSubscription[0].ID,
		})
	if err != nil {
		return err
	}
	if sub.Status != db.SubscriptionStatus(constant.StatusCancelled) {
		return fmt.Errorf("status could be Cancele")
	}
	// pi, err := r.PersistDB.Queries.GetPaymentIntentByConversationID(context.Background(),
	// 	db.GetPaymentIntentByConversationIDParams{
	// 		UserSubscriptionMethodID: sql.UUIDOrNull(r.userSubscriptionPaymentMethod[0].ID),
	// 	})
	// if err != nil {
	// 	return err
	// }
	// if pi.StatusCode.String != string(constant.StatusSucceeded) {
	// 	return fmt.Errorf("status could be StatusSucceeded")
	// }
	return nil
}

func (r *RecurringSubscription) theUserSubscriptionStatusShouldBe(arg1 string) error {
	for i := 0; i < 3; i++ {
		sub, err := r.PersistDB.Queries.GetUserSubscriptionByID(context.Background(),
			db.GetUserSubscriptionByIDParams{
				ID: r.userSubscription[i].ID,
			})
		if err != nil {
			return err
		}
		if sub.Status != db.SubscriptionStatus(arg1) {
			return fmt.Errorf("status could be%s", arg1)
		}
	}
	return nil
}

func (r *RecurringSubscription) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^(\d+) subscribers subscribe from the above given plans at different time with successful first payment$`,
		r.subscribersSubscribeFromTheAboveGivenPlansAtDifferentTimeWithSuccessfulFirstPayment)
	ctx.Step(`^the product has the following subscription plans:$`, r.theProductHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the time to pay next time reaches$`, r.theTimeToPayNextTimeReaches)
	ctx.Step(`^there must be payment Intent for those subscriptions$`, r.thereMustBePaymentIntentForThoseSubscriptions)
	ctx.Step(`^first user Cancels subscription and the subscription ignore immediate cancellation$`,
		r.firstUserCancelsSubscriptionAndTheSubscriptionIgnoreImmediateCancellation)
	ctx.Step(`^(\d+) subscribers subscribe from the above given plans and the grace_period is passed$`,
		r.subscribersSubscribeFromTheAboveGivenPlansAndTheGraceperiodIsPassed)
	ctx.Step(`^the first user subscription could not have payment intent with processing status$`,
		r.theFirstUserSubscriptionCouldNotHavePaymentIntentWithProcessingStatus)
	ctx.Step(`^the user subscription status should be "([^"]*)"$`, r.theUserSubscriptionStatusShouldBe)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := r.Instance.PersistDB.TruncateTable(context.Background(), r.Instance.Logger,
			[]string{"user_mandate", "payment_intents", "user_subscription_payment_methods", "user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			r.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		r.price = []dto.Price{}
		r.userSubscription = []UserSubscription{}
		r.paymentIntent = []dto.CreatePaymentIntent{}
		r.userSubscriptionPaymentMethod = []dto.UserSubscriptionPaymentMethod{}
		r.usermandate = []dto.Mandate{}

		return ctx, nil
	})
}

type UserSubscription struct {
	ID                       uuid.UUID           `json:"id,omitempty"`
	Customer                 dto.Customer        `json:"customer"`
	Price                    dto.Price           `json:"price"`
	ThirdPartyID             string              `json:"third_party_id,omitempty"`
	Status                   constant.Status     `json:"status"`
	LastPaid                 time.Time           `json:"last_paid"`
	NextPaymentExpected      time.Time           `json:"next_payment_expected"`
	TotalCyclesPaid          int64               `json:"total_cycles_paid"`
	Remark                   string              `json:"remark"`
	ProcessorInitiated       constant.StatusBool `json:"processor_initiated"`
	TrialStart               time.Time           `json:"trial_start"`
	TrialEnd                 time.Time           `json:"trial_end"`
	CurrentPeriodStart       time.Time           `json:"current_period_start"`
	CurrentPeriodEnd         time.Time           `json:"current_period_end"`
	CancelledAt              time.Time           `json:"cancelled_at"`
	CancelAtPeriodEnd        constant.StatusBool `json:"cancel_at_period_end"`
	RequirePaymentInitiation constant.StatusBool `json:"require_payment_initiation"`
	CreatedAt                time.Time           `json:"created_at"`
	UpdatedAt                time.Time           `json:"updated_at"`
}
