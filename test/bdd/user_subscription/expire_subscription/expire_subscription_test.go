package expiresubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"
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

type expireUserSubscriptionTest struct {
	test.Instance
	apiTest          src.ApiTest
	pgxSeeder        seed.DB
	merchant         dto.Merchant
	branch           dto.Branch
	product          dto.Product
	price            []dto.Price
	customer         dto.Customer
	currency         dto.Currency
	userSubscription dto.UserSubscription
	uspm             dto.UserSubscriptionPaymentMethod
	paymentMethod    dto.PaymentMethod
	balance          decimal.Decimal
	config           db.AddConfigRow
	usermandate      dto.Mandate
	merchantKey      map[string]any
	token            string
}

func TestExpireUserSubscription(t *testing.T) {
	p := &expireUserSubscriptionTest{}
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
				"feature/expiration.feature",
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
func (e *expireUserSubscriptionTest) aCustomerHaveSubscriptionsOnProcess() error {
	e.userSubscription = dto.UserSubscription{
		ID:           uuid.New(),
		Price:        dto.Price{ID: e.price[0].ID},
		Customer:     dto.Customer{ID: e.customer.ID},
		Status:       constant.StatusProcessing,
		ThirdPartyID: uuid.NewString(),
	}
	err := e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":             e.userSubscription.ID,
			"customer_id":    e.userSubscription.Customer.ID,
			"price_id":       e.userSubscription.Price.ID,
			"status":         e.userSubscription.Status,
			"third_party_id": e.userSubscription.ThirdPartyID,
			"call_back_url":  e.merchant.CallbackURL,
			"return_url":     e.merchant.ReturnURL,
			"updated_at":     time.Now().Add(-34 * time.Minute),
		},
	})

	if err != nil {
		er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		e.Instance.Logger.Named("Create User Subscription Mandate Test").Error(context.Background(),
			"unable to create user subscription", zap.Error(er))
		return err
	}
	e.uspm = dto.UserSubscriptionPaymentMethod{
		ID:                 uuid.New(),
		UserSubscriptionID: e.userSubscription.ID,
		PaymentMethodID:    e.paymentMethod.ID,
		Status:             constant.StatusProcessing,
	}
	err = e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscription_payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                   e.uspm.ID,
			"user_subscription_id": e.uspm.UserSubscriptionID,
			"payment_method_id":    e.uspm.PaymentMethodID,
			"status":               e.uspm.Status,
		},
	})
	if err != nil {
		e.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	e.usermandate = dto.Mandate{
		ID:              uuid.New(),
		PaymentMethodID: e.uspm.ID,
		Status:          constant.StatusActive,
	}
	err = e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_mandate",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                e.usermandate.ID,
			"payment_method_id": e.usermandate.PaymentMethodID,
			"status":            e.usermandate.Status,
		},
	})
	if err != nil {
		e.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	return nil
}

func (e *expireUserSubscriptionTest) subscriptionStatusShouldBe(status string) error {
	us, err := e.Instance.PersistDB.GetUserSubscriptionByID(context.Background(), db.GetUserSubscriptionByIDParams{
		ThirdPartyID: "",
		ID:           e.userSubscription.ID,
	})
	if err != nil {
		return err
	}
	if us.Status != db.SubscriptionStatus(status) {
		return fmt.Errorf("subscription status should be: %v", status)
	}
	return nil
}

func (e *expireUserSubscriptionTest) theCustomerTrysToCreateANewSubscription() error {
	hash, err := utils.GenerateHash(uuid.NewString(), 8)
	if err != nil {
		return err
	}
	userSubscription := dto.CreateUserSubscription{
		ThirdPartyID: hash,
	}
	userSubscription.PriceID = e.userSubscription.Price.ID
	userSubscription.Customer = e.customer
	body, err := json.Marshal(&userSubscription)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "unable to marshal user subscription data")
		e.Instance.Logger.Error(context.Background(),
			"unable to marshal test user subscription data", zap.Error(er))
		return err
	}

	e.apiTest.Body = string(body)
	e.apiTest.Method = http.MethodPost
	e.apiTest.URL = "/v2/subscriptions"
	e.apiTest.SetHeader("Content-Type", "application/json")
	e.apiTest.SetHeader("Authorization", "Bearer "+e.token)
	e.apiTest.SendRequest()
	return nil
}

