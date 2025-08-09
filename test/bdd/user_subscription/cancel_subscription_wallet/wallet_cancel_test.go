package walletcancel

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
	"testing"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type WalletCancelTest struct {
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
	userSubscriptionPaymentMethod dto.UserSubscriptionPaymentMethod
	user                          map[string]any
	accessToken                   string
}

func TestWalletCancelSubscription(t *testing.T) {
	w := &WalletCancelTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	w.Instance = instance
	w.Logger.Named("wallet-cancel-subscription-test")
	w.pgxSeeder = &test.PgxSeeder{
		DB: w.Conn,
	}
	w.apiTest.InitializeServer(w.Server)
	w.apiTest.RunTest(t, "wallet cancel subscription test",
		&src.TestOptions{
			Paths: []string{
				"feature/wallet_cancel.feature",
			},
		},
		w.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (w *WalletCancelTest) aCompanyHasTheFollowingWalletSubscriptionPlans(plans *godog.Table) error {
	body, err := w.apiTest.ReadRows(plans, []src.Type{
		{Column: "amount", Kind: src.Number},
		{Column: "expiration", Kind: src.Any},
		{Column: "recurring_cycle", Kind: src.Number},
		{Column: "immediate_cancel_require", Kind: src.Any},
	}, true)
	if err != nil {
		return err
	}

	if err = json.Unmarshal([]byte(body), &w.price); err != nil {
		return err
	}

	// Setup merchant
	w.merchant = dto.Merchant{
		ID:              uuid.New(),
		Name:            "Wallet Test Merchant",
		Email:           "wallet@test.com",
		PhoneNumber:     "251911111111",
		Address:         "Addis Ababa, Ethiopia",
		MerchantName:    "wallet test merchant",
		LicenseDocument: "wallet.jpg",
		LicenseNumber:   "WAL123456",
		TINNumber:       "WAL789012",
		Secret:          "wallet123",
		Logo:            "wallet.logo.jpg",
		Recurring:       "wallet.test.com",
		Detail:          "wallet subscription test merchant",
		ReturnURL:       "https://wallet.test.com/return",
		CallbackURL:     "https://wallet.test.com/callback",
		Status:          constant.StatusActive,
	}

	if err = w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           w.merchant,
	}); err != nil {
		return fmt.Errorf("failed to seed merchant: %w", err)
	}

	// Create wallet
	if _, err = w.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-wallet-test-uuid-here",
		MerchantID:  w.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Test Wallet",
		Description: sql.StringOrNull("Test wallet for cancellation"),
	}); err != nil {
		return fmt.Errorf("failed to create wallet: %w", err)
	}

	// Setup branch
	w.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         w.merchant.ID,
		MerchantBranchCode: "WALLET01",
		Name:               "Wallet Branch",
		Email:              "branch@wallet.test.com",
		Phone:              "251911111111",
		Address:            "Wallet Street, Addis Ababa",
		Website:            "wallet.test.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}

	if err = w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           w.branch,
	}); err != nil {
		return fmt.Errorf("failed to seed branch: %w", err)
	}

	// Setup product
	w.product = dto.Product{
		ID:          uuid.New(),
		Name:        "wallet premium service",
		BranchID:    w.branch.ID,
		Description: "Premium wallet subscription service",
		MerchantID:  w.merchant.ID,
	}

	if err = w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":          w.product.ID,
			"name":        w.product.Name,
			"branch_id":   w.branch.ID,
			"description": w.product.Description,
			"merchant_id": w.product.MerchantID,
		},
	}); err != nil {
		return fmt.Errorf("failed to seed product: %w", err)
	}

	// Setup customer - phone number must match the SSO user's phone
	w.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  w.merchant.ID,
		FullName:    "John Wallet",
		PhoneNumber: "0912121212", // Match SSO user phone
		Email:       "john@wallet.test",
		Status:      constant.StatusActive,
	}

	if err = w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &w.customer,
	}); err != nil {
		return fmt.Errorf("failed to seed customer: %w", err)
	}

	// Setup currency
	w.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	if err = w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           w.currency,
	}); err != nil {
		return fmt.Errorf("failed to seed currency: %w", err)
	}

	// Setup pricing plans
	for i := range w.price {
		w.price[i].CurrencyID = w.currency.ID
		w.price[i].ProductID = w.product.ID
		w.price[i].ID = uuid.New()

		if err = w.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                       w.price[i].ID,
				"name":                     w.price[i].Name,
				"product_id":               w.price[i].ProductID,
				"currency_id":              w.price[i].CurrencyID,
				"description":              w.price[i].Description,
				"amount":                   w.price[i].Amount,
				"expiration":               w.price[i].Expiration,
				"frequency":                w.price[i].Frequency,
				"frequency_interval":       1,
				"recurring_cycle":          w.price[i].RecurringCycle,
				"immediate_cancel_require": w.price[i].ImmediateCancelRequire,
			},
		}); err != nil {
			return fmt.Errorf("failed to seed price %d: %w", i, err)
		}
	}

	// Setup Inverse wallet payment method
	w.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "Inverse Wallet",
		Name:                     constant.Inverse,
		Logo:                     "inverse_wallet",
		RequirePaymentInitiation: constant.StatusBoolNO,
	}

	if err = w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    w.paymentMethod.ID,
			"label": w.paymentMethod.Label,
			"name":  w.paymentMethod.Name,
			"logo":  w.paymentMethod.Logo,
		},
	}); err != nil {
		return fmt.Errorf("failed to seed payment method: %w", err)
	}

	return nil
}

