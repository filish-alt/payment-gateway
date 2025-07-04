package sendwebhookevents_test

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/platform/pubsub"
	"paymentgateway/test"
	"strconv"
	"strings"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type sendWebHookTest struct {
	instance           test.Instance
	apiTest            src.ApiTest
	pgxSeeder          seed.DB
	callBackURL        string
	merchantKey        string
	paymentID          uuid.UUID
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
}

func TestWebhookEvent(t *testing.T) {
	s := &sendWebHookTest{}
	instance, cleanDB := test.Initiate("../../../../")
	s.instance = instance
	s.log = s.instance.Logger.Named("send-web-hook-test")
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

	s.apiTest.RunTest(t, "send web hook test",
		&src.TestOptions{
			Paths: []string{
				"features/send_web_hook_events.feature",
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

func (s *sendWebHookTest) verifyCallbacks(w http.ResponseWriter, r *http.Request) {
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

func (s *sendWebHookTest) thereIsASuccessfulUserSubscriptionEvent() error {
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

	if _, err := s.instance.PersistDB.AddConfig(context.Background(), db.AddConfigParams{
		MinPayout:  decimal.NewFromInt(10),
		MaxPayout:  decimal.NewFromInt(1000000),
		Tax:        decimal.NewFromInt(10),
		Vat:        decimal.NewFromInt(10),
		ServiceFee: decimal.NewFromInt(5),
	}); err != nil {
		return err
	}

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

	res, err := s.instance.Module.UserSubscription.ConfirmCallBack(
		context.Background(),
		enatbank.SubscriptionConfirmationResponse{
			SubscriptionRequest: enatbank.SubscriptionRequest{
				PhoneNumber:    s.customer.PhoneNumber,
				SubscriptionID: userSubscriptionPaymentMethods.ID.String(),
			},
			BillRefNo:        uuid.NewString(),
			VRefNo:           uuid.NewString(),
			ErrorCode:        "0",
			ErrorDescription: "success",
		})

	if err != nil {
		return err
	}

	s.paymentID = res.AcknowledgementID

	s.sleep, err = time.ParseDuration("2s")
	if err != nil {
		return err
	}

	return nil
}

func (s *sendWebHookTest) theWebHookEndpointShouldBeNotified() error {
	time.Sleep(s.sleep)
	cbdb, err := s.instance.PersistDB.GetCallBackByID(context.Background(), db.GetCallBackByIDParams{
		PaymentIntentID:    sql.UUIDOrNull(s.paymentID),
		UserSubscriptionID: sql.UUIDOrNull(s.userSubscriptionID),
	})

	if err != nil {
		return err
	}

	if string(cbdb.Status) != string(constant.StatusSucceeded) {
		return fmt.Errorf("call back is invalid state. got %v want %v", cbdb.Status, constant.StatusSucceeded)
	}
	history, _, err := s.instance.PersistDB.GetCallbackHistoryList(context.Background(),
		pagewave.FilterParams{})
	if err != nil {
		return err
	}
	if len(history) != 1 {
		return fmt.Errorf("callback history not expected out of 1")
	}

	return nil
}

func (s *sendWebHookTest) thereIsASuccessfulUserSubscriptionEventWithInvalidCallBackURL() error {
	subscription := dto.UserSubscription{}

	//add user subscription
	subscription.Customer = *s.customer
	subscription.Price = *s.price
	subscription.ID = uuid.New()
	subscription.ThirdPartyID = uuid.NewString()

	c := strings.TrimSuffix(s.callBackURL, "/callbacks")

	err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":             subscription.ID,
			"customer_id":    subscription.Customer.ID,
			"price_id":       subscription.Price.ID,
			"third_party_id": subscription.ThirdPartyID,
			"call_back_url":  c,
			"return_url":     s.merchant.ReturnURL,
		},
	})

	if err != nil {
		s.log.Error(context.Background(),
			"unable to seed user subscription data", zap.Error(err))
		return err
	}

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

	res, err := s.instance.Module.UserSubscription.ConfirmCallBack(
		context.Background(),
		enatbank.SubscriptionConfirmationResponse{
			SubscriptionRequest: enatbank.SubscriptionRequest{
				PhoneNumber:    s.customer.PhoneNumber,
				SubscriptionID: userSubscriptionPaymentMethods.ID.String(),
			},
			BillRefNo:        uuid.NewString(),
			VRefNo:           uuid.NewString(),
			ErrorCode:        "0",
			ErrorDescription: "success",
		})

	if err != nil {
		return err
	}

	s.paymentID = res.AcknowledgementID

	s.sleep, err = time.ParseDuration("30s")
	if err != nil {
		return err
	}

	return nil
}

func (s *sendWebHookTest) theMerchantServiceIsDown() error {
	c := strings.TrimSuffix(s.callBackURL, "/callbacks")
	// Simulate the merchant's status failure by changing the call back url for the payment
	_, err := s.instance.Conn.Exec(
		context.Background(),
		"update payment_intents set callback_url = $1 where id = $2", c, s.paymentID)

	if err != nil {
		return err
	}

	return nil
}

func (s *sendWebHookTest) theCallBackWithActionStatusShouldBe(callBackDescription, status string) error {
	time.Sleep(s.sleep)

	cb, err := s.instance.PersistDB.GetCallBackByID(context.Background(), db.GetCallBackByIDParams{
		PaymentIntentID:    sql.UUIDOrNull(s.paymentID),
		UserSubscriptionID: sql.UUIDOrNull(s.userSubscriptionID),
	})

	if err != nil {
		return err
	}

	if string(cb.Status) != status {
		return fmt.Errorf(
			"call back status need to be %v but got %v for user subscription id %v",
			status,
			cb.Status,
			s.paymentID.String())
	}

	if cb.CallBackAction.String != callBackDescription {
		return fmt.Errorf(
			"call back action need to be %v but got %v for user subscription id %v",
			callBackDescription,
			cb.CallBackAction.String,
			s.userSubscriptionID.String())
	}

	return nil
}

func (s *sendWebHookTest) theNumberOfCallbackTrialsShouldBeGreaterThanOne() error {
	cb, err := s.instance.PersistDB.GetCallBackByID(context.Background(), db.GetCallBackByIDParams{
		PaymentIntentID:    sql.UUIDOrNull(s.paymentID),
		UserSubscriptionID: sql.UUIDOrNull(s.userSubscriptionID),
	})

	if err != nil {
		return err
	}

	if cb.Trials < 2 {
		return fmt.Errorf("callback trials need to be greater than one, but got %v", cb.Trials)
	}

	fmt.Printf("callback trials %v \n", cb.Trials)

	return nil
}

func (s *sendWebHookTest) theCancelWebHookEventProcessingStarts() error {
	callback := dto.CreateCallbackParams{
		URL:                s.merchant.CallbackURL,
		Method:             http.MethodPost,
		PaymentType:        constant.PaymentTypeCancel,
		Status:             constant.StatusProcessing,
		CallBackAction:     string(constant.UserSubscriptionCancelled),
		Source:             string(constant.SubscriptionCancelled),
		MerchantID:         s.merchant.ID,
		UserSubscriptionID: s.userSubscriptionID,
		PaymentProvider:    s.method.Name,
		Locked:             constant.StatusBoolYes,
	}
	if err := callback.Validate(nil); err != nil {
		return err
	}

	cb, err := s.instance.Persistence.Callback.AddCallBack(context.Background(), callback)
	if err != nil {
		return err
	}

	if _, err := s.instance.Platform.Pubsub.SendMessage(context.Background(), pubsub.Event{
		Type: string(constant.PubSubCallbackNotify),
		Data: []byte(cb.ID.String()),
	}); err != nil {
		return err
	}

	s.sleep, err = time.ParseDuration("1s")
	if err != nil {
		return err
	}

	return nil
}

func (s *sendWebHookTest) thereIsUserSubscriptionWith(userSubStatus string) error {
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
			"status":         userSubStatus,
		},
	})

	if err != nil {
		s.log.Error(context.Background(),
			"unable to seed user subscription data", zap.Error(err))
		return err
	}

	s.userSubscriptionID = subscription.ID

	return nil
}