func (e *expireUserSubscriptionTest) theProductHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
	body, err := e.apiTest.ReadRows(plans, []src.Type{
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

	err = json.Unmarshal([]byte(body), &e.price)
	if err != nil {
		return err
	}
	//seed test merchant data
	e.merchant = dto.Merchant{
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

	err = e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           e.merchant,
	})
	if err != nil {
		e.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	if _, err := e.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  e.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	token, tokenID, err := e.Platform.Token.CreatePasetoToken(e.merchant.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}
	webHookSecret := e.Platform.Token.GenerateRandomKey()

	e.merchantKey = map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webHookSecret,
		"merchant_id":    e.merchant.ID,
		"status":         constant.StatusActive,
	}
	err = e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           e.merchantKey,
	})
	if err != nil {
		e.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	e.token = token

	wallet, err := e.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), e.merchant.ID)
	if err != nil {
		return err
	}

	acc, err := e.Platform.Acc.GetAccount(context.Background(), wallet.WalletID)
	if err != nil {
		return err
	}

	e.balance = acc.Data.Balance

	//seed test branch data
	e.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         e.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           e.branch,
	})
	if err != nil {
		e.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}
	//seed test product data
	e.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		BranchID:    e.branch.ID,
		Description: "Sewasew music stream",
		MerchantID:  e.merchant.ID,
	}
	err = e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":          e.product.ID,
			"name":        e.product.Name,
			"branch_id":   e.product.BranchID,
			"merchant_id": e.product.MerchantID,
			"description": "Sewasew music stream",
		},
	})
	if err != nil {
		e.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
		return err
	}

	//seed test currency data
	e.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  e.merchant.ID,
		FullName:    "abebe kebede",
		PhoneNumber: "251999999999",
		Email:       "abebe@gmail.com",
		Status:      constant.StatusActive,
	}
	err = e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &e.customer,
	})

	if err != nil {
		e.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))
		return err
	}

	//test currency data
	e.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           e.currency,
	})
	if err != nil {
		e.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	//add test  prices
	for i := range e.price {
		e.price[i].CurrencyID = e.currency.ID
		e.price[i].ProductID = e.product.ID
		e.price[i].ID = uuid.New()
		e.price[i].GracePeriod = "1 day 2 hour"
		e.price[i].SurchargeMerchant = constant.StatusBoolNO
		err = e.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                       e.price[i].ID,
				"name":                     e.price[i].Name,
				"product_id":               e.price[i].ProductID,
				"currency_id":              e.price[i].CurrencyID,
				"description":              e.price[i].Description,
				"amount":                   e.price[i].Amount,
				"expiration":               e.price[i].Expiration,
				"frequency":                e.price[i].Frequency,
				"recurring_cycle":          e.price[i].RecurringCycle,
				"frequency_interval":       1,
				"grace_period":             e.price[i].GracePeriod,
				"immediate_cancel_require": e.price[i].ImmediateCancelRequire,
				"surcharge_merchant":       e.price[i].SurchargeMerchant,
			},
		})
		if err != nil {
			e.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test prices", zap.Error(err))
			return err
		}
	}
	//test currency data
	e.paymentMethod = dto.PaymentMethod{
		ID:    uuid.New(),
		Label: "telebirrWallet",
		Name:  constant.Telebirr,
		Logo:  "tele",
		// Status: dto.StatusBoolYES,
	}
	err = e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    e.paymentMethod.ID,
			"label": e.paymentMethod.Label,
			"name":  e.paymentMethod.Name,
			"logo":  e.paymentMethod.Logo,
		},
	})
	if err != nil {
		e.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}

	if e.config, err = e.PersistDB.AddConfig(context.Background(), db.AddConfigParams{
		MinPayout:  decimal.NewFromInt(10),
		MaxPayout:  decimal.NewFromInt(1000000),
		Tax:        decimal.NewFromInt(10),
		Vat:        decimal.NewFromInt(10),
		ServiceFee: decimal.NewFromInt(5),
	}); err != nil {
		return err
	}

	return nil
}

func (e *expireUserSubscriptionTest) theTimeToProcessIsTimedOutTheSubscriptionSouldExpire() error {
	e.Module.UserSubscription.ExpireSubscription(context.Background())
	return nil
}

func (e *expireUserSubscriptionTest) thereMustBeErrorWithMessage(errMsg string) error {
	if err := e.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}
	return e.apiTest.AssertStringValueOnPathInResponse("error.message", errMsg)
}

func (e *expireUserSubscriptionTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a customer have subscriptions on process$`,
		e.aCustomerHaveSubscriptionsOnProcess)
	ctx.Step(`^subscription status should be "([^"]*)"$`,
		e.subscriptionStatusShouldBe)
	ctx.Step(`^the customer trys to create a new subscription$`,
		e.theCustomerTrysToCreateANewSubscription)
	ctx.Step(`^the product has the following subscription plans:$`,
		e.theProductHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the time to process is timed out the subscription could expire$`,
		e.theTimeToProcessIsTimedOutTheSubscriptionSouldExpire)
	ctx.Step(`^there must be error with message "([^"]*)"$`,
		e.thereMustBeErrorWithMessage)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := e.Instance.PersistDB.TruncateTable(context.Background(), e.Instance.Logger,
			[]string{"user_mandate", "payment_intents", "user_subscription_payment_methods",
				"user_subscriptions", "prices", "currencies", "products", "branches", "customers", "merchants", "wallets"})
		if err != nil {
			e.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		e.price = []dto.Price{}

		return ctx, nil
	})
}
