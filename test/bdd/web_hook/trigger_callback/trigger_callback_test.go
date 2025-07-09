package triggercallback

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"strconv"
	"strings"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type triggerCallbackTest struct {
	instance           test.Instance
	apiTest            src.ApiTest
	pgxSeeder          seed.DB
	callBackURL        string
	merchantKey        string
	paymentID          uuid.UUID
	callback           *dto.CallBack
	log                logit.Logger
	currencyID         uuid.UUID
	branchID           uuid.UUID
	customer           *dto.Customer
	price              *dto.Price
	merchant           *dto.Merchant
	method             *dto.PaymentMethod
	sleep              time.Duration
	userSubscriptionID uuid.UUID
	transactionID      uuid.UUID
	paymentIntent      *dto.PaymentIntent
	user               map[string]any
	acc                string
}

func TestTriggerCallback(t *testing.T) {
	s := &triggerCallbackTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	s.instance = instance
	s.log = s.instance.Logger.Named("trigger-callback-test")
	s.pgxSeeder = &test.PgxSeeder{
		DB: s.instance.Conn,
	}
	s.apiTest.InitializeServer(s.instance.Server)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch strings.TrimSpace(r.URL.Path) {
		case "/v1/callbacks":
			s.verifyCallbacks(w, r)
		default:
			http.NotFoundHandler().ServeHTTP(w, r)
		}
	}))

	defer server.Close()

	s.callBackURL = server.URL

	s.apiTest.RunTest(t, "trigger callback test",
		&src.TestOptions{
			Paths: []string{
				"features/trigger_callback.feature",
			},
		},
		s.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (s *triggerCallbackTest) verifyCallbacks(w http.ResponseWriter, r *http.Request) {
	sign := r.Header.Get("X-MP-SIGNATURE")
	t := r.Header.Get("X-MP-Time")
	tH := strings.Split(t, "=")

	body, err := io.ReadAll(r.Body)
	if err != nil {
		s.log.Error(context.Background(), "error reading request body", zap.Error(err))
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	if len(tH) < 2 {
		s.log.Error(context.Background(), "invalid timestamp header", zap.Error(err))
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	st, err := strconv.ParseInt(tH[1], 10, 64)
	if err != nil {
		s.log.Error(context.Background(), "error parsing int", zap.Error(err))
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	timestamp := time.Unix(st, 0)

	mac := hmac.New(sha256.New, []byte(s.merchantKey))
	fmt.Fprintf(mac, "%d", timestamp.Unix())
	mac.Write([]byte("."))
	mac.Write(body)

	gS := mac.Sum(nil)

	sig, err := hex.DecodeString(sign)
	if err != nil {
		s.log.Error(context.Background(), "invalid signature detected")
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	if !hmac.Equal(gS, sig) {
		s.log.Error(context.Background(), "invalid signature detected")
		w.WriteHeader(http.StatusBadRequest)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
}

func (s *triggerCallbackTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := s.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.merchant)
	if err != nil {
		s.instance.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))

		return err
	}

	s.merchant.ID = uuid.New()
	s.merchant.CallbackURL = fmt.Sprintf("%s/%s", s.callBackURL, "v1/callbacks")

	if err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           s.merchant,
	}); err != nil {
		return err
	}

	if err := s.instance.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: s.merchant.ID.String(),
		DomainID:   s.instance.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}

	if _, err := s.instance.PersistDB.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  s.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}, nil); err != nil {
		return err
	}

	_, err = s.instance.PersistDB.CreateAccounts(context.Background(), db.CreateAccountsParams{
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

	_, tokenID, err := s.instance.Platform.Token.CreatePasetoToken(s.merchant.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	s.merchantKey = s.instance.Platform.Token.GenerateRandomKey()

	merchantKey := map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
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
		s.log.Error(context.Background(),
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
		s.log.Error(context.Background(),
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
		s.log.Error(context.Background(),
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
		s.log.Error(context.Background(),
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
		s.log.Error(context.Background(),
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
		s.log.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	s.currencyID = currency.ID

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
		s.log.Error(context.Background(),
			"error unable to seed test prices", zap.Error(err))

		return err
	}

	s.customer = &customer
	s.price = &price
	s.method = &method
	s.branchID = branch.ID

	return nil
}

func (s *triggerCallbackTest) iAmLoggedInAsAMerchantUser() error {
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

	s.acc, err = sso.GetAccessTokenFor(user, &s.instance.Platform.SSO)

	return err
}

func (s *triggerCallbackTest) iHaveThePermission(perm string) error {
	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := s.merchant.ID.String()
	_, err := s.instance.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}
func (s *triggerCallbackTest) thereIsAFailedCallbackEvent() error {
	subscription := dto.UserSubscription{}

	//add user subscription
	subscription.Customer = *s.customer
	subscription.Price = *s.price
	subscription.ID = uuid.New()
	subscription.ThirdPartyID = uuid.NewString()

	err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":             subscription.ID,
			"customer_id":    subscription.Customer.ID,
			"price_id":       subscription.Price.ID,
			"third_party_id": subscription.ThirdPartyID,
			"call_back_url":  s.merchant.CallbackURL,
			"return_url":     s.merchant.ReturnURL,
		},
	})
	if err != nil {
		s.log.Error(context.Background(),
			"unable to seed user subscription data", zap.Error(err))

		return err
	}

	config, err := s.instance.PersistDB.AddConfig(context.Background(), db.AddConfigParams{
		MinPayout:  decimal.NewFromInt(10),
		MaxPayout:  decimal.NewFromInt(1000000),
		Tax:        decimal.NewFromInt(10),
		Vat:        decimal.NewFromInt(10),
		ServiceFee: decimal.NewFromInt(5),
	})
	if err != nil {
		return err
	}

	s.userSubscriptionID = subscription.ID
	userSubscriptionPaymentMethods := dto.UserSubscriptionPaymentMethod{}

	userSubscriptionPaymentMethods.ID = uuid.New()

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscription_payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                   userSubscriptionPaymentMethods.ID,
			"user_subscription_id": subscription.ID,
			"payment_method_id":    s.method.ID,
			"status":               constant.StatusProcessing,
		},
	})
	if err != nil {
		s.log.Error(context.Background(),
			"unable to seed user subscription data", zap.Error(err))

		return err
	}

	wallet, err := s.instance.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), s.merchant.ID)
	if err != nil {
		return err
	}

	s.paymentIntent = &dto.PaymentIntent{
		ID:                  uuid.New(),
		MerchantID:          s.merchant.ID,
		ThirdPartyPaymentID: uuid.NewString(),
		PaymentType:         constant.PaymentTypeRecurring,
		Amount:              decimal.NewFromInt(100),
		Status:              constant.StatusSucceeded,
		CurrencyID:          s.currencyID,
		CallBackURL:         s.merchant.CallbackURL,
		ReturnURL:           "http://test.com",
		BranchID:            s.branchID,
		Description:         "",
		Extra:               nil,
		Customer:            s.customer,
		SplitBill:           constant.StatusBoolNO,
		BillRefNO:           uuid.NewString(),
		ConfigVersion:       config.Version,
		ProviderCut:         decimal.NewFromInt(s.instance.State.TelebirrConfig.RecurringCut),
		WalletID:            wallet.ID,
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                          s.paymentIntent.ID,
			"merchant_id":                 s.paymentIntent.MerchantID,
			"third_party_payment_id":      s.paymentIntent.ThirdPartyPaymentID,
			"user_subscription_method_id": userSubscriptionPaymentMethods.ID,
			"amount":                      s.paymentIntent.Amount,
			"status":                      s.paymentIntent.Status,
			"payment_type":                s.paymentIntent.PaymentType,
			"currency_id":                 s.paymentIntent.CurrencyID,
			"callback_url":                s.paymentIntent.CallBackURL,
			"return_url":                  s.paymentIntent.ReturnURL,
			"customer_id":                 s.customer.ID,
			"split_bill":                  s.paymentIntent.SplitBill,
			"bill_ref_no":                 s.paymentIntent.BillRefNO,
			"config_version":              s.paymentIntent.ConfigVersion,
			"provider_cut":                s.paymentIntent.ProviderCut,
			"wallet_id":                   s.paymentIntent.WalletID,
		},
	})
	if err != nil {
		return err
	}

	trx, err := s.instance.PersistDB.CreateTransaction(context.Background(), db.CreateTransactionParams{
		ProviderTransID: sql.StringOrNull(uuid.NewString()),
		Amount:          s.paymentIntent.Amount,
		PaymentID:       s.paymentIntent.ID,
		CustomerID:      s.customer.ID,
		PaymentMethod:   s.method.ID,
		TransTime:       time.Now().String(),
		Status:          db.PaymentStatus(constant.StatusSucceeded),
	})
	if err != nil {
		return err
	}

	s.callback = &dto.CallBack{
		ID:                 uuid.New(),
		MerchantID:         s.merchant.ID,
		TransactionID:      trx.ID,
		PaymentType:        constant.PaymentTypeRecurring,
		PaymentProvider:    s.method.Name,
		Trials:             10,
		Status:             string(constant.StatusFailed),
		URL:                s.merchant.CallbackURL,
		Method:             http.MethodPost,
		CallBackAction:     string(constant.AddSubscriptionConfirmed),
		Source:             string(constant.ChargeSuccess),
		PaymentIntentID:    s.paymentIntent.ID,
		UserSubscriptionID: s.userSubscriptionID,
		Locked:             constant.StatusBoolNO,
	}
	if err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "call_backs",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                   s.callback.ID,
			"merchant_id":          s.callback.MerchantID,
			"transaction_id":       s.callback.TransactionID,
			"payment_type":         s.callback.PaymentType,
			"payment_provider":     s.callback.PaymentProvider,
			"trials":               s.callback.Trials,
			"status":               s.callback.Status,
			"url":                  s.callback.URL,
			"method":               s.callback.Method,
			"call_back_action":     s.callback.CallBackAction,
			"source":               s.callback.Source,
			"payment_intent_id":    s.callback.PaymentIntentID,
			"user_subscription_id": s.callback.UserSubscriptionID,
			"locked":               s.callback.Locked,
		},
	}); err != nil {
		return err
	}

	s.transactionID = trx.ID
	s.paymentID = s.paymentIntent.ID

	return nil
}

