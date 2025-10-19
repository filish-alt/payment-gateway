package topupcallback

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/platform"
	"paymentgateway/platform/utils"
	"paymentgateway/test"
	"paymentgateway/test/seeds"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type topupCallbackTest struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	user          dto.UserDetail
	paymentIntent *dto.PaymentIntent
	currency      dto.Currency
	paymentMethod dto.PaymentMethod
	config        db.AddConfigRow
	mockSSO       platform.SSO
	mockUsers     []sso.MockTable
	privateKey    *rsa.PrivateKey
	walletBalance float64
}

func TestTopupCallback(t *testing.T) {
	tc := &topupCallbackTest{
		mockUsers:     make([]sso.MockTable, 0),
		walletBalance: 1000,
	}
	instance, cleanDB := test.Initiate("../../../../../")
	tc.Instance = instance
	tc.Logger.Named("topup-callback-test")
	tc.pgxSeeder = &test.PgxSeeder{
		DB: tc.Conn,
	}

	// Load private key for mock SSO
	privateKey, err := utils.PrivateKey("../../../../../" + viper.GetString("private_key"))
	if err != nil {
		t.Fatalf("Failed to load private key: %v", err)
	}

	tc.privateKey = privateKey
	tc.apiTest.InitializeServer(tc.Server)

	tc.apiTest.RunTest(t, "topup callback test",
		&src.TestOptions{
			Paths: []string{
				"features/topup_callback.feature",
			},
		},
		tc.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (tc *topupCallbackTest) aUserHasBeenRegisteredInTheSystem(userTable *godog.Table) error {
	body, err := tc.apiTest.ReadRow(userTable, nil, true)
	if err != nil {
		return err
	}

	var userData map[string]interface{}

	err = json.Unmarshal([]byte(body), &userData)
	if err != nil {
		tc.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to user model", zap.Error(err))

		return err
	}

	// Extract user info
	firstName, ok := userData["first_name"].(string)
	if !ok {
		return fmt.Errorf("invalid first_name type")
	}

	lastName, ok := userData["last_name"].(string)
	if !ok {
		return fmt.Errorf("invalid last_name type")
	}

	middleName := ""
	if val, ok := userData["middle_name"].(string); ok {
		middleName = val
	}

	email, ok := userData["email"].(string)
	if !ok {
		return fmt.Errorf("invalid email type")
	}

	phone, ok := userData["phone"].(string)
	if !ok {
		return fmt.Errorf("invalid phone type")
	}

	uID := uuid.New()

	// Create user main wallet account in accounting system
	userAccount, err := tc.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      tc.State.AccountingParams.UserWalletParentAccount,
			AccountHolder: uID.String(),
			Name:          fmt.Sprintf("%s %s - Main Wallet", firstName, lastName),
			Balance:       decimal.NewFromFloat(tc.walletBalance), // Give initial balance for testing
		})
	if err != nil {
		return err
	}

	// Create user receivable account in accounting system
	userReceivableAccount, err := tc.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      tc.State.AccountingParams.UserPgReceivableAccount,
			AccountHolder: uID.String(),
			Name:          fmt.Sprintf("%s %s - Receivable", firstName, lastName),
			Balance:       decimal.Zero,
		})
	if err != nil {
		return err
	}

	// Create mock SSO user
	mockUser := sso.MockTable{
		UserInfo: dto.UserInfo{
			Sub:            uID.String(),
			ID:             uID.String(),
			FirstName:      firstName,
			MiddleName:     middleName,
			LastName:       lastName,
			Email:          email,
			Phone:          phone,
			Gender:         "UNSPECIFIED",
			ProfilePicture: "",
		},
		AccessToken:  fmt.Sprintf("access-token-for-%s", uID),
		RefreshToken: fmt.Sprintf("refresh-token-for-%s", uID),
		IDToken:      fmt.Sprintf("id-token-for-%s", uID),
		Code:         fmt.Sprintf("code-for-%s", uID),
		RedirectURI:  fmt.Sprintf("redirect-uri-for-%s", uID),
	}

	// Create SSO user using seeds
	if err := seeds.CreateUsers(tc.PersistDB.Pool, seeds.UserInfo{
		ID:         uID,
		FirstName:  firstName,
		MiddleName: middleName,
		LastName:   lastName,
		Email:      email,
		Phone:      phone,
		Gender:     "UNSPECIFIED",
		UserName:   uID.String(),
		Password:   fmt.Sprintf("password_for_%s", uID.String()),
	}, tc.Logger, fmt.Sprintf("sso_%s", tc.DBName)); err != nil {
		return err
	}

	tc.mockUsers = append(tc.mockUsers, mockUser)

	// Initialize mock SSO with the created user
	tc.mockSSO = sso.InitMockSSO(tc.mockUsers, viper.GetString("service.sso.client_id"), tc.privateKey, tc.Logger)

	// Replace the platform SSO with our mock
	tc.Platform.SSO = tc.mockSSO

	// Create user DTO with provided wallet ID from feature file
	tc.user = dto.UserDetail{
		ID:    uuid.New(),
		SsoID: uID.String(),
		UserInfo: dto.UserInfo{
			FirstName: firstName,
			LastName:  lastName,
			Phone:     phone,
			Email:     email,
		},
		WalletID:             userAccount.Data.ID,
		PGReceivableWalletID: userReceivableAccount.Data.ID,
		Status: func() constant.Status {
			if status, ok := userData["status"].(string); ok {
				return constant.Status(status)
			}

			return constant.StatusActive
		}(),
	}

	// Seed local user data with reference to SSO user
	err = tc.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                      tc.user.ID,
			"sso_id":                  tc.user.SsoID,
			"wallet_id":               userAccount.Data.ID,
			"pg_receivable_wallet_id": userReceivableAccount.Data.ID,
			"status":                  tc.user.Status,
		},
	})
	if err != nil {
		tc.Logger.Error(context.Background(),
			"error unable to seed test user", zap.Error(err))

		return err
	}

	// Seed currency data
	tc.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	err = tc.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           tc.currency,
	})
	if err != nil {
		tc.Logger.Error(context.Background(),
			"error unable to seed test currency", zap.Error(err))

		return err
	}

	// Seed payment method data
	tc.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "telebirrWallet",
		Name:                     constant.Telebirr,
		Logo:                     "telebirr_logo.png",
		Status:                   constant.StatusActive,
		WebSupport:               constant.StatusBoolYes,
		BillSupport:              constant.StatusBoolYes,
		RecurringSupport:         constant.StatusBoolYes,
		RequirePaymentInitiation: constant.StatusBoolNO,
		PayoutSupport:            constant.StatusBoolYes,
		RequireAccount:           constant.StatusBoolNO,
	}

	err = tc.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data:           tc.paymentMethod,
	})
	if err != nil {
		tc.Logger.Error(context.Background(),
			"error unable to seed test payment method", zap.Error(err))

		return err
	}

	// Add system config
	tc.config, err = tc.PersistDB.AddConfig(context.Background(), db.AddConfigParams{
		MinPayout:  decimal.NewFromInt(10),
		MaxPayout:  decimal.NewFromInt(1000000),
		Tax:        decimal.NewFromInt(10),
		Vat:        decimal.NewFromInt(10),
		ServiceFee: decimal.NewFromInt(5),
	})
	if err != nil {
		return err
	}

	return nil
}

