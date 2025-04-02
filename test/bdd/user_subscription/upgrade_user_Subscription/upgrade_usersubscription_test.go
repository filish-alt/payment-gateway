package upgradeusersubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"paymentgateway/test/bdd"
	"testing"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type UpgradeSubscription struct {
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
	userSubscription              []dto.UserSubscription
	usermandate                   dto.Mandate
	paymentIntent                 dto.CreatePaymentIntent
	userSubscriptionPaymentMethod dto.UserSubscriptionPaymentMethod
}

func TestUpgradeSubscription(t *testing.T) {
	p := &UpgradeSubscription{}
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
				"feature/upgrade_usersubscription.feature",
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
func (t *UpgradeSubscription) aCompanyHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
	body, err := t.apiTest.ReadRows(plans, []src.Type{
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

	err = json.Unmarshal([]byte(body), &t.price)
	if err != nil {
		return err
	}
	//seed test merchant data
	t.merchant = dto.Merchant{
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

	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           t.merchant,
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	if _, err := t.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  t.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	merchantKey := t.Platform.Token.GenerateRandomKey()

	mK := map[string]any{
		"id":             uuid.New(),
		"token_id":       uuid.New(),
		"webhook_secret": merchantKey,
		"merchant_id":    t.merchant.ID,
		"status":         constant.StatusActive,
	}

	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           mK,
	})

	if err != nil {
		t.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	//seed test branch data
	t.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         t.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "251988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           t.branch,
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}
	//seed test product data
	t.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		BranchID:    t.branch.ID,
		Description: "Sewasew music stream",
		MerchantID:  t.merchant.ID,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":          t.product.ID,
			"name":        t.product.Name,
			"branch_id":   t.branch.ID,
			"description": "Sewasew music stream",
			"merchant_id": t.product.MerchantID,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
		return err
	}

	//seed test currency data
	t.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  t.merchant.ID,
		FullName:    "abebe kebede",
		PhoneNumber: "251999999999",
		Email:       "abebe@gmail.com",
		Status:      constant.StatusActive,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &t.customer,
	})

	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))
		return err
	}

	//test currency data
	t.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           t.currency,
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	//add test  prices
	for i := range t.price {
		t.price[i].CurrencyID = t.currency.ID
		t.price[i].ProductID = t.product.ID
		t.price[i].ID = uuid.New()
		t.price[i].ImmediateCancelRequire = constant.StatusBoolNO

		err = t.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                       t.price[i].ID,
				"name":                     t.price[i].Name,
				"product_id":               t.price[i].ProductID,
				"currency_id":              t.price[i].CurrencyID,
				"description":              t.price[i].Description,
				"amount":                   t.price[i].Amount,
				"expiration":               t.price[i].Expiration,
				"frequency":                t.price[i].Frequency,
				"recurring_cycle":          t.price[i].RecurringCycle,
				"frequency_interval":       1,
				"immediate_cancel_require": t.price[i].ImmediateCancelRequire,
			},
		})
		if err != nil {
			t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test prices", zap.Error(err))
			return err
		}
	}
	//test currency data
	t.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "telebirrWallet",
		Name:                     constant.Telebirr,
		Logo:                     "tele",
		RequirePaymentInitiation: constant.StatusBoolNO,
		// Status: constant.StatusBoolYES,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    t.paymentMethod.ID,
			"label": t.paymentMethod.Label,
			"name":  t.paymentMethod.Name,
			"logo":  t.paymentMethod.Logo,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	return nil
}
func (t *UpgradeSubscription) aUserSubscribesForFirstPlan() error {
	t.userSubscription = append(t.userSubscription, dto.UserSubscription{
		ID:           uuid.New(),
		ThirdPartyID: uuid.NewString(),
		Price:        dto.Price{ID: t.price[0].ID},
		Customer:     dto.Customer{ID: t.customer.ID},
		Status:       constant.StatusActive,
	})
	err := t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":             t.userSubscription[0].ID,
			"customer_id":    t.userSubscription[0].Customer.ID,
			"price_id":       t.userSubscription[0].Price.ID,
			"status":         t.userSubscription[0].Status,
			"third_party_id": t.userSubscription[0].ThirdPartyID,
			"call_back_url":  t.merchant.CallbackURL,
			"return_url":     t.merchant.ReturnURL,
		},
	})

	if err != nil {
		er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		t.Instance.Logger.Named("Create User Subscription Mandate Test").Error(context.Background(),
			"unable to create user subscription", zap.Error(er))
		return err
	}
	t.userSubscriptionPaymentMethod = dto.UserSubscriptionPaymentMethod{
		ID:                 uuid.New(),
		UserSubscriptionID: t.userSubscription[0].ID,
		PaymentMethodID:    t.paymentMethod.ID,
		Status:             constant.StatusActive,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscription_payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                   t.userSubscriptionPaymentMethod.ID,
			"user_subscription_id": t.userSubscriptionPaymentMethod.UserSubscriptionID,
			"payment_method_id":    t.userSubscriptionPaymentMethod.PaymentMethodID,
			"status":               t.userSubscriptionPaymentMethod.Status,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	t.usermandate = dto.Mandate{
		ID:                       uuid.New(),
		PaymentMethodID:          t.userSubscriptionPaymentMethod.ID,
		Status:                   constant.StatusActive,
		PayerRefID:               uuid.New(),
		PaymentProviderMandateID: uuid.NewString(),
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_mandate",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                          t.usermandate.ID,
			"payment_method_id":           t.usermandate.PaymentMethodID,
			"status":                      t.usermandate.Status,
			"payer_ref_id":                t.usermandate.PayerRefID,
			"payment_provider_mandate_id": t.usermandate.PaymentProviderMandateID,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	wallet, err := t.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), t.merchant.ID)
	if err != nil {
		return err
	}
	t.paymentIntent = dto.CreatePaymentIntent{
		ID:                       uuid.New(),
		ThirdPartyPaymentID:      uuid.New().String(),
		UserSubscriptionMethodID: t.userSubscriptionPaymentMethod.ID,
		PaymentType:              "recurring",
		Amount:                   t.price[0].Amount,
		CallBackURL:              t.merchant.CallbackURL,
		ReturnURL:                t.merchant.ReturnURL,
		CurrencyID:               t.price[0].CurrencyID,
		Status:                   constant.StatusSucceeded,
		BranchID:                 t.branch.ID,
		BillRefNO:                uuid.NewString(),
		CustomerID:               t.customer.ID,
		SplitBill:                constant.StatusBoolNO,
		MerchantID:               t.branch.MerchantID,
		WalletID:                 wallet.ID,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                          t.paymentIntent.ID,
			"third_party_payment_id":      t.paymentIntent.ThirdPartyPaymentID,
			"user_subscription_method_id": t.paymentIntent.UserSubscriptionMethodID,
			"payment_type":                t.paymentIntent.PaymentType,
			"amount":                      t.paymentIntent.Amount,
			"callback_url":                t.paymentIntent.CallBackURL,
			"return_url":                  t.paymentIntent.ReturnURL,
			"currency_id":                 t.paymentIntent.CurrencyID,
			"status":                      t.paymentIntent.Status,
			"branch_id":                   t.paymentIntent.BranchID,
			"bill_ref_no":                 t.paymentIntent.BillRefNO,
			"customer_id":                 t.paymentIntent.CustomerID,
			"merchant_id":                 t.paymentIntent.MerchantID,
			"split_bill":                  t.paymentIntent.SplitBill,
			"wallet_id":                   t.paymentIntent.WalletID,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create Payment Intent Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	return nil
}

