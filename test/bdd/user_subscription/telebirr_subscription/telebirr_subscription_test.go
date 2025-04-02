package createmandate

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"paymentgateway/test/bdd"
	"testing"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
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
	paymentIntent                 dto.CreatePaymentIntent
	userSubscriptionPaymentMethod dto.UserSubscriptionPaymentMethod
	balance                       decimal.Decimal
	config                        db.AddConfigRow
	user                          map[string]any
	acc                           string
}

func TestCreateSubscription(t *testing.T) {
	p := &TelebirrSubscription{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		}}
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
				"feature/telebirr_subscription.feature",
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
func (t *TelebirrSubscription) iAmLoggedInAsAMerchantUser() error {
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
	return err
}

func (t *TelebirrSubscription) iHaveThePermission(perm string) error {
	user, ok := t.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := t.merchant.ID.String()
	_, err := t.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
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
	_, err = t.PersistDB.Queries.CreateAccounts(context.Background(), db.CreateAccountsParams{
		MerchantID:              t.merchant.ID,
		AssetAccountID:          "10001",
		LiabilityAccountID:      "20001",
		EquityAccountID:         "30001",
		RevenueAccountID:        "40001",
		ExpenseAccountID:        "50001",
		BankAccounts:            "10000023256",
		BankIn:                  "10000456477",
		BankOut:                 "10000w2345678",
		ReceivableAccount:       "100000647889",
		VatAccount:              "2000000145657",
		RetainedEarningsAccount: "4000036478",
		MerchantRevenue:         "400002354676",
		ReimbursementAccount:    "500000243545",
		GiftAccount:             "500002345678",
		OperationalCostAccount:  "500003245678",
		PgPayable:               "204567895678",
	})
	if err != nil {
		return err
	}

	wallet, err := t.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), t.merchant.ID)
	if err != nil {
		return err
	}

	acc, err := t.Platform.Acc.GetAccount(context.Background(), wallet.WalletID)
	if err != nil {
		return err
	}

	t.balance = acc.Data.Balance

	//seed test branch data
	t.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         t.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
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
			"branch_id":   t.product.BranchID,
			"merchant_id": t.product.MerchantID,
			"description": "Sewasew music stream",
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
		PhoneNumber: "0999999999",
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
		t.price[i].GracePeriod = "1 day 2 hour"
		t.price[i].SurchargeMerchant = constant.StatusBoolNO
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
				"grace_period":             t.price[i].GracePeriod,
				"immediate_cancel_require": t.price[i].ImmediateCancelRequire,
				"surcharge_merchant":       t.price[i].SurchargeMerchant,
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
		ID:    uuid.New(),
		Label: "telebirrWallet",
		Name:  constant.Telebirr,
		Logo:  "tele",
		// Status: dto.StatusBoolYES,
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

	if t.config, err = t.PersistDB.AddConfig(context.Background(), db.AddConfigParams{
		MinPayout:  decimal.NewFromInt(10),
		MaxPayout:  decimal.NewFromInt(1000000),
		Tax:        decimal.NewFromInt(10),
		Vat:        decimal.NewFromInt(10),
		ServiceFee: decimal.NewFromInt(5),
	}); err != nil {
		return err
	}

	return t.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: t.merchant.ID.String(),
		DomainID:   t.State.AuthDomains.Merchant.ID,
	})
}