func (s *triggerCallbackTest) iSendARequestToManuallyTriggerTheCallback() error {
	var err error

	s.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%v/callbacks/%v/trigger", s.merchant.ID, s.callback.ID)
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SetHeader("Authorization", "Bearer "+s.acc)
	s.apiTest.SendRequest()

	s.sleep, err = time.ParseDuration("4s")
	if err != nil {
		return err
	}

	return nil
}
func (s *triggerCallbackTest) theWebHookEndpointShouldBeNotifiedSuccessfully() error {
	time.Sleep(s.sleep)

	cbdb, err := s.instance.PersistDB.GetCallBackByID(context.Background(), db.GetCallBackByIDParams{
		ID: s.callback.ID,
	})
	if err != nil {
		return err
	}

	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	if string(cbdb.Status) != string(constant.StatusSucceeded) {
		return fmt.Errorf("call back is invalid state. got %v want %v", cbdb.Status, constant.StatusSucceeded)
	}

	return nil
}

func (s *triggerCallbackTest) aCallbackEventExistsWithAManualTriggerCountOf(count int) error {
	subscription := dto.UserSubscription{}

	//add user subscription
	subscription.Customer = *s.customer
	subscription.Price = *s.price
	subscription.ID = uuid.New()
	subscription.ThirdPartyID = uuid.NewString()

	err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":             subscription.ID,
			"customer_id":    subscription.Customer.ID,
			"price_id":       subscription.Price.ID,
			"third_party_id": subscription.ThirdPartyID,
			"call_back_url":  s.merchant.CallbackURL,
			"return_url":     s.merchant.ReturnURL,
		},
	})
	if err != nil {
		s.log.Error(context.Background(),
			"unable to seed user subscription data", zap.Error(err))

		return err
	}

	config, err := s.instance.PersistDB.AddConfig(context.Background(), db.AddConfigParams{
		MinPayout:  decimal.NewFromInt(10),
		MaxPayout:  decimal.NewFromInt(1000000),
		Tax:        decimal.NewFromInt(10),
		Vat:        decimal.NewFromInt(10),
		ServiceFee: decimal.NewFromInt(5),
	})
	if err != nil {
		return err
	}

	s.userSubscriptionID = subscription.ID
	userSubscriptionPaymentMethods := dto.UserSubscriptionPaymentMethod{}

	userSubscriptionPaymentMethods.ID = uuid.New()

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscription_payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                   userSubscriptionPaymentMethods.ID,
			"user_subscription_id": subscription.ID,
			"payment_method_id":    s.method.ID,
			"status":               constant.StatusProcessing,
		},
	})
	if err != nil {
		s.log.Error(context.Background(),
			"unable to seed user subscription data", zap.Error(err))

		return err
	}

	wallet, err := s.instance.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), s.merchant.ID)
	if err != nil {
		return err
	}

	s.paymentIntent = &dto.PaymentIntent{
		ID:                  uuid.New(),
		MerchantID:          s.merchant.ID,
		ThirdPartyPaymentID: uuid.NewString(),
		PaymentType:         constant.PaymentTypeRecurring,
		Amount:              decimal.NewFromInt(100),
		Status:              constant.StatusSucceeded,
		CurrencyID:          s.currencyID,
		CallBackURL:         s.merchant.CallbackURL,
		ReturnURL:           "http://test.com",
		BranchID:            s.branchID,
		Description:         "",
		Extra:               nil,
		Customer:            s.customer,
		SplitBill:           constant.StatusBoolNO,
		BillRefNO:           uuid.NewString(),
		ConfigVersion:       config.Version,
		ProviderCut:         decimal.NewFromInt(s.instance.State.TelebirrConfig.RecurringCut),
		WalletID:            wallet.ID,
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                          s.paymentIntent.ID,
			"merchant_id":                 s.paymentIntent.MerchantID,
			"third_party_payment_id":      s.paymentIntent.ThirdPartyPaymentID,
			"user_subscription_method_id": userSubscriptionPaymentMethods.ID,
			"amount":                      s.paymentIntent.Amount,
			"status":                      s.paymentIntent.Status,
			"payment_type":                s.paymentIntent.PaymentType,
			"currency_id":                 s.paymentIntent.CurrencyID,
			"callback_url":                s.paymentIntent.CallBackURL,
			"return_url":                  s.paymentIntent.ReturnURL,
			"customer_id":                 s.customer.ID,
			"split_bill":                  s.paymentIntent.SplitBill,
			"bill_ref_no":                 s.paymentIntent.BillRefNO,
			"config_version":              s.paymentIntent.ConfigVersion,
			"provider_cut":                s.paymentIntent.ProviderCut,
			"wallet_id":                   s.paymentIntent.WalletID,
		},
	})
	if err != nil {
		return err
	}

	trx, err := s.instance.PersistDB.CreateTransaction(context.Background(), db.CreateTransactionParams{
		ProviderTransID: sql.StringOrNull(uuid.NewString()),
		Amount:          s.paymentIntent.Amount,
		PaymentID:       s.paymentIntent.ID,
		CustomerID:      s.customer.ID,
		PaymentMethod:   s.method.ID,
		TransTime:       time.Now().String(),
		Status:          db.PaymentStatus(constant.StatusSucceeded),
	})
	if err != nil {
		return err
	}

	s.callback = &dto.CallBack{
		ID:                 uuid.New(),
		MerchantID:         s.merchant.ID,
		TransactionID:      trx.ID,
		PaymentType:        constant.PaymentTypeRecurring,
		PaymentProvider:    s.method.Name,
		Trials:             10,
		Status:             string(constant.StatusFailed),
		URL:                s.merchant.CallbackURL,
		Method:             http.MethodPost,
		CallBackAction:     string(constant.AddSubscriptionConfirmed),
		Source:             string(constant.ChargeSuccess),
		PaymentIntentID:    s.paymentIntent.ID,
		UserSubscriptionID: s.userSubscriptionID,
		Locked:             constant.StatusBoolNO,
		TriggerCount:       int64(count),
	}
	if err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "call_backs",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                   s.callback.ID,
			"merchant_id":          s.callback.MerchantID,
			"transaction_id":       s.callback.TransactionID,
			"payment_type":         s.callback.PaymentType,
			"payment_provider":     s.callback.PaymentProvider,
			"trials":               s.callback.Trials,
			"status":               s.callback.Status,
			"url":                  s.callback.URL,
			"method":               s.callback.Method,
			"call_back_action":     s.callback.CallBackAction,
			"source":               s.callback.Source,
			"payment_intent_id":    s.callback.PaymentIntentID,
			"user_subscription_id": s.callback.UserSubscriptionID,
			"locked":               s.callback.Locked,
			"trigger_count":        s.callback.TriggerCount,
		},
	}); err != nil {
		return err
	}

	s.transactionID = trx.ID
	s.paymentID = s.paymentIntent.ID

	return nil
}