func (tc *topupCallbackTest) thereIsATopupPaymentIntent(paymentTable *godog.Table) error {
	body, err := tc.apiTest.ReadRow(paymentTable, nil, true)
	if err != nil {
		return err
	}

	var paymentData map[string]interface{}

	err = json.Unmarshal([]byte(body), &paymentData)
	if err != nil {
		return err
	}

	a, ok := paymentData["amount"].(string)
	if !ok {
		return fmt.Errorf("invalid amount")
	}

	amount, err := decimal.NewFromString(a)
	if err != nil {
		return err
	}

	tc.paymentIntent = &dto.PaymentIntent{
		ID:            uuid.New(),
		PaymentType:   constant.PaymentTypeTopUp,
		Status:        constant.StatusProcessing,
		Amount:        amount,
		CurrencyID:    tc.currency.ID,
		Description:   "wallet topup",
		PayerUserID:   tc.user.SsoID,
		BillRefNO:     uuid.NewString(),
		ConfigVersion: tc.config.Version,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// Seed payment intent
	err = tc.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":             tc.paymentIntent.ID,
			"payment_type":   tc.paymentIntent.PaymentType,
			"status":         tc.paymentIntent.Status,
			"amount":         tc.paymentIntent.Amount,
			"currency_id":    tc.paymentIntent.CurrencyID,
			"description":    tc.paymentIntent.Description,
			"payer_user_id":  tc.paymentIntent.PayerUserID,
			"bill_ref_no":    tc.paymentIntent.BillRefNO,
			"config_version": tc.paymentIntent.ConfigVersion,
			"split_bill":     constant.StatusBoolNO,
		},
	})
	if err != nil {
		tc.Logger.Error(context.Background(),
			"error unable to seed payment intent", zap.Error(err))

		return err
	}

	return nil
}

func (tc *topupCallbackTest) thePaymentProviderSendsSuccessfulTopupCallback() error {
	// Create successful callback confirmation
	confirmation := dto.WebPaymentConfirmation{
		PaymentID:              tc.paymentIntent.ID,
		PaymentMethodName:      constant.Telebirr,
		UniqueRefNo:            uuid.NewString(),
		PaymentProviderAccount: tc.State.AccountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}

	// Process the callback through the payment intent module
	_, err := tc.Module.PaymentIntent.ProcessProviderCallback(context.Background(), confirmation)

	return err
}

