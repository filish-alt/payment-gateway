package listcallbackhistory

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"go.uber.org/zap"
)

type callbackHistoryListTest struct {
	test.Instance
	apiTest          src.ApiTest
	pgxSeeder        seed.DB
	callback         dto.CallBack
	callbackHistory  []dto.CallbackHistory
	userSubscription dto.UserSubscription
	uspm             dto.UserSubscriptionPaymentMethod
	paymentIntent    dto.PaymentIntent
	transaction      dto.Transaction
	paymentMethod    dto.PaymentMethod
	price            dto.Price
	customer         dto.Customer
	currency         dto.Currency
	merchant         dto.Merchant
	user             map[string]any
	acc              string
}

func TestCallbackHistory(t *testing.T) {
	p := &callbackHistoryListTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("get-callback-history-list-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "get all callback history",
		&src.TestOptions{
			Paths: []string{
				"features/list_callback_history.feature",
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
func (s *callbackHistoryListTest) aMerchantIsRegisteredInTheSystemWithTheFollowingDetails(merchant *godog.Table) error {
	body, err := s.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.merchant)
	if err != nil {
		s.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))

		return err
	}

	s.merchant.ID = uuid.New()
	if err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           s.merchant,
	}); err != nil {
		return err
	}

	if err := s.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: s.merchant.ID.String(),
		DomainID:   s.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}

	if _, err := s.PersistDB.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  s.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}, nil); err != nil {
		return err
	}

	_, err = s.PersistDB.CreateAccounts(context.Background(), db.CreateAccountsParams{
		MerchantID:              sql.UUIDOrNull(s.merchant.ID),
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

	_, tokenID, err := s.Platform.Token.CreatePasetoToken(s.merchant.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	webhookSecret := s.Platform.Token.GenerateRandomKey()

	merchantKey := map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webhookSecret,
		"merchant_id":    s.merchant.ID,
		"status":         constant.StatusActive,
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           merchantKey,
	})
	if err != nil {
		s.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	//seed test branch data
	branch := dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         s.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "251988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           branch,
	})
	if err != nil {
		s.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))

		return err
	}

	//seed test payment method data
	method := dto.PaymentMethod{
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
		Data:           &method,
	})
	if err != nil {
		s.Logger.Error(context.Background(),
			"error unable to seed test payment method", zap.Error(err))

		return err
	}

	//seed test product data
	product := dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		BranchID:    branch.ID,
		Description: "Sewasew music stream",
		MerchantID:  s.merchant.ID,
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          product.ID,
			"name":        product.Name,
			"branch_id":   branch.ID,
			"merchant_id": product.MerchantID,

			"description": "Sewasew music stream",
		},
	})
	if err != nil {
		s.Logger.Error(context.Background(),
			"error unable to seed test product", zap.Error(err))

		return err
	}

	//seed test currency data
	customer := dto.Customer{
		ID:          uuid.New(),
		MerchantID:  s.merchant.ID,
		FullName:    "abebe kebede",
		PhoneNumber: "251999999999",
		Email:       "abebe@gmail.com",
		Status:      constant.StatusActive,
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &customer,
	})
	if err != nil {
		s.Logger.Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))

		return err
	}

	//test currency data
	currency := dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           currency,
	})
	if err != nil {
		s.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	s.currency = currency

	price := dto.Price{
		ID:                     uuid.New(),
		Name:                   "test price",
		ProductID:              product.ID,
		Product:                &product,
		Currency:               &currency,
		CurrencyID:             currency.ID,
		Description:            "test price for send web hook",
		Amount:                 decimal.NewFromInt(10),
		Expiration:             time.Now().Add(time.Hour * 24 * 365),
		Status:                 constant.StatusActive,
		Frequency:              "DAY",
		RecurringCycle:         5000,
		GracePeriod:            "1",
		FrequencyInterval:      1,
		ImmediateCancelRequire: constant.StatusBoolYes,
		CreatedAt:              time.Now(),
		UpdatedAt:              time.Now(),
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "prices",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                       price.ID,
			"name":                     price.Name,
			"product_id":               price.ProductID,
			"currency_id":              price.CurrencyID,
			"description":              price.Description,
			"amount":                   price.Amount,
			"expiration":               price.Expiration,
			"frequency":                price.Frequency,
			"recurring_cycle":          price.RecurringCycle,
			"grace_period":             price.GracePeriod,
			"frequency_interval":       1,
			"immediate_cancel_require": price.ImmediateCancelRequire,
		},
	})
	if err != nil {
		s.Logger.Error(context.Background(),
			"error unable to seed test prices", zap.Error(err))

		return err
	}

	// seed user subscription
	userSubscription := dto.UserSubscription{
		ID:           uuid.New(),
		Customer:     dto.Customer{ID: customer.ID},
		Price:        dto.Price{ID: price.ID},
		Status:       constant.StatusActive,
		ThirdPartyID: uuid.NewString(),
		CallBackURL:  s.merchant.CallbackURL,
		ReturnURL:    s.merchant.ReturnURL,
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":             userSubscription.ID,
			"customer_id":    userSubscription.Customer.ID,
			"price_id":       userSubscription.Price.ID,
			"status":         userSubscription.Status,
			"third_party_id": userSubscription.ThirdPartyID,
			"call_back_url":  userSubscription.CallBackURL,
			"return_url":     userSubscription.ReturnURL,
		},
	})
	if err != nil {
		er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		s.Logger.Named("Create User Subscription Mandate Test").Error(context.Background(),
			"unable to create user subscription", zap.Error(er))

		return err
	}

	userSubscriptionPaymentMethod := dto.UserSubscriptionPaymentMethod{
		ID:                 uuid.New(),
		UserSubscriptionID: userSubscription.ID,
		PaymentMethodID:    method.ID,
		Status:             constant.StatusActive,
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscription_payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                   userSubscriptionPaymentMethod.ID,
			"user_subscription_id": userSubscriptionPaymentMethod.UserSubscriptionID,
			"payment_method_id":    userSubscriptionPaymentMethod.PaymentMethodID,
			"status":               userSubscriptionPaymentMethod.Status,
		},
	})
	if err != nil {
		s.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))

		return err
	}

	// seed payment intents
	paymentIntent := dto.PaymentIntent{
		ID:                  uuid.New(),
		Amount:              decimal.NewFromInt(100),
		CurrencyID:          currency.ID,
		BranchID:            branch.ID,
		Customer:            &dto.Customer{ID: customer.ID},
		MerchantID:          s.merchant.ID,
		SplitBill:           constant.StatusBoolNO,
		Status:              constant.StatusSucceeded,
		BillRefNO:           uuid.NewString(),
		Description:         price.Description,
		ReturnURL:           s.merchant.ReturnURL,
		CallBackURL:         s.merchant.CallbackURL,
		PaymentType:         constant.PaymentTypeOneTime,
		ThirdPartyPaymentID: uuid.NewString(),
	}

	wallet, err := s.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), s.merchant.ID)
	if err != nil {
		return err
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     paymentIntent.ID,
			"amount":                 paymentIntent.Amount,
			"currency_id":            paymentIntent.CurrencyID,
			"branch_id":              paymentIntent.BranchID,
			"customer_id":            paymentIntent.Customer.ID,
			"merchant_id":            paymentIntent.MerchantID,
			"split_bill":             paymentIntent.SplitBill,
			"status":                 paymentIntent.Status,
			"bill_ref_no":            paymentIntent.BillRefNO,
			"description":            paymentIntent.Description,
			"return_url":             paymentIntent.ReturnURL,
			"callback_url":           paymentIntent.CallBackURL,
			"payment_type":           paymentIntent.PaymentType,
			"third_party_payment_id": paymentIntent.ThirdPartyPaymentID,
			"wallet_id":              wallet.ID,
		},
	})
	if err != nil {
		return err
	}

	transaction := dto.Transaction{
		ID:              uuid.New(),
		Amount:          paymentIntent.Amount,
		ProviderTransID: uuid.NewString(),
		Payment:         paymentIntent,
		Customer:        *paymentIntent.Customer,
		PaymentMethod:   method,
		TransTime:       time.Now().String(),
		Status:          constant.StatusSucceeded,
	}

	if err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "transactions",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                transaction.ID,
			"amount":            transaction.Amount,
			"provider_trans_id": transaction.ProviderTransID,
			"payment_id":        transaction.Payment.ID,
			"customer_id":       transaction.Customer.ID,
			"payment_method":    transaction.PaymentMethod.ID,
			"trans_time":        transaction.TransTime,
			"status":            transaction.Status,
		},
	}); err != nil {
		return err
	}

	s.customer = customer
	s.price = price
	s.paymentMethod = method
	s.userSubscription = userSubscription
	s.uspm = userSubscriptionPaymentMethod
	s.paymentIntent = paymentIntent
	s.transaction = transaction

	return nil
}