func (t *UpgradeSubscription) theSystemShouldCancelTheUsersubscriptionForFirstPlan() error {
	InitTransaction := bdd.BindInitTransactDDMCallBack(t.paymentIntent.ID.String(), "telebirr.InitResult",
		"0", "Test successful")
	t.apiTest.Body = InitTransaction

	t.apiTest.URL = fmt.Sprintf("/v2/subscriptions/telebirrddm/callbacks/%v/init", t.paymentIntent.ID)
	t.apiTest.Method = http.MethodPost
	t.apiTest.SetHeader("Content-Type", "text/xml")

	// send the request
	t.apiTest.SendRequest()
	return nil
}

func (t *UpgradeSubscription) theUsersubscriptionForThirdPlanShouldBeACTIVE() error {
	if err := t.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	usersubold, err := t.PersistDB.Queries.GetUserSubscriptionByID(context.Background(), db.GetUserSubscriptionByIDParams{
		ID: t.userSubscription[0].ID,
	})
	if err != nil {
		return err
	}
	if usersubold.Status != db.SubscriptionStatus(constant.StatusCancelled) &&
		db.SubscriptionStatus(usersubold.CancelAtPeriodEnd.StatusBool) !=
			db.SubscriptionStatus(constant.StatusBoolYes) {
		return fmt.Errorf("the first subscription should be cancelled")
	}
	userSubNEw, err := t.Instance.PersistDB.Queries.GetUserSubscriptionByID(context.Background(),
		db.GetUserSubscriptionByIDParams{
			ID: t.userSubscription[1].ID,
		})
	if err != nil {
		return err
	}
	if userSubNEw.Status != db.SubscriptionStatus(constant.StatusActive) {
		return fmt.Errorf("user Subscription status mismatch: got %v, want %v",
			userSubNEw.Status, db.SubscriptionStatus(constant.StatusActive))
	}
	userSubMethod, err := t.Instance.PersistDB.GetusersubscriptionMethods(context.Background(),
		db.GetusersubscriptionMethodsParams{
			UserSubscriptionID: t.userSubscription[1].ID,
			Status:             db.SubscriptionStatusACTIVE,
		},
	)
	if err != nil {
		return err
	}
	if userSubMethod.Status != db.SubscriptionStatusACTIVE {
		return fmt.Errorf("user subscription status mismatch: got %v want:%v",
			userSubMethod.Status, db.SubscriptionStatusACTIVE)
	}
	usermandate, err := t.Instance.PersistDB.Queries.GetuserMandateByID(context.Background(), t.usermandate.ID)
	if err != nil {
		return err
	}
	if usermandate.Status != db.SubscriptionStatusACTIVE {
		return fmt.Errorf("user Mandate status mismatch: got %v want:%v", usermandate.Status, db.SubscriptionStatusACTIVE)
	}
	return nil
}

