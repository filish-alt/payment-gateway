package cancelusersubscriptionwithstatuscancelling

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

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type CancelSubscription struct {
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
	userSubscription              dto.UserSubscription
	usermandate                   dto.Mandate
	userSubscriptionPaymentMethod dto.UserSubscriptionPaymentMethod
}

func TestCancelSubscription(t *testing.T) {
	p := &CancelSubscription{}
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
				"feature/Cancel_User_Subscription_With_Status_Cancelling.feature",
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
func (c *CancelSubscription) aCompanyHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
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
				"frequency_interval":        1,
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

func (c *CancelSubscription) cronStartsToCancelSubscriptionWithStatusCancelling() error {
	c.Instance.Module.UserSubscription.CancelUserSubscriptionWithStatusCancelling(context.Background())
	//module.UserSubscription.TelebirrDDMRecurring(r.Instance.Module, context.Background())
	return nil
}

func (c *CancelSubscription) subscriptonsUnderTheFirstPlanCouldBeCancelledSuccessfully() error {
	time.Sleep(5 * time.Second)
	userSub, err := c.Instance.PersistDB.Queries.GetUserSubscriptionByID(context.Background(),
		db.GetUserSubscriptionByIDParams{
			ID: c.userSubscription.ID,
		})
	if err != nil {
		return err
	}
	if userSub.CancellationDetail.Bytes == nil {
		return fmt.Errorf("feedback and reason cannot be empty")
	}
	if userSub.PriceImmediateCancellRequire != db.StatusBoolYES {
		if userSub.CancelAtPeriodEnd.StatusBool != db.StatusBool(constant.StatusBoolYes) {
			return fmt.Errorf("user Subscription status mismatch: got %v, want %v",
				userSub.Status, db.SubscriptionStatus(constant.StatusCancelled))
		}
	} else {
		if userSub.Status != db.SubscriptionStatusCANCELED {
			return fmt.Errorf("user Subscription status mismatch: got %v, want %v",
				userSub.Status, db.SubscriptionStatus(constant.StatusCancelled))
		}
	}
	_, err = c.Instance.PersistDB.GetusersubscriptionMethods(context.Background(),
		db.GetusersubscriptionMethodsParams{
			UserSubscriptionID: c.userSubscription.ID,
			Status:             db.SubscriptionStatusACTIVE,
		},
	)
	if err != nil {
		return err
	}
	return nil
}

func (c *CancelSubscription,
) whileCustomersSubscribeForTheFirstplanTheMerchantNeedsToDeleteTheFirstPlan() error {
	c.userSubscription = dto.UserSubscription{
		ID:           uuid.New(),
		Price:        dto.Price{ID: c.price[0].ID},
		Customer:     dto.Customer{ID: c.customer.ID},
		Status:       constant.StatusCancelling,
		ThirdPartyID: "d976989c-cb23-4b1c-abf2-c4d677cb1394",
	}
	err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":             c.userSubscription.ID,
			"customer_id":    c.userSubscription.Customer.ID,
			"price_id":       c.userSubscription.Price.ID,
			"status":         c.userSubscription.Status,
			"third_party_id": c.userSubscription.ThirdPartyID,
			"call_back_url":  c.merchant.CallbackURL,
			"return_url":     c.merchant.ReturnURL,
		},
	})
	if err != nil {
		er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		c.Instance.Logger.Named("Create User Subscription Mandate Test").Error(context.Background(),
			"unable to create user subscription", zap.Error(er))
		return err
	}
	c.userSubscriptionPaymentMethod = dto.UserSubscriptionPaymentMethod{
		ID:                 uuid.New(),
		UserSubscriptionID: c.userSubscription.ID,
		PaymentMethodID:    c.paymentMethod.ID,
		Status:             constant.StatusActive,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscription_payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                   c.userSubscriptionPaymentMethod.ID,
			"user_subscription_id": c.userSubscriptionPaymentMethod.UserSubscriptionID,
			"payment_method_id":    c.userSubscriptionPaymentMethod.PaymentMethodID,
			"status":               c.userSubscriptionPaymentMethod.Status,
		},
	})
	if err != nil {
		c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	c.usermandate = dto.Mandate{
		ID:                       uuid.New(),
		PaymentMethodID:          c.userSubscriptionPaymentMethod.ID,
		Status:                   constant.StatusActive,
		PaymentProviderMandateID: uuid.NewString(),
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_mandate",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                          c.usermandate.ID,
			"payment_method_id":           c.usermandate.PaymentMethodID,
			"status":                      c.usermandate.Status,
			"payment_provider_mandate_id": c.usermandate.PaymentProviderMandateID,
		},
	})
	if err != nil {
		c.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	return nil
}

func (c *CancelSubscription) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a company has the following subscription plans:$`,
		c.aCompanyHasTheFollowingSubscriptionPlans)
	ctx.Step(`^cron starts to cancel subscription with status cancelling$`,
		c.cronStartsToCancelSubscriptionWithStatusCancelling)
	ctx.Step(`^subscriptions under the first plan could be cancelled successfully$`,
		c.subscriptonsUnderTheFirstPlanCouldBeCancelledSuccessfully)
	ctx.Step(`^While customers subscribe for the firstplan the merchant needs to delete the first plan$`,
		c.whileCustomersSubscribeForTheFirstplanTheMerchantNeedsToDeleteTheFirstPlan)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := c.Instance.PersistDB.TruncateTable(context.Background(), c.Instance.Logger,
			[]string{"user_mandate", "transactions", "payment_intents", "user_subscription_payment_methods",
				"user_subscriptions", "prices", "currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			c.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
