package cancelsubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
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

type TelebirrSubscription struct {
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
	user                          map[string]any
	acc                           string
}

func TestCancelSubscription(t *testing.T) {
	p := &TelebirrSubscription{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("create-user-subscription-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "create user subscription test",
		&src.TestOptions{
			Paths: []string{
				"feature/cancel_subscription.feature",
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
func (t *TelebirrSubscription) aCompanyHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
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
		PhoneNumber: "251912121212",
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
				"frequency_interval":       1,
				"recurring_cycle":          t.price[i].RecurringCycle,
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
func (t *TelebirrSubscription) aUserSubscribesWithThirdpartyidOf(arg1 string) error {
	t.userSubscription = dto.UserSubscription{
		ID:    uuid.New(),
		Price: dto.Price{ID: t.price[0].ID},
		Customer: dto.Customer{
			ID: t.customer.ID,
		},
		Status:       constant.StatusActive,
		ThirdPartyID: arg1,
	}

	err := t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":             t.userSubscription.ID,
			"customer_id":    t.userSubscription.Customer.ID,
			"price_id":       t.userSubscription.Price.ID,
			"status":         t.userSubscription.Status,
			"third_party_id": t.userSubscription.ThirdPartyID,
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
		UserSubscriptionID: t.userSubscription.ID,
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
		PaymentProviderMandateID: uuid.NewString(),
	}

	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_mandate",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                          t.usermandate.ID,
			"payment_method_id":           t.usermandate.PaymentMethodID,
			"status":                      t.usermandate.Status,
			"payment_provider_mandate_id": t.usermandate.PaymentProviderMandateID,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))

		return err
	}

	return nil
}

func (t *TelebirrSubscription) theSystemShouldSendCancelRequestToTelebirrorServer() error {
	return t.apiTest.AssertStatusCode(http.StatusOK)
}
func (t *TelebirrSubscription) theUserSubscriptionAndSubscriptionMethodStatusShouldBeStatusCanceled() error {
	userSub, err := t.PersistDB.GetUserSubscriptionByID(context.Background(),
		db.GetUserSubscriptionByIDParams{
			ID: t.userSubscription.ID,
		})
	if err != nil {
		return err
	}

	if userSub.CancellationDetail.Bytes == nil {
		return fmt.Errorf("feedback and reason cannot be empty")
	}

	if userSub.CancelAtPeriodEnd.StatusBool != db.StatusBool(constant.StatusBoolYes) {
		return fmt.Errorf("user Subscription status mismatch: got %v, want %v",
			userSub.Status, db.SubscriptionStatus(constant.StatusCancelled))
	}

	userSubMethod, err := t.PersistDB.GetusersubscriptionMethods(context.Background(),
		db.GetusersubscriptionMethodsParams{
			UserSubscriptionID: t.userSubscription.ID,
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

	usermandate, err := t.PersistDB.GetuserMandateByID(context.Background(), t.usermandate.ID)
	if err != nil {
		return err
	}

	if usermandate.Status != db.SubscriptionStatusACTIVE {
		return fmt.Errorf("user Mandate status mismatch: got %v want:%v", usermandate.Status, db.SubscriptionStatusACTIVE)
	}

	return nil
}
func (t *TelebirrSubscription) iAmLoggedInAsACustomerUser() error {
	err := t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           t.user,
	})
	if err != nil {
		return err
	}

	user, ok := t.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	t.acc, err = sso.GetAccessTokenFor(user, &t.Platform.SSO)
	if err != nil {
		return err
	}

	_, err = t.Module.Auth.HandleSession(context.Background(), user, dto.ClientInfo{
		DeviceFingerprint: "test-device-fingerprint",
	})

	return err
}
func (t *TelebirrSubscription) userNeedsToCancelHisSubscriptionWithUserDomain() error {
	req := dto.CancelUserSubscriptions{
		Remark:             "Cancel my subscription for telebirr",
		IDType:             constant.IDTypeThirdPartyID,
		FeedBack:           "your service is expensive",
		CancellationReason: "I am tired",
	}

	body, err := json.Marshal(req)
	if err != nil {
		return err
	}

	t.apiTest.Body = string(body)
	t.apiTest.URL = fmt.Sprintf("/api/v2/subscriptions/%v/cancel",
		t.userSubscription.ThirdPartyID)
	t.apiTest.Method = http.MethodPatch
	t.apiTest.SetHeader("Content-Type", "application/json")
	t.apiTest.SetHeader("Authorization", "Bearer "+t.acc)
	t.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")

	// send the request
	t.apiTest.SendRequest()

	return nil
}
func (t *TelebirrSubscription) userNeedsToCancelHisSubscription() error {
	req := dto.CancelUserSubscriptions{
		Remark:             "Cancel my subscription for telebirr",
		IDType:             constant.IDTypeThirdPartyID,
		FeedBack:           "your service is expensive",
		CancellationReason: "I am tired",
	}

	body, err := json.Marshal(req)
	if err != nil {
		return err
	}

	t.apiTest.Body = string(body)
	t.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%v/subscriptions/%v/cancel",
		t.merchant.ID, t.userSubscription.ThirdPartyID)
	t.apiTest.Method = http.MethodPatch
	t.apiTest.SetHeader("Content-Type", "application/json")

	// send the request
	t.apiTest.SendRequest()

	return nil
}
func (t *TelebirrSubscription) aUserSendsCancelRequestToHisSubscriptionSuccessfully() error {
	t.userSubscription = dto.UserSubscription{
		ID:           uuid.New(),
		Price:        dto.Price{ID: t.price[0].ID},
		Customer:     dto.Customer{ID: t.customer.ID},
		Status:       constant.StatusCancelled,
		ThirdPartyID: uuid.NewString(),
	}

	err := t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":             t.userSubscription.ID,
			"customer_id":    t.userSubscription.Customer.ID,
			"price_id":       t.userSubscription.Price.ID,
			"status":         t.userSubscription.Status,
			"third_party_id": t.userSubscription.ThirdPartyID,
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
		UserSubscriptionID: t.userSubscription.ID,
		PaymentMethodID:    t.paymentMethod.ID,
		Status:             constant.StatusCancelled,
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
		PaymentProviderMandateID: uuid.NewString(),
	}

	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_mandate",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                          t.usermandate.ID,
			"payment_method_id":           t.usermandate.PaymentMethodID,
			"status":                      t.usermandate.Status,
			"payment_provider_mandate_id": t.usermandate.PaymentProviderMandateID,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))

		return err
	}

	return nil
}

