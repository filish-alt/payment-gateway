package airtime

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"
	"paymentgateway/test"
	"paymentgateway/test/bdd"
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

type TestAirtimeSubscription struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	merchant      dto.Merchant
	branch        dto.Branch
	product       dto.Product
	price         []dto.Price
	currency      dto.Currency
	paymentMethod dto.PaymentMethod
	balance       decimal.Decimal
	config        db.AddConfigRow
	merchantKey   map[string]any
}

func TestCreateAirtimeSubscription(t *testing.T) {
	p := &TestAirtimeSubscription{}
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
				"feature/airtime.feature",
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
func (t *TestAirtimeSubscription) aCompanyHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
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

	_, tokenID, err := t.Platform.Token.CreatePasetoToken(t.merchant.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}
	webHookSecret := t.Platform.Token.GenerateRandomKey()

	t.merchantKey = map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webHookSecret,
		"merchant_id":    t.merchant.ID,
		"status":         constant.StatusActive,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           t.merchantKey,
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant key", zap.Error(err))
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

	//seed test branch dataarg1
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
		if i == 0 {
			t.price[i].ServiceID = "0011002000001100"
		}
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
				"service_id":               t.price[i].ServiceID,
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
		ID:     uuid.New(),
		Label:  "airtime",
		Name:   constant.Airtime,
		Logo:   "tele",
		Status: constant.StatusActive,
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
	return nil
}

func (t *TestAirtimeSubscription) mASentsSubscriptionDataSync() error {
	t.apiTest.Body = string(bdd.DataSync)

	t.apiTest.URL = "/v2/airtime/confirm"
	t.apiTest.Method = http.MethodPost
	t.apiTest.SetHeader("Content-Type", "text/xml")

	// send the request
	t.apiTest.SendRequest()
	return nil
}

func (t *TestAirtimeSubscription) paymentIntentStatusShouldBeSucceeded() error {
	cus, err := t.Instance.PersistDB.GetCustomerByPhoneNum(context.Background(), db.GetCustomerByPhoneNumParams{
		PhoneNumber: "251915297421",
		MerchantID:  t.merchant.ID,
	})
	if err != nil {
		return err
	}
	us, err := t.Instance.PersistDB.GetUserSubscriptionByToCancelled(context.Background(),
		db.GetUserSubscriptionByToCancelledParams{
			CustomerID: cus.ID,
			PriceID:    t.price[0].ID,
		})
	if err != nil {

		return err
	}
	if us.Status != db.SubscriptionStatusACTIVE {
		return fmt.Errorf("user subscription status should be active")
	}
	_, err = t.Instance.PersistDB.GetusersubscriptionMethods(context.Background(),
		db.GetusersubscriptionMethodsParams{
			UserSubscriptionID: us.ID,
			Status:             db.SubscriptionStatusACTIVE,
		})
	if err != nil {
		return err
	}
	return nil
}
func (t *TestAirtimeSubscription) cronInitiateAirtimeFirstTimeSubscriptionWithStatusPending() error {
	t.Instance.Module.UserSubscription.AirtimeRecurringFirstPayment(context.Background())
	return nil
}
func (t *TestAirtimeSubscription) theUserSubscriptionStatusCouldBeACTIVE() error {
	return t.apiTest.AssertStatusCode(http.StatusOK)
}
func (t *TestAirtimeSubscription) mASentsSubscriptionDataSyncAndTheUserSubscriptionFailed() error {
	cus, err := t.PersistDB.Queries.CreateCustomer(context.Background(), db.CreateCustomerParams{
		MerchantID:  t.merchant.ID,
		PhoneNumber: "251915297421",
		FullName:    sql.StringOrNull("Tesfa"),
		Email:       sql.StringOrNull("tesfa@gmail.com"),
	})
	if err != nil {
		return err
	}
	us, err := t.PersistDB.CreateUserSubscription(context.Background(),
		db.CreateUserSubscriptionParams{
			CustomerID:   cus.ID,
			PriceID:      t.price[0].ID,
			ThirdPartyID: uuid.NewString(),
			CallBackUrl:  t.merchant.CallbackURL,
			ReturnUrl:    t.merchant.ReturnURL,
			Extra:        utils.MapJSONOrNull(nil),
		})
	if err != nil {
		return err
	}
	_, err = t.PersistDB.Queries.CreateUserSubscriptionMethods(context.Background(),
		db.CreateUserSubscriptionMethodsParams{
			Status:             db.SubscriptionStatus(constant.StatusFailed),
			UserSubscriptionID: us.ID,
			PaymentMethodID:    t.paymentMethod.ID,
		})
	return err
}
func (t *TestAirtimeSubscription) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a company has the following subscription plans:$`,
		t.aCompanyHasTheFollowingSubscriptionPlans)
	ctx.Step(`^MA sents subscription dataSync$`,
		t.mASentsSubscriptionDataSync)
	ctx.Step(`^cron initiate Airtime first time subscription with status pending$`,
		t.cronInitiateAirtimeFirstTimeSubscriptionWithStatusPending)
	ctx.Step(`^paymentIntent status should be \'succeeded\'$`,
		t.paymentIntentStatusShouldBeSucceeded)
	ctx.Step(`^MA sents subscription dataSync and the user subscription failed$`,
		t.mASentsSubscriptionDataSyncAndTheUserSubscriptionFailed)
	ctx.Step(`^the user subscription status could be \'ACTIVE\'$`,
		t.theUserSubscriptionStatusCouldBeACTIVE)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := t.Instance.PersistDB.TruncateTable(context.Background(), t.Instance.Logger,
			[]string{"user_mandate", "merchant_keys", "transactions", "payment_intents", "user_subscription_payment_methods",
				"user_subscriptions", "prices", "currencies", "products", "branches", "customers", "merchants", "wallets"})
		if err != nil {
			t.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		t.price = nil
		return ctx, nil
	})

}