func (t *UpgradeSubscription) userNeedsToUpgradeToThirdPlan() error {
	t.userSubscription = append(t.userSubscription, dto.UserSubscription{
		ID:           uuid.New(),
		ThirdPartyID: uuid.NewString(),
		Price:        dto.Price{ID: t.price[2].ID},
		Customer:     dto.Customer{ID: t.customer.ID},
		Status:       constant.StatusProcessing,
	})
	err := t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":             t.userSubscription[1].ID,
			"customer_id":    t.userSubscription[1].Customer.ID,
			"price_id":       t.userSubscription[1].Price.ID,
			"status":         t.userSubscription[1].Status,
			"third_party_id": t.userSubscription[1].ThirdPartyID,
			"call_back_url":  t.merchant.CallbackURL,
			"return_url":     t.merchant.ReturnURL,
		},
	})

	if err != nil {
		er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		t.Instance.Logger.Named("Create User Subscription Mandate Test").Error(context.Background(),
			"unable to create user subscription", zap.Error(er))
		return err
	}
	t.userSubscriptionPaymentMethod = dto.UserSubscriptionPaymentMethod{
		ID:                 uuid.New(),
		UserSubscriptionID: t.userSubscription[1].ID,
		PaymentMethodID:    t.paymentMethod.ID,
		Status:             constant.StatusProcessing,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscription_payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                   t.userSubscriptionPaymentMethod.ID,
			"user_subscription_id": t.userSubscriptionPaymentMethod.UserSubscriptionID,
			"payment_method_id":    t.userSubscriptionPaymentMethod.PaymentMethodID,
			"status":               t.userSubscriptionPaymentMethod.Status,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	t.usermandate = dto.Mandate{
		ID:                       uuid.New(),
		PaymentMethodID:          t.userSubscriptionPaymentMethod.ID,
		Status:                   constant.StatusActive,
		PayerRefID:               uuid.New(),
		PaymentProviderMandateID: uuid.NewString(),
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_mandate",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                          t.usermandate.ID,
			"payment_method_id":           t.usermandate.PaymentMethodID,
			"status":                      t.usermandate.Status,
			"payer_ref_id":                t.usermandate.PayerRefID,
			"payment_provider_mandate_id": t.usermandate.PaymentProviderMandateID,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	wallet, err := t.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), t.merchant.ID)
	if err != nil {
		return err
	}
	t.paymentIntent = dto.CreatePaymentIntent{
		ID:                       uuid.New(),
		ThirdPartyPaymentID:      uuid.New().String(),
		UserSubscriptionMethodID: t.userSubscriptionPaymentMethod.ID,
		PaymentType:              constant.PaymentTypeRecurring,
		Amount:                   t.price[0].Amount,
		CallBackURL:              t.merchant.CallbackURL,
		ReturnURL:                t.merchant.ReturnURL,
		CurrencyID:               t.price[0].CurrencyID,
		Status:                   constant.StatusProcessing,
		BranchID:                 t.branch.ID,
		BillRefNO:                uuid.NewString(),
		CustomerID:               t.customer.ID,
		SplitBill:                constant.StatusBoolNO,
		MerchantID:               t.branch.MerchantID,
		WalletID:                 wallet.ID,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                          t.paymentIntent.ID,
			"third_party_payment_id":      t.paymentIntent.ThirdPartyPaymentID,
			"user_subscription_method_id": t.paymentIntent.UserSubscriptionMethodID,
			"payment_type":                t.paymentIntent.PaymentType,
			"amount":                      t.paymentIntent.Amount,
			"callback_url":                t.paymentIntent.CallBackURL,
			"return_url":                  t.paymentIntent.ReturnURL,
			"currency_id":                 t.paymentIntent.CurrencyID,
			"status":                      t.paymentIntent.Status,
			"branch_id":                   t.paymentIntent.BranchID,
			"bill_ref_no":                 t.paymentIntent.BillRefNO,
			"customer_id":                 t.paymentIntent.CustomerID,
			"split_bill":                  t.paymentIntent.SplitBill,
			"merchant_id":                 t.paymentIntent.MerchantID,
			"wallet_id":                   t.paymentIntent.WalletID,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create Payment Intent Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	return nil
}
func (t *UpgradeSubscription) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a company has the following subscription plans:$`,
		t.aCompanyHasTheFollowingSubscriptionPlans)
	ctx.Step(`^a user subscribes for first plan$`, t.aUserSubscribesForFirstPlan)
	ctx.Step(`^the System should cancel the user-subscription for first plan$`,
		t.theSystemShouldCancelTheUsersubscriptionForFirstPlan)
	ctx.Step(`^the user_subscription for third plan should be ACTIVE$`,
		t.theUsersubscriptionForThirdPlanShouldBeACTIVE)
	ctx.Step(`^user needs to upgrade to third plan$`, t.userNeedsToUpgradeToThirdPlan)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := t.Instance.PersistDB.TruncateTable(context.Background(), t.Instance.Logger,
			[]string{"user_mandate", "transactions", "call_backs", "payment_intents",
				"user_subscription_payment_methods", "user_subscriptions", "prices",
				"currencies",
				"products",
				"branches",
				"customers",
				"merchant_keys",
				"merchants",
				"wallets",
			})
		if err != nil {
			t.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
