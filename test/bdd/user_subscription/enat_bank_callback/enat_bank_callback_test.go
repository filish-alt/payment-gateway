package enatbankcallback

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"go.uber.org/zap"
)

type enatbankCallbackTest struct {
	test.Instance
	apiTest                        src.ApiTest
	pgxSeeder                      seed.DB
	merchant                       dto.Merchant
	merchantKey                    string
	branch                         dto.Branch
	product                        dto.Product
	price                          dto.Price
	customer                       dto.Customer
	method                         dto.PaymentMethod
	currency                       dto.Currency
	subscription                   dto.UserSubscription
	userSubscriptionPaymentMethods dto.UserSubscriptionPaymentMethod
	callbackData                   []enatbank.SubscriptionConfirmationResponse
}

func TestEnatbankCallback(t *testing.T) {
	p := &enatbankCallbackTest{}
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
				"features/enat_bank_callback.feature",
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

func (s *enatbankCallbackTest) theUserHasPendingSubscription() error {

	//seed test merchant data

	mID, err := uuid.Parse("40623a89-8f64-4312-95a9-5d67c120d123")
	if err != nil {
		return err
	}
	s.merchant = dto.Merchant{
		ID:              mID,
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
		Status:          constant.StatusActive,
		CallbackURL:     "http://localhost:8080/callback",
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           s.merchant,
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	if _, err := s.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  s.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	s.merchantKey = s.Platform.Token.GenerateRandomKey()

	merchantKey := map[string]any{
		"id":             uuid.New(),
		"token_id":       uuid.New(),
		"webhook_secret": s.merchantKey,
		"merchant_id":    s.merchant.ID,
		"status":         constant.StatusActive,
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           merchantKey,
	})

	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	_, err = s.PersistDB.Queries.CreateAccounts(context.Background(), db.CreateAccountsParams{
		MerchantID:              s.merchant.ID,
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
	//seed test branch data
	s.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         s.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           s.branch,
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}
	//seed test product data
	s.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		BranchID:    s.branch.ID,
		Description: "Sewasew music stream",
		MerchantID:  s.merchant.ID,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          s.product.ID,
			"name":        s.product.Name,
			"branch_id":   s.branch.ID,
			"merchant_id": s.product.MerchantID,
			"description": "Sewasew music stream",
		},
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
		return err
	}

	//seed test currency data
	s.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  s.merchant.ID,
		FullName:    "abebe kebede",
		PhoneNumber: "0910101010",
		Email:       "kebede@gmail.com",
		Status:      constant.StatusActive,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &s.customer,
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))
		return err
	}
	//seed test payment method data
	s.method = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "ENAT_BANK",
		Name:                     "ENAT_BANK",
		Status:                   constant.StatusActive,
		WebSupport:               constant.StatusBoolYes,
		BillSupport:              constant.StatusBoolYes,
		RecurringSupport:         constant.StatusBoolYes,
		RequirePaymentInitiation: constant.StatusBoolNO,
		PayoutSupport:            constant.StatusBoolYes,
		RequireAccount:           constant.StatusBoolYes,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data:           &s.method,
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))
		return err
	}

	//test currency data
	s.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           s.currency,
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	//add test  prices
	s.price = dto.Price{
		ID:                     uuid.New(),
		Name:                   "Sewasew Music Weekly Subscription",
		ProductID:              s.product.ID,
		CurrencyID:             s.currency.ID,
		Description:            "Test plan for Sewasew Music Weekly Subscription",
		Amount:                 decimal.NewFromInt(100),
		Expiration:             time.Now().AddDate(1, 1, 1),
		Status:                 constant.StatusActive,
		Frequency:              constant.FrequencyWeekly,
		FrequencyInterval:      2,
		RecurringCycle:         10,
		ImmediateCancelRequire: constant.StatusBoolYes,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "prices",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                       s.price.ID,
			"name":                     s.price.Name,
			"product_id":               s.price.ProductID,
			"currency_id":              s.price.CurrencyID,
			"description":              s.price.Description,
			"amount":                   s.price.Amount,
			"expiration":               s.price.Expiration,
			"status":                   s.price.Status,
			"frequency":                s.price.Frequency,
			"frequency_interval":       s.price.FrequencyInterval,
			"recurring_cycle":          s.price.RecurringCycle,
			"immediate_cancel_require": s.price.ImmediateCancelRequire,
		},
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test prices", zap.Error(err))
		return err
	}

	//add user subscription
	s.subscription.Customer = s.customer
	s.subscription.Price = s.price
	s.subscription.ID = uuid.New()
	s.subscription.ThirdPartyID = uuid.New().String()

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":             s.subscription.ID,
			"customer_id":    s.customer.ID,
			"price_id":       s.price.ID,
			"third_party_id": s.subscription.ThirdPartyID,
			"call_back_url":  s.merchant.CallbackURL,
			"return_url":     s.merchant.ReturnURL,
		},
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"unable to seed user subscription data", zap.Error(err))
		return err
	}
	return nil
}