func (s *sendWebHookTest) theCancellationWebHookEventProcessingStarts() error {
	callback := dto.CreateCallbackParams{
		URL:                s.merchant.CallbackURL,
		Method:             http.MethodPost,
		PaymentType:        constant.PaymentTypeCancel,
		Status:             constant.StatusProcessing,
		CallBackAction:     string(constant.FailedToRenewSubscription),
		Source:             string(constant.SubscriptionSuspended),
		MerchantID:         s.merchant.ID,
		UserSubscriptionID: s.userSubscriptionID,
		PaymentProvider:    s.method.Name,
		Locked:             constant.StatusBoolYes,
	}
	if err := callback.Validate(nil); err != nil {
		return err
	}

	cb, err := s.instance.Persistence.Callback.AddCallBack(context.Background(), callback)
	if err != nil {
		return err
	}

	if _, err := s.instance.Platform.Pubsub.SendMessage(context.Background(), pubsub.Event{
		Type: string(constant.PubSubCallbackNotify),
		Data: []byte(cb.ID.String()),
	}); err != nil {
		return err
	}

	s.sleep, err = time.ParseDuration("1s")
	if err != nil {
		return err
	}

	return nil
}

func (s *sendWebHookTest) thereIsASuccessfulOneTimeEvent() error {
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

	wallet, err := s.instance.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), s.merchant.ID)
	if err != nil {
		return err
	}

	p, err := s.instance.Persistence.PaymentIntent.CreatePaymentIntent(context.Background(), dto.CreatePaymentIntent{
		MerchantID:          s.merchant.ID,
		ThirdPartyPaymentID: uuid.NewString(),
		PaymentType:         constant.PaymentTypeOneTime,
		Amount:              decimal.NewFromInt(30),
		Status:              constant.StatusSucceeded,
		CurrencyID:          s.currencyID,
		CallBackURL:         s.merchant.CallbackURL,
		ReturnURL:           "http://test.com",
		BranchID:            s.branchID,
		Description:         "",
		Extra:               nil,
		CustomerID:          s.customer.ID,
		SplitBill:           constant.StatusBoolNO,
		BillRefNO:           uuid.NewString(),
		ConfigVersion:       config.Version,
		ProviderCut:         decimal.NewFromInt(s.instance.State.TelebirrConfig.RecurringCut),
		WalletID:            wallet.ID,
	})
	if err != nil {
		return err
	}

	trx, err := s.instance.PersistDB.CreateTransaction(context.Background(), db.CreateTransactionParams{
		ProviderTransID: sql.StringOrNull(uuid.NewString()),
		Amount:          p.Amount,
		PaymentID:       p.ID,
		CustomerID:      p.Customer.ID,
		PaymentMethod:   s.method.ID,
		TransTime:       time.Now().String(),
		Status:          db.PaymentStatus(constant.StatusSucceeded),
	})
	if err != nil {
		return err
	}

	s.transactionID = trx.ID
	s.paymentID = p.ID
	s.paymentIntent = p

	return nil
}