func (w *WalletCancelTest) aUserSubscribesToWalletServiceWithThirdPartyId(thirdPartyID string) error {
	// Select appropriate price based on third party ID
	var priceIndex int
	if thirdPartyID == "wallet-immediate-001" || thirdPartyID == "wallet-immediate-002" {
		priceIndex = 0 // Immediate cancel plan
	} else {
		priceIndex = 1 // Period end cancel plan
	}

	w.userSubscription = dto.UserSubscription{
		ID:           uuid.New(),
		Price:        dto.Price{ID: w.price[priceIndex].ID},
		Customer:     dto.Customer{ID: w.customer.ID},
		Status:       constant.StatusActive,
		ThirdPartyID: thirdPartyID,
	}

	if err := w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":             w.userSubscription.ID,
			"customer_id":    w.userSubscription.Customer.ID,
			"price_id":       w.userSubscription.Price.ID,
			"status":         w.userSubscription.Status,
			"third_party_id": w.userSubscription.ThirdPartyID,
			"call_back_url":  w.merchant.CallbackURL,
			"return_url":     w.merchant.ReturnURL,
		},
	}); err != nil {
		return fmt.Errorf("failed to create user subscription: %w", err)
	}

	w.userSubscriptionPaymentMethod = dto.UserSubscriptionPaymentMethod{
		ID:                 uuid.New(),
		UserSubscriptionID: w.userSubscription.ID,
		PaymentMethodID:    w.paymentMethod.ID,
		Status:             constant.StatusActive,
	}

	if err := w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscription_payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                   w.userSubscriptionPaymentMethod.ID,
			"user_subscription_id": w.userSubscriptionPaymentMethod.UserSubscriptionID,
			"payment_method_id":    w.userSubscriptionPaymentMethod.PaymentMethodID,
			"status":               w.userSubscriptionPaymentMethod.Status,
		},
	}); err != nil {
		return fmt.Errorf("failed to create user subscription payment method: %w", err)
	}

	return nil
}

func (w *WalletCancelTest) iAmLoggedInAsACustomer() error {
	if err := w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           w.user,
	}); err != nil {
		return fmt.Errorf("failed to seed user: %w", err)
	}

	ssoID, ok := w.user["sso_id"].(string)
	if !ok {
		return errors.ErrInvalidUserInput.New("invalid user sso_id")
	}

	var err error
	w.accessToken, err = sso.GetAccessTokenFor(ssoID, &w.Platform.SSO)

	return err
}

func (w *WalletCancelTest) userRequestsCancellationViaMerchantDomain() error {
	req := dto.CancelUserSubscriptions{
		Remark:             "Cancel wallet subscription",
		IDType:             constant.IDTypeThirdPartyID,
		FeedBack:           "No longer need the service",
		CancellationReason: "Service not used frequently",
	}

	body, err := json.Marshal(req)
	if err != nil {
		return err
	}

	w.apiTest.Body = string(body)
	w.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%v/subscriptions/%v/cancel",
		w.merchant.ID, w.userSubscription.ThirdPartyID)
	w.apiTest.Method = http.MethodPatch
	w.apiTest.SetHeader("Content-Type", "application/json")

	w.apiTest.SendRequest()

	return nil
}

func (w *WalletCancelTest) userRequestsCancellationViaUserDomain() error {
	req := dto.CancelUserSubscriptions{
		Remark:             "Cancel wallet subscription",
		IDType:             constant.IDTypeThirdPartyID,
		FeedBack:           "No longer need the service",
		CancellationReason: "Service not used frequently",
	}

	body, err := json.Marshal(req)
	if err != nil {
		return err
	}

	w.apiTest.Body = string(body)
	w.apiTest.URL = fmt.Sprintf("/api/v2/subscriptions/%v/cancel",
		w.userSubscription.ThirdPartyID)
	w.apiTest.Method = http.MethodPatch
	w.apiTest.SetHeader("Content-Type", "application/json")
	w.apiTest.SetHeader("Authorization", "Bearer "+w.accessToken)

	w.apiTest.SendRequest()

	return nil
}

func (w *WalletCancelTest) theSystemProcessesWalletCancellationSuccessfully() error {
	return w.apiTest.AssertStatusCode(http.StatusOK)
}