func (t *TelebirrSubscription) userinitiateSubscriptionSuccessfully() error {
	t.userSubscription = dto.UserSubscription{
		ID:           uuid.New(),
		Price:        dto.Price{ID: t.price[0].ID},
		Customer:     dto.Customer{ID: t.customer.ID},
		Status:       constant.StatusPending,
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
	return nil
}
func (t *TelebirrSubscription) theUserChoosesToPayWithTelebirr() error {
	checkout := dto.CheckoutSubscription{
		PaymentMethod:   t.paymentMethod.ID,
		PaymentPlatform: dto.PaymentPlatformWEB,
	}
	body, err := json.Marshal(checkout)
	if err != nil {
		t.Instance.Logger.Error(context.Background(), "Error marshalling checkout")
		return errors.ErrTelebirrError.Wrap(err, "Error marshalling checkout request")
	}
	t.apiTest.Body = string(body)

	t.apiTest.URL = fmt.Sprintf("/v2/checkout/subscriptions/%v/checkout", t.userSubscription.ID)
	t.apiTest.Method = http.MethodPost
	t.apiTest.SetHeader("Content-Type", "application/json")

	// send the request
	t.apiTest.SendRequest()
	return nil
}

func (t *TelebirrSubscription) theUserShouldCompleteTheMandateCorrectlyAndTheMandateStatusShouldBeProcessing() error {
	if err := t.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}
	userSub, err := t.Instance.PersistDB.Queries.GetUserSubscriptionByID(context.Background(),
		db.GetUserSubscriptionByIDParams{
			ID: t.userSubscription.ID,
		})
	if err != nil {
		return err
	}
	if userSub.Status != db.SubscriptionStatus(constant.StatusProcessing) {
		return fmt.Errorf("user Subscription status mismatch: got %v, want %v",
			userSub.Status, db.SubscriptionStatus(constant.StatusProcessing))
	}
	userSubMethod, err := t.Instance.PersistDB.GetusersubscriptionMethods(context.Background(),
		db.GetusersubscriptionMethodsParams{
			UserSubscriptionID: t.userSubscription.ID,
			Status:             db.SubscriptionStatusPROCESSING,
		},
	)
	if err != nil {
		return err
	}
	if userSubMethod.Status != db.SubscriptionStatusPROCESSING {
		return fmt.Errorf("user subscription status mismatch: got %v want:%v",
			userSubMethod.Status, db.SubscriptionStatusPROCESSING)
	}
	return nil
}

func (t *TelebirrSubscription) theUserSubscriptionStatusShouldBePending() error {
	return nil
}

func (t *TelebirrSubscription) callBacknotificationIsSentFromTelebirr() error {
	createDDMRes := bdd.BindCreateDDMCallBack(t.usermandate.ID.String(),
		"telebirr.DDMResult", "0", "Test successful")
	t.apiTest.Body = createDDMRes

	t.apiTest.URL = fmt.Sprintf("/v2/subscriptions/telebirrddm/callbacks/%v/create", t.usermandate.ID)
	t.apiTest.Method = http.MethodPost
	t.apiTest.SetHeader("Content-Type", "text/xml")

	// send the request
	t.apiTest.SendRequest()
	return nil
}

func (t *TelebirrSubscription) initTransactionCallBacknotificationIsSentSuccessfully() error {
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

func (t *TelebirrSubscription) theMandateAndUsersubscriptionpaymentmethodStatusShouldBeActive() error {
	return t.apiTest.AssertStatusCode(http.StatusOK)
}

func (t *TelebirrSubscription) thePaymentIntentStatusShouldBeSucceeded() error {
	userSub, err := t.Instance.PersistDB.Queries.GetUserSubscriptionByID(context.Background(),
		db.GetUserSubscriptionByIDParams{
			ID: t.userSubscription.ID,
		})
	if err != nil {
		return err
	}
	if userSub.Status != db.SubscriptionStatus(constant.StatusActive) {
		return fmt.Errorf("user Subscription status mismatch: got %v, want %v",
			userSub.Status, db.SubscriptionStatus(constant.StatusActive))
	}
	userSubMethod, err := t.Instance.PersistDB.GetusersubscriptionMethods(context.Background(),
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
	usermandate, err := t.Instance.PersistDB.Queries.GetuserMandateByID(context.Background(), t.usermandate.ID)
	if err != nil {
		return err
	}
	if usermandate.Status != db.SubscriptionStatusACTIVE {
		return fmt.Errorf("user Mandate status mismatch: got %v want:%v", usermandate.Status, db.SubscriptionStatusACTIVE)
	}

	wallet, err := t.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), t.merchant.ID)
	if err != nil {
		return err
	}
	acc, err := t.Platform.Acc.GetAccount(context.Background(), wallet.WalletID)
	if err != nil {
		return err
	}

	if !acc.Data.Balance.Equal(t.balance.Add(t.paymentIntent.Amount.Sub(
		t.paymentIntent.Amount.Mul(t.config.ServiceFee.Div(decimal.NewFromInt(100)))))) {
		return fmt.Errorf(
			"merchant account balance mismatch want %v, got %v",
			t.balance.Add(t.paymentIntent.Amount.Sub(
				t.userSubscription.Price.Amount.Mul(t.config.ServiceFee.Div(decimal.NewFromInt(100))))), acc.Data.Balance,
		)
	}

	return nil
}