func (t *TelebirrSubscription) cancelSabscriptionCallBacknotificationIsSentWith(statusCode string) error {
	createDDMRes := bdd.BindCreateDDMCallBack(t.userSubscriptionPaymentMethod.ID.String(),
		"telebirr.DDMResult", statusCode, "Test successful")
	t.apiTest.Body = createDDMRes
	t.apiTest.URL = fmt.Sprintf("/api/v2/providers/subscriptions/telebirrddm/callbacks/%v/cancel", t.userSubscription.ID)
	t.apiTest.Method = http.MethodPost
	t.apiTest.SetHeader("Content-Type", "application/json")

	// send the requestvalidUsers []sso.MockTable
	t.apiTest.SendRequest()

	return nil
}

//nolint:all
func (t *TelebirrSubscription) theUserSubscriptionAndSubscriptionPaymentMethodStatusShouldBeCanceledAndMandateStatusWouldBe(mandateStatus string) error {
	if err := t.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	userSub, err := t.Instance.PersistDB.Queries.GetUserSubscriptionByID(context.Background(),
		db.GetUserSubscriptionByIDParams{
			ID: t.userSubscription.ID,
		})
	if err != nil {
		return err
	}
	if userSub.Status != db.SubscriptionStatus(constant.StatusCancelled) {
		return fmt.Errorf("user Subscription status mismatch: got %v, want %v",
			userSub.Status, db.SubscriptionStatus(constant.StatusCancelled))
	}
	userSubMethod, err := t.Instance.PersistDB.GetusersubscriptionMethods(context.Background(),
		db.GetusersubscriptionMethodsParams{
			UserSubscriptionID: t.userSubscription.ID,
			Status:             db.SubscriptionStatusCANCELED,
		},
	)
	if err != nil {
		return err
	}
	if userSubMethod.Status != db.SubscriptionStatusCANCELED {
		return fmt.Errorf("user subscription status mismatch: got %v want:%v",
			userSubMethod.Status, db.SubscriptionStatusCANCELED)
	}
	usermandate, err := t.Instance.PersistDB.Queries.GetuserMandateByID(context.Background(), t.usermandate.ID)
	if err != nil {
		return err
	}
	if mandateStatus == "CANCELED" {
		if usermandate.Status != db.SubscriptionStatusCANCELED {
			return fmt.Errorf("user Mandate status mismatch: got %v want:%v", usermandate.Status, db.SubscriptionStatusCANCELED)
		}
	} else {
		if usermandate.Status != db.SubscriptionStatusACTIVE {
			return fmt.Errorf("user Mandate status mismatch: got %v want:%v", usermandate.Status, db.SubscriptionStatusACTIVE)
		}
	}

	return nil
}
func (t *TelebirrSubscription) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a company has the following subscription plans:$`, t.aCompanyHasTheFollowingSubscriptionPlans)
	ctx.Step(`^a user subscribes with third-party_id of "([^"]*)"$`, t.aUserSubscribesWithThirdpartyidOf)
	ctx.Step(`^the System should send cancel request to paymentProvider server$`,
		t.theSystemShouldSendCancelRequestToTelebirrorServer)
	ctx.Step(`^user needs to cancel his subscription$`, t.userNeedsToCancelHisSubscription)
	ctx.Step(`^I am logged in as a customer user$`, t.iAmLoggedInAsACustomerUser)
	ctx.Step(`^user needs to cancel his subscription with user domain$`,
		t.userNeedsToCancelHisSubscriptionWithUserDomain)
	ctx.Step(`^the user subscription and subscription method status should be status canceled$`,
		t.theUserSubscriptionAndSubscriptionMethodStatusShouldBeStatusCanceled)
	ctx.Step(`^a user sends cancel request to his subscription successfully$`,
		t.aUserSendsCancelRequestToHisSubscriptionSuccessfully)
	ctx.Step(`^cancel Sabscription callBacknotification is sent with "([^"]*)"$`,
		t.cancelSabscriptionCallBacknotificationIsSentWith)
	//nolint:lll
	ctx.Step(`^the UserSubscription and subscriptionPaymentMethod status should be canceled and mandate status would be "([^"]*)"$`,
		t.theUserSubscriptionAndSubscriptionPaymentMethodStatusShouldBeCanceledAndMandateStatusWouldBe)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := t.PersistDB.TruncateTable(context.Background(), t.Logger,
			[]string{"user_mandate", "transactions", "payment_intents", "user_subscription_payment_methods",
				"user_subscriptions", "prices", "currencies", "products", "branches", "customers", "merchants", "wallets"})
		if err != nil {
			t.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