func (s *callbackHistoryListTest) iAmLoggedInAsAMerchantUser() error {
	err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           s.user,
	})
	if err != nil {
		return err
	}

	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	s.acc, err = sso.GetAccessTokenFor(user, &s.Platform.SSO)

	return err
}

func (s *callbackHistoryListTest) iHaveThePermission(perm string) error {
	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := s.merchant.ID.String()
	_, err := s.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (s *callbackHistoryListTest) theFollowingCallbackIsRegistered(callback *godog.Table) error {
	body, err := s.apiTest.ReadRow(callback, []src.Type{
		{
			Column: "trials",
			Kind:   src.Number,
		},
		{
			Column: "last_response_code",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.callback)
	if err != nil {
		return err
	}

	//seed callback
	s.callback.ID = uuid.New()
	s.callback.MerchantID = s.merchant.ID
	s.callback.TransactionID = s.transaction.ID
	s.callback.PaymentIntentID = s.paymentIntent.ID

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "call_backs",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                 s.callback.ID,
			"merchant_id":        s.callback.MerchantID,
			"transaction_id":     s.callback.TransactionID,
			"payment_type":       s.callback.PaymentType,
			"payment_provider":   s.callback.PaymentProvider,
			"trials":             s.callback.Trials,
			"status":             s.callback.Status,
			"url":                s.callback.URL,
			"method":             s.callback.Method,
			"call_back_action":   s.callback.CallBackAction,
			"source":             s.callback.Source,
			"payment_intent_id":  s.callback.PaymentIntentID,
			"last_response_code": s.callback.LastResponseCode,
		},
	})
	if err != nil {
		s.Logger.Error(context.Background(),
			"error unable to seed test callbacks", zap.Error(err))

		return err
	}

	return nil
}