func (t *TelebirrSubscription) theUserCreatesMandateWithTelebirrSuccessfully() error {
	t.userSubscription = dto.UserSubscription{
		ID:           uuid.New(),
		Price:        dto.Price{ID: t.price[0].ID},
		Customer:     dto.Customer{ID: t.customer.ID},
		Status:       constant.StatusProcessing,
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
		ID:              uuid.New(),
		PaymentMethodID: t.userSubscriptionPaymentMethod.ID,
		Status:          constant.StatusProcessing,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_mandate",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                t.usermandate.ID,
			"payment_method_id": t.usermandate.PaymentMethodID,
			"status":            t.usermandate.Status,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	return nil
}

func (t *TelebirrSubscription) theUserSubscriptionStatusShouldBeActive() error {
	return nil
}

func (t *TelebirrSubscription) theUsersubscriptionStatusShouldBeProcessing() error {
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
	if userSub.Status != db.SubscriptionStatus(constant.StatusProcessing) {
		return fmt.Errorf("user Subscription status mismatch: got %v, want %v",
			userSub.Status, db.SubscriptionStatus(constant.StatusProcessing))
	}
	userSubMethod, err := t.Instance.PersistDB.GetusersubscriptionMethods(context.Background(),
		db.GetusersubscriptionMethodsParams{
			UserSubscriptionID: t.userSubscription.ID,
			Status:             db.SubscriptionStatusPROCESSING,
		},
	)
	if err != nil {
		return err
	}
	if userSubMethod.Status != db.SubscriptionStatusPROCESSING {
		return fmt.Errorf("user subscription status mismatch: got %v want:%v",
			userSubMethod.Status, db.SubscriptionStatusPROCESSING)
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

func (t *TelebirrSubscription,
) userChoosesToPayWithTelebirrAndCompletesCreatingTheMandateAndFirstPaymentIsInitiated() error {
	t.userSubscription = dto.UserSubscription{
		ID:           uuid.New(),
		ThirdPartyID: uuid.NewString(),
		Price: dto.Price{
			ID:                t.price[0].ID,
			Amount:            t.price[0].Amount,
			SurchargeMerchant: t.price[0].SurchargeMerchant,
		},
		Customer: dto.Customer{ID: t.customer.ID},
		Status:   constant.StatusProcessing,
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
		ID:              uuid.New(),
		PaymentMethodID: t.userSubscriptionPaymentMethod.ID,
		Status:          constant.StatusActive,
		PayerRefID:      uuid.New(),
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_mandate",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                t.usermandate.ID,
			"payment_method_id": t.usermandate.PaymentMethodID,
			"status":            t.usermandate.Status,
			"payer_ref_id":      t.usermandate.PayerRefID,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}

	surCharge := decimal.Zero
	if t.userSubscription.Price.SurchargeMerchant == constant.StatusBoolNO {
		surCharge = t.userSubscription.Price.Amount.Mul(t.config.ServiceFee.Div(decimal.NewFromInt(100)))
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
		Amount:                   t.price[0].Amount.Add(surCharge),
		CallBackURL:              t.merchant.CallbackURL,
		ReturnURL:                t.merchant.ReturnURL,
		CurrencyID:               t.price[0].CurrencyID,
		Status:                   constant.StatusProcessing,
		BranchID:                 t.branch.ID,
		BillRefNO:                uuid.NewString(),
		CustomerID:               t.customer.ID,
		SplitBill:                constant.StatusBoolNO,
		MerchantID:               t.branch.MerchantID,
		ConfigVersion:            t.config.Version,
		ProviderCut:              decimal.NewFromInt(t.State.TelebirrConfig.RecurringCut),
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
			"config_version":              t.paymentIntent.ConfigVersion,
			"provider_cut":                t.paymentIntent.ProviderCut,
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
func (t *TelebirrSubscription) dDMQueryCallBacknotificationIsSentSuccessfully() error {
	t.usermandate.PaymentProviderMandateID = uuid.NewString()
	QueryDDmCallback := bdd.BindQueryDDMCallBack(t.usermandate.ID.String(),
		"telebirr.DDMResult", "0", "Test successful", "sewasew_multimedia", t.usermandate.PayerRefID.String(),
		t.usermandate.PaymentProviderMandateID)
	t.apiTest.Body = QueryDDmCallback

	t.apiTest.URL = fmt.Sprintf("/v2/subscriptions/telebirrddm/callbacks/%v/query", t.usermandate.ID)
	t.apiTest.Method = http.MethodPost
	t.apiTest.SetHeader("Content-Type", "text/xml")

	// send the request
	t.apiTest.SendRequest()
	return nil
}
func (t *TelebirrSubscription) theUserMandatesPaymentProviderthirdpartyidStatusShouldNotBeNill() error {
	if err := t.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	usermandate, err := t.Instance.PersistDB.Queries.GetuserMandateByID(context.Background(), t.usermandate.ID)
	if err != nil {
		return err
	}
	if usermandate.PaymentProviderMandateID.String != t.usermandate.PaymentProviderMandateID {
		return fmt.Errorf("user Mandate PaymentProviderMandateID mismatch: got %v want:%v",
			usermandate.PaymentProviderMandateID, t.usermandate.PaymentProviderMandateID)
	}
	return nil
}
func (t *TelebirrSubscription) theMerchantWalletShouldIncrementByTheAmountPaid() error {
	t.apiTest.URL = "/v2/merchants/" + t.merchant.ID.String() + "/accounts"
	t.apiTest.SetHeader("Content-Type", "application/json")
	t.apiTest.SetHeader("Authorization", "Bearer "+t.acc)
	t.apiTest.Method = http.MethodGet
	t.apiTest.SendRequest()
	// send the request
	t.apiTest.SendRequest()
	if err := t.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	res := dto.AccountDetail{}
	if err := t.apiTest.UnmarshalResponseBodyPath("data", &res); err != nil {
		return err
	}
	amount := t.price[0].Amount.Add(t.price[0].Amount.Mul(t.config.ServiceFee.Div(decimal.NewFromInt(100))))
	expectedBalance := decimal.NewFromInt(1000).Add(amount.Sub(amount.
		Mul(t.config.ServiceFee.Div(decimal.NewFromInt(100)))))
	fmt.Printf("opening balance:%v", res.OpeningBalance)
	fmt.Printf("normal balance:%v", res.NormalBalance)
	if !res.Balance.Equal(expectedBalance) {
		return fmt.Errorf("merchant wallet balance mismatch: got %v want:%v", res.Balance, expectedBalance)
	}
	return nil
}
func (t *TelebirrSubscription) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^userinitiateSubscriptionSuccessfully$`,
		t.userinitiateSubscriptionSuccessfully)
	ctx.Step(`^a company has the following subscription plans:$`,
		t.aCompanyHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the user chooses to pay with Telebirr$`,
		t.theUserChoosesToPayWithTelebirr)
	ctx.Step(`^the user should complete the mandate correctly and the mandate status should be processing$`,
		t.theUserShouldCompleteTheMandateCorrectlyAndTheMandateStatusShouldBeProcessing)
	ctx.Step(`^the user subscription status should be pending$`,
		t.theUserSubscriptionStatusShouldBePending)
	ctx.Step(`^callBacknotification is sent from Telebirr$`,
		t.callBacknotificationIsSentFromTelebirr)
	ctx.Step(`^Init transaction callBacknotification is sent successfully$`,
		t.initTransactionCallBacknotificationIsSentSuccessfully)
	ctx.Step(`^the mandate and usersubscriptionpaymentmethod status should be Active$`,
		t.theMandateAndUsersubscriptionpaymentmethodStatusShouldBeActive)
	ctx.Step(`^the paymentIntent status should be succeeded$`,
		t.thePaymentIntentStatusShouldBeSucceeded)
	ctx.Step(`^the merchant wallet should increment by the amount paid$`,
		t.theMerchantWalletShouldIncrementByTheAmountPaid)
	ctx.Step(`^the user creates mandate with telebirr successfully$`,
		t.theUserCreatesMandateWithTelebirrSuccessfully)
	ctx.Step(`^the UserSubscription status should be Active$`,
		t.theUserSubscriptionStatusShouldBeActive)
	ctx.Step(`^the usersubscription status should be processing$`,
		t.theUsersubscriptionStatusShouldBeProcessing)
	ctx.Step(`^user chooses to pay with Telebirr and completes creating the mandate and first payment is initiated$`,
		t.userChoosesToPayWithTelebirrAndCompletesCreatingTheMandateAndFirstPaymentIsInitiated)
	ctx.Step(`^DDM Query callBacknotification is sent successfully$`,
		t.dDMQueryCallBacknotificationIsSentSuccessfully)
	ctx.Step(`^the User Mandates paymentProvider-third-party-id status should not be nill$`,
		t.theUserMandatesPaymentProviderthirdpartyidStatusShouldNotBeNill)
	ctx.Step(`^I am logged in as a merchant user$`, t.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, t.iHaveThePermission)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := t.Instance.PersistDB.TruncateTable(context.Background(), t.Instance.Logger,
			[]string{"user_mandate", "transactions", "call_backs", "payment_intents",
				"user_subscription_payment_methods", "user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants", "wallets", "configs", "users", "wallets"})
		if err != nil {
			t.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