func (tc *topupCallbackTest) thePaymentProviderSendsFailedTopupCallback() error {
	// Create failed callback confirmation
	confirmation := dto.WebPaymentConfirmation{
		PaymentID:              tc.paymentIntent.ID,
		PaymentMethodName:      constant.Telebirr,
		UniqueRefNo:            uuid.NewString(),
		PaymentProviderAccount: tc.State.AccountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolNO,
		ReasonFailed:           "Payment failed at provider",
		TransTime:              time.Now().Format(time.RFC3339),
	}

	// Process the callback through the payment intent module
	_, err := tc.Module.PaymentIntent.ProcessProviderCallback(context.Background(), confirmation)

	return err
}

func (tc *topupCallbackTest) theTopupCallbackShouldBeProcessedSuccessfully() error {
	// Verify payment intent status is updated
	pi, err := tc.PersistDB.GetPaymentIntentDetail(context.Background(), db.GetPaymentIntentDetailParams{
		ID:         tc.paymentIntent.ID,
		MerchantID: sql.UUIDOrNull(uuid.Nil),
	})
	if err != nil {
		return err
	}

	if pi.Status != db.PaymentStatus(constant.StatusSucceeded) {
		return fmt.Errorf("expected payment status to be SUCCEEDED, got %s", pi.Status)
	}

	return nil
}
func (tc *topupCallbackTest) thePaymentIntentStatusShouldBe(expectedStatus string) error {
	pi, err := tc.PersistDB.GetPaymentIntentDetail(context.Background(), db.GetPaymentIntentDetailParams{
		ID:         tc.paymentIntent.ID,
		MerchantID: sql.UUIDOrNull(uuid.Nil),
	})
	if err != nil {
		return err
	}

	if string(pi.Status) != expectedStatus {
		return fmt.Errorf("expected payment status to be %s, got %s", expectedStatus, pi.Status)
	}

	return nil
}
func (tc *topupCallbackTest) theTopupCallbackShouldBeProcessedForFailure() error {
	// Verify payment intent status is updated to failed
	pi, err := tc.PersistDB.GetPaymentIntentDetail(context.Background(), db.GetPaymentIntentDetailParams{
		ID:         tc.paymentIntent.ID,
		MerchantID: sql.UUIDOrNull(uuid.Nil),
	})
	if err != nil {
		return err
	}

	if pi.Status != db.PaymentStatus(constant.StatusFailed) {
		return fmt.Errorf("expected payment status to be FAILED, got %s", pi.Status)
	}

	return nil
}

func (tc *topupCallbackTest) theUserWalletShouldBeCreditedWithTheTopupAmount() error {
	acc, err := tc.Platform.Acc.GetAccount(context.Background(), tc.user.WalletID)
	if err != nil {
		return err
	}

	if !acc.Data.Balance.Equal(tc.paymentIntent.Amount.Add(decimal.NewFromFloat(tc.walletBalance))) {
		return fmt.Errorf("account not creadited correctly")
	}

	return nil
}

func (tc *topupCallbackTest) theUserWalletShouldNotBeCredited() error {
	acc, err := tc.Platform.Acc.GetAccount(context.Background(), tc.user.WalletID)
	if err != nil {
		return err
	}

	if !acc.Data.Balance.Equal(decimal.NewFromFloat(tc.walletBalance)) {
		return fmt.Errorf("account not creadited correctly")
	}

	return nil
}

func (tc *topupCallbackTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		tc.apiTest.Method = http.MethodPost
		tc.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	ctx.Step(`^a user has been registered in the system:$`,
		tc.aUserHasBeenRegisteredInTheSystem)
	ctx.Step(`^there is a topup payment intent:$`,
		tc.thereIsATopupPaymentIntent)
	ctx.Step(`^the payment provider sends successful topup callback$`,
		tc.thePaymentProviderSendsSuccessfulTopupCallback)
	ctx.Step(`^the payment provider sends failed topup callback$`,
		tc.thePaymentProviderSendsFailedTopupCallback)
	ctx.Step(`^the topup callback should be processed successfully$`,
		tc.theTopupCallbackShouldBeProcessedSuccessfully)
	ctx.Step(`^the topup callback should be processed for failure$`,
		tc.theTopupCallbackShouldBeProcessedForFailure)
	ctx.Step(`^the payment intent status should be "([^"]*)"$`,
		tc.thePaymentIntentStatusShouldBe)
	ctx.Step(`^the user wallet should be credited with the topup amount$`,
		tc.theUserWalletShouldBeCreditedWithTheTopupAmount)
	ctx.Step(`^the user wallet should not be credited$`,
		tc.theUserWalletShouldNotBeCredited)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := tc.PersistDB.TruncateTable(context.Background(), tc.Logger,
			[]string{"payment_intents", "currencies",
				"payment_methods", "users", "configs"})
		if err != nil {
			tc.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		// Reset state
		tc.paymentIntent = nil
		tc.mockUsers = make([]sso.MockTable, 0)
		tc.mockSSO = nil

		return ctx, nil
	})
}