func (s *sendWebHookTest) theWebHookEventProcessingStarts() error {
	callback := dto.CreateCallbackParams{
		URL:             s.merchant.CallbackURL,
		Method:          http.MethodPost,
		PaymentType:     constant.PaymentTypeOneTime,
		Status:          constant.StatusProcessing,
		CallBackAction:  string(constant.PaymentCompleted),
		Source:          string(constant.ChargeSuccess),
		MerchantID:      s.merchant.ID,
		PaymentIntentID: s.paymentID,
		PaymentProvider: s.method.Name,
		TransactionID:   s.transactionID,
		Locked:          constant.StatusBoolYes,
	}
	if err := callback.Validate(s.paymentIntent); err != nil {
		return err
	}

	cb, err := s.instance.Persistence.Callback.AddCallBack(context.Background(), callback)
	if err != nil {
		return err
	}

	if _, err := s.instance.Platform.Pubsub.SendMessage(context.Background(), pubsub.Event{
		Type: string(constant.PubSubCallbackNotify),
		Data: []byte(cb.ID.String()),
	}); err != nil {
		return err
	}

	s.sleep, err = time.ParseDuration("2s")
	if err != nil {
		return err
	}

	return nil
}

func (s *sendWebHookTest) Seed() error {
	//seed test merchant data
	merchant := dto.Merchant{
		ID:              uuid.New(),
		Name:            "Twof Capital",
		Email:           "test@twofcapital.com",
		PhoneNumber:     "251988888888",
		Address:         "Bole, Addis Ababa, Ethiopia",
		MerchantName:    "test one merchant",
		LicenseDocument: "testmerchant.jpg",
		LicenseNumber:   "123456789",
		TINNumber:       uuid.NewString(),
		Secret:          "test12",
		Logo:            "test.merchant.jpg",
		Recurring:       "twofcapital.com",
		Detail:          "this is test merchant info",
		ReturnURL:       "https://twofcapital.com",
		CallbackURL:     fmt.Sprintf("%s/%s", s.callBackURL, "v1/callbacks"),
		Status:          constant.StatusActive,
	}

	err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           merchant,
	})

	if err != nil {
		s.log.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	s.merchant = &merchant
	if _, err := s.instance.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  s.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	_, err = s.instance.PersistDB.CreateAccounts(context.Background(), db.CreateAccountsParams{
		MerchantID:              merchant.ID,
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

	_, tokenID, err := s.instance.Platform.Token.CreatePasetoToken(merchant.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	s.merchantKey = s.instance.Platform.Token.GenerateRandomKey()

	merchantKey := map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": s.merchantKey,
		"merchant_id":    merchant.ID,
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
		MerchantID:         merchant.ID,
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
		MerchantID:  merchant.ID,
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
		MerchantID:  merchant.ID,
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
	s.merchant = &merchant
	s.branchID = branch.ID

	return nil
}

func (s *sendWebHookTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		err := s.Seed()
		if err != nil {
			return nil, err
		}

		return ctx, nil
	})

	ctx.Step(`^there is a successful user subscription event$`, s.thereIsASuccessfulUserSubscriptionEvent)
	ctx.Step(`^the web hook endpoint should be notified$`, s.theWebHookEndpointShouldBeNotified)
	ctx.Step(`^there is a successful user subscription event with invalid call back URL$`,
		s.thereIsASuccessfulUserSubscriptionEventWithInvalidCallBackURL)
	ctx.Step(`^the merchant service is down$`, s.theMerchantServiceIsDown)
	ctx.Step(`^the call back with action "([^"]*)" status should be "([^"]*)"$`,
		s.theCallBackWithActionStatusShouldBe)
	ctx.Step(`^the number of callback trials should be greater than one$`,
		s.theNumberOfCallbackTrialsShouldBeGreaterThanOne)
	ctx.Step(`^the cancel web hook event processing starts$`,
		s.theCancelWebHookEventProcessingStarts)
	ctx.Step(`^there is user subscription with "([^"]*)"$`, s.thereIsUserSubscriptionWith)
	ctx.Step(`^the cancellation web hook event processing starts$`,
		s.theCancellationWebHookEventProcessingStarts)
	ctx.Step(`^there is a successful one time event$`,
		s.thereIsASuccessfulOneTimeEvent)
	ctx.Step(`^the web hook event processing starts$`, s.theWebHookEventProcessingStarts)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := s.instance.PersistDB.TruncateTable(context.Background(), s.instance.Logger,
			[]string{"user_mandate", "transactions", "call_backs", "payment_intents",
				"user_subscription_payment_methods", "user_subscriptions",
				"prices", "currencies", "products", "branches",
				"customers", "merchant_keys", "merchants"})
		if err != nil {
			s.instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		s.paymentID = uuid.Nil
		s.transactionID = uuid.Nil
		s.paymentIntent = nil
		s.userSubscriptionID = uuid.Nil
		s.customer = nil

		return ctx, nil
	})
}