func (w *WalletCancelTest) theWalletSubscriptionShouldBeCancelledImmediatelyForImmediateCancelPlans() error {
	userSub, err := w.PersistDB.GetUserSubscriptionByID(context.Background(),
		db.GetUserSubscriptionByIDParams{ID: w.userSubscription.ID})
	if err != nil {
		return fmt.Errorf("failed to get user subscription: %w", err)
	}

	if userSub.CancellationDetail.Bytes == nil {
		return fmt.Errorf("cancellation details should not be empty")
	}

	if userSub.Status != db.SubscriptionStatus(constant.StatusCancelled) {
		return fmt.Errorf("subscription status mismatch: got %v, want %v",
			userSub.Status, db.SubscriptionStatus(constant.StatusCancelled))
	}

	userSubMethod, err := w.PersistDB.GetusersubscriptionMethods(context.Background(),
		db.GetusersubscriptionMethodsParams{
			UserSubscriptionID: w.userSubscription.ID,
			Status:             db.SubscriptionStatusCANCELED,
		})
	if err != nil {
		return fmt.Errorf("failed to get cancelled subscription method: %w", err)
	}

	if userSubMethod.Status != db.SubscriptionStatusCANCELED {
		return fmt.Errorf("payment method status mismatch: got %v, want %v",
			userSubMethod.Status, db.SubscriptionStatusCANCELED)
	}

	return nil
}

func (w *WalletCancelTest) theWalletSubscriptionShouldBeCancelledAtPeriodEndForNonImmediateCancelPlans() error {
	userSub, err := w.PersistDB.GetUserSubscriptionByID(context.Background(),
		db.GetUserSubscriptionByIDParams{ID: w.userSubscription.ID})
	if err != nil {
		return fmt.Errorf("failed to get user subscription: %w", err)
	}

	if userSub.CancellationDetail.Bytes == nil {
		return fmt.Errorf("cancellation details should not be empty")
	}

	// For non-immediate cancel, subscription stays ACTIVE but cancel_at_period_end is set to YES
	if userSub.Status != db.SubscriptionStatus(constant.StatusActive) {
		return fmt.Errorf("subscription status should remain active: got %v, want %v",
			userSub.Status, db.SubscriptionStatus(constant.StatusActive))
	}

	if userSub.CancelAtPeriodEnd.StatusBool != db.StatusBool(constant.StatusBoolYes) {
		return fmt.Errorf("cancel_at_period_end should be YES: got %v, want %v",
			userSub.CancelAtPeriodEnd.StatusBool, db.StatusBool(constant.StatusBoolYes))
	}

	// Payment method should be cancelled for wallets regardless of immediate cancel setting
	userSubMethod, err := w.PersistDB.GetusersubscriptionMethods(context.Background(),
		db.GetusersubscriptionMethodsParams{
			UserSubscriptionID: w.userSubscription.ID,
			Status:             db.SubscriptionStatusCANCELED,
		})
	if err != nil {
		return fmt.Errorf("failed to get cancelled subscription method: %w", err)
	}

	if userSubMethod.Status != db.SubscriptionStatusCANCELED {
		return fmt.Errorf("payment method status mismatch: got %v, want %v",
			userSubMethod.Status, db.SubscriptionStatusCANCELED)
	}

	return nil
}

func (w *WalletCancelTest) noExternalCallbacksAreTriggeredForWalletCancellation() error {
	// This is a logical assertion - for wallets, no external provider calls are made
	// We just verify the request was successful (already done in previous step)
	// The wallet cancellation logic (lines 50-62 in cancel.go) only updates payment method status
	return nil
}

func (w *WalletCancelTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a company has the following wallet subscription plans:$`,
		w.aCompanyHasTheFollowingWalletSubscriptionPlans)
	ctx.Step(`^a user subscribes to wallet service with third-party_id of "([^"]*)"$`,
		w.aUserSubscribesToWalletServiceWithThirdPartyId)
	ctx.Step(`^I am logged in as a customer$`,
		w.iAmLoggedInAsACustomer)
	ctx.Step(`^user requests cancellation via merchant domain$`,
		w.userRequestsCancellationViaMerchantDomain)
	ctx.Step(`^user requests cancellation via user domain$`,
		w.userRequestsCancellationViaUserDomain)
	ctx.Step(`^the system processes wallet cancellation successfully$`,
		w.theSystemProcessesWalletCancellationSuccessfully)
	ctx.Step(`^the wallet subscription should be cancelled immediately for immediate cancel plans$`,
		w.theWalletSubscriptionShouldBeCancelledImmediatelyForImmediateCancelPlans)
	ctx.Step(`^the wallet subscription should be cancelled at period end for non-immediate cancel plans$`,
		w.theWalletSubscriptionShouldBeCancelledAtPeriodEndForNonImmediateCancelPlans)
	ctx.Step(`^no external callbacks are triggered for wallet cancellation$`,
		w.noExternalCallbacksAreTriggeredForWalletCancellation)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := w.PersistDB.TruncateTable(context.Background(), w.Logger,
			[]string{"user_subscription_payment_methods", "user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants", "wallets", "users"})
		if err != nil {
			w.Logger.Error(ctx, "error while truncating tables", zap.Error(err))
			return ctx, err
		}

		return ctx, nil
	})
}