func (s *enatbankCallbackTest) theUserFillTheCallbackConfirmationData(callback *godog.Table) error {
	body, err := s.apiTest.ReadRows(callback, []src.Type{}, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &s.callbackData)
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"unable to seed unmarshal call back data", zap.Error(err))
		return err
	}

	id, err := uuid.Parse(s.callbackData[0].SubscriptionID)
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"unable to parse uuid from feature", zap.Error(err))
		return err
	}
	s.userSubscriptionPaymentMethods.ID = id
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscription_payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                   s.userSubscriptionPaymentMethods.ID,
			"user_subscription_id": s.subscription.ID,
			"payment_method_id":    s.method.ID,
			"status":               constant.StatusProcessing,
		},
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"unable to seed user subscription data", zap.Error(err))
		return err
	}
	return nil
}

func (s *enatbankCallbackTest) theBankSendCallbackForProcessingPayment() error {
	body, err := json.Marshal(&s.callbackData[0])
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"unable to marshal callback request data", zap.Error(err))
		return err
	}
	s.apiTest.Body = string(body)
	s.apiTest.URL = "/v2/subscriptions/enatbank/confirm"
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SendRequest()
	return nil
}

func (s *enatbankCallbackTest) theCallbackShouldSuccessful() error {
	return s.apiTest.AssertStatusCode(http.StatusOK)
}
func (s *enatbankCallbackTest) thePaymentShouldBe(PaymentStatus string) error {

	//get the payment intent and check it is succeeded
	response := enatbank.EBSubscriptionConfirmationForSystem{}
	err := s.apiTest.UnmarshalResponseBodyPath("data", &response)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal callback response")
		s.Instance.Logger.Error(context.Background(),
			"unable to unmarshal callback response", zap.Error(er))
		return err
	}

	payment, err := s.PersistDB.GetPaymentIntentDetail(context.Background(), db.GetPaymentIntentDetailParams{
		ID: response.AcknowledgementID,
	})
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to get payment intent by id")
		s.Instance.Logger.Error(context.Background(),
			"unable to get payment intent by id", zap.Error(er))
		return err
	}
	return s.apiTest.AssertEqual(string(payment.Status), PaymentStatus)
}
func (s *enatbankCallbackTest) UserSubscriptionShouldBe(subscriptionStatus string) error {

	subscription, err := s.PersistDB.GetUserSubscriptionByID(context.Background(), db.GetUserSubscriptionByIDParams{
		ID: s.subscription.ID,
	})
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to get user subscription by id")
		s.Instance.Logger.Error(context.Background(),
			"unable to get user subscription by id", zap.Error(er))
		return err
	}
	return s.apiTest.AssertEqual(subscription.Status, db.SubscriptionStatus(subscriptionStatus))

}
func (s *enatbankCallbackTest) theCallbackShouldFailed() error {
	return s.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (s *enatbankCallbackTest) theErrorMessageShouldBe(errMsg string) error {
	return s.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errMsg)
}
func (s *enatbankCallbackTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.apiTest.Method = http.MethodPost
		s.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^the user has pending subscription$`, s.theUserHasPendingSubscription)
	ctx.Step(`^the user fill the callback confirmation data:$`, s.theUserFillTheCallbackConfirmationData)
	ctx.Step(`^the banks send Callback for processing payment$`, s.theBankSendCallbackForProcessingPayment)
	ctx.Step(`^the callback should successful$`, s.theCallbackShouldSuccessful)
	ctx.Step(`^the payment should be "([^"]*)"$`, s.thePaymentShouldBe)
	ctx.Step(`^user subscription should be "([^"]*)"$`, s.UserSubscriptionShouldBe)
	ctx.Step(`^the callback should failed$`, s.theCallbackShouldFailed)
	ctx.Step(`^the error message should be "([^"]*)"$`, s.theErrorMessageShouldBe)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := s.Instance.PersistDB.TruncateTable(context.Background(), s.Instance.Logger,
			[]string{"call_backs", "transactions", "payment_intents",
				"user_subscription_payment_methods",
				"user_subscriptions", "prices", "currencies",
				"products", "branches", "customers", "merchant_keys", "merchants", "wallets"})
		if err != nil {
			s.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