func (s *triggerCallbackTest) iShouldReceiveAnErrorMessageIndicatingThatTheManualRetryLimitHasBeenExceeded() error {
	time.Sleep(s.sleep)

	if err := s.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return nil
}

func (s *triggerCallbackTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.apiTest.Method = http.MethodPost
		s.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	ctx.Step(`^a merchant has been registered in the system$`,
		s.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`,
		s.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`,
		s.iHaveThePermission)
	ctx.Step(`^there is a failed callback event$`,
		s.thereIsAFailedCallbackEvent)
	ctx.Step(`^I send a request to manually trigger the callback$`,
		s.iSendARequestToManuallyTriggerTheCallback)
	ctx.Step(`^the webhook endpoint should be notified successfully$`,
		s.theWebHookEndpointShouldBeNotifiedSuccessfully)
	ctx.Step(`^a callback event exists with a manual trigger count of (\d+)$`,
		s.aCallbackEventExistsWithAManualTriggerCountOf)
	ctx.Step(`^I should receive an error message indicating that the manual retry limit has been exceeded$`,
		s.iShouldReceiveAnErrorMessageIndicatingThatTheManualRetryLimitHasBeenExceeded)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := s.instance.PersistDB.TruncateTable(context.Background(), s.instance.Logger,
			[]string{"user_mandate", "transactions", "call_backs", "payment_intents",
				"user_subscription_payment_methods", "user_subscriptions",
				"prices", "currencies", "products", "branches",
				"customers", "merchant_keys", "merchants", "users"})
		if err != nil {
			s.instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		s.paymentID = uuid.Nil
		s.transactionID = uuid.Nil
		s.paymentIntent = nil
		s.userSubscriptionID = uuid.Nil
		s.customer = nil
		s.callback = nil
		s.acc = ""

		return ctx, nil
	})
}