func (s *callbackHistoryListTest) theFollowingCallbackHistoryRecordsExistForTheAboveCallback(
	histories *godog.Table) error {
	body, err := s.apiTest.ReadRows(histories, []src.Type{
		{
			Column: "response_code",
			Kind:   src.Number,
		},
		{
			Column: "retry_count",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &s.callbackHistory); err != nil {
		s.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to callback history model", zap.Error(err))

		return err
	}
	//seed callback history
	for i, v := range s.callbackHistory {
		v.ID = uuid.New()
		s.callbackHistory[i].ID = v.ID
		v.CallbackID = s.callback.ID
		s.callbackHistory[i].CallbackID = v.CallbackID
		v.NextRetryAt = time.Now().Add(time.Minute * 5)
		s.callbackHistory[i].NextRetryAt = v.NextRetryAt

		err = s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "callback_history",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":            v.ID,
				"callback_id":   v.CallbackID,
				"response_code": v.ResponseCode,
				"reason_failed": v.ReasonFailed,
				"retry_count":   v.RetryCount,
				"status":        v.Status,
				"next_retry_at": v.NextRetryAt,
			},
		})
		if err != nil {
			s.Logger.Error(context.Background(),
				"error while seeding callback history", zap.Error(err))

			return err
		}
	}

	return nil
}
func (s *callbackHistoryListTest) theMerchantSendsARequestToRetrieveTheCallbackHistory() error {
	s.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%v/callback-histories", s.merchant.ID)
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SetHeader("Authorization", "Bearer "+s.acc)
	s.apiTest.SendRequest()

	return nil
}

func (s *callbackHistoryListTest) theSystemShouldReturnTheListOfCallbackHistoryWithDetailedInformation() error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	callbackHistories := []dto.CallbackHistory{}

	err := s.apiTest.UnmarshalResponseBodyPath("data", &callbackHistories)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal callback history list response")
		s.Logger.Error(context.Background(),
			"unable to unmarshal test callback history list response", zap.Error(er))

		return err
	}

	//assert callback history information
	for _, v := range s.callbackHistory {
		var err error
		for _, ch := range callbackHistories {
			if err = utils.StructEqual(v, ch, []string{
				"CallbackID",
				"Status",
				"ResponseCode",
				"ReasonFailed",
				"RetryCount",
			}); err == nil {
				break
			}
		}

		if err != nil {
			return err
		}
	}

	return nil
}

func (s *callbackHistoryListTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.apiTest.Method = http.MethodGet
		s.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})
	ctx.Step(`^a merchant is registered in the system with the following details:$`,
		s.aMerchantIsRegisteredInTheSystemWithTheFollowingDetails)
	ctx.Step(`^I am logged in as a merchant user$`, s.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, s.iHaveThePermission)
	ctx.Step(`^the following callback is registered:$`,
		s.theFollowingCallbackIsRegistered)
	ctx.Step(`^the following callback history records exist for the above callback:$`,
		s.theFollowingCallbackHistoryRecordsExistForTheAboveCallback)
	ctx.Step(`^the merchant sends a request to retrieve the callback history$`,
		s.theMerchantSendsARequestToRetrieveTheCallbackHistory)
	ctx.Step(`^the system should return the list of callback history with detailed information$`,
		s.theSystemShouldReturnTheListOfCallbackHistoryWithDetailedInformation)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := s.PersistDB.TruncateTable(context.Background(), s.Logger,
			[]string{"prices", "currencies", "products", "merchants", "users", "branches", "accounts", "user_subscriptions",
				"user_subscription_payment_methods", "payment_intents", "transactions", "payment_methods", "call_backs",
				"callback_history", "merchant_keys", "wallets"})
		if err != nil {
			s.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
