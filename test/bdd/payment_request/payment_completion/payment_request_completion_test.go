package payment_request

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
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

type paymentRequestCompletionTest struct {
	test.Instance
	apiTest               src.ApiTest
	pgxSeeder             seed.DB
	users                 map[string]map[string]interface{}
	currency              dto.Currency
	merchant              dto.Merchant
	currentUser           string
	accessToken           string
	createdPaymentRequest *dto.PaymentRequest
	createdPaymentIntent  *dto.PaymentIntent
	mockSSO               platform.SSO
	mockUsers             []sso.MockTable
	privateKey            *rsa.PrivateKey
	paymentMethod         dto.PaymentMethod
}

func TestPaymentRequestCompletion(t *testing.T) {
	p := &paymentRequestCompletionTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("payment-request-completion-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}

	privateKey, err := utils.PrivateKey("../../../../" + viper.GetString("private_key"))
	if err != nil {
		t.Fatalf("Failed to load private key: %v", err)
	}

	p.privateKey = privateKey
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "payment-request-completion-test",
		&src.TestOptions{
			Paths: []string{
				"feature/payment_request_completion.feature",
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

func (p *paymentRequestCompletionTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
	body, err := p.apiTest.ReadRows(users, nil, true)
	if err != nil {
		return err
	}

	var userRows []map[string]interface{}

	err = json.Unmarshal([]byte(body), &userRows)
	if err != nil {
		return err
	}

	for _, userRow := range userRows {
		userID, ok := userRow["user_id"].(string)
		if !ok {
			return fmt.Errorf("user_id is required")
		}

		firstName, ok := userRow["first_name"].(string)
		if !ok {
			return fmt.Errorf("first_name is required for user %s", userID)
		}

		lastName, ok := userRow["last_name"].(string)
		if !ok {
			return fmt.Errorf("last_name is required for user %s", userID)
		}

		middleName, ok := userRow["middle_name"].(string)
		if !ok {
			return fmt.Errorf("middle_name is required for user %s", userID)
		}

		email, ok := userRow["email"].(string)
		if !ok {
			return fmt.Errorf("email is required for user %s", userID)
		}

		phone, ok := userRow["phone_number"].(string)
		if !ok {
			return fmt.Errorf("phone_number is required for user %s", userID)
		}

		// Create user main wallet account in accounting system
		userAccount, err := p.Platform.Acc.CreateAccount(
			context.Background(), accounting_client.CreateAccountRequest{
				ParentID:      p.State.AccountingParams.UserWalletParentAccount,
				AccountHolder: userID,
				Name:          fmt.Sprintf("%s %s - Main Wallet", firstName, lastName),
				Balance:       decimal.NewFromFloat(1000.00), // Give initial balance for testing
			})
		if err != nil {
			return err
		}

		// Create user receivable account in accounting system
		userReceivableAccount, err := p.Platform.Acc.CreateAccount(
			context.Background(), accounting_client.CreateAccountRequest{
				ParentID:      p.State.AccountingParams.UserPgReceivableAccount,
				AccountHolder: userID,
				Name:          fmt.Sprintf("%s %s - Receivable", firstName, lastName),
				Balance:       decimal.Zero,
			})
		if err != nil {
			return err
		}

		uID := uuid.New()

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
			AccessToken:  fmt.Sprintf("access-token-for-%s", userID),
			RefreshToken: fmt.Sprintf("refresh-token-for-%s", userID),
			IDToken:      fmt.Sprintf("id-token-for-%s", userID),
			Code:         fmt.Sprintf("code-for-%s", userID),
			RedirectURI:  fmt.Sprintf("redirect-uri-for-%s", userID),
		}

		if err := seeds.CreateUsers(p.PersistDB.Pool, seeds.UserInfo{
			ID:         uID,
			FirstName:  firstName,
			MiddleName: middleName,
			LastName:   lastName,
			Email:      email,
			Phone:      phone,
			Gender:     "UNSPECIFIED",
			UserName:   userID,
			Password:   fmt.Sprintf("password_for_%s", userID),
		}, p.Logger, fmt.Sprintf("sso_%s", p.DBName)); err != nil {
			return err
		}

		p.mockUsers = append(p.mockUsers, mockUser)

		p.users[userID] = map[string]interface{}{
			"id":                      uuid.NewString(),
			"sso_id":                  uID.String(),
			"wallet_id":               userAccount.Data.ID,
			"pg_receivable_wallet_id": userReceivableAccount.Data.ID,
			"status":                  string(constant.StatusActive),
		}

		err = p.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           p.users[userID],
		})
		if err != nil {
			p.Logger.Error(context.Background(), "failed to seed user", zap.Error(err))
			return err
		}
	}

	p.mockSSO = sso.InitMockSSO(p.mockUsers, viper.GetString("service.sso.client_id"), p.privateKey, p.Logger)
	p.Platform.SSO = p.mockSSO

	return nil
}

func (p *paymentRequestCompletionTest) merchantsAreAvailable(merchant *godog.Table) error {
	body, err := p.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &p.merchant)
	if err != nil {
		return err
	}

	p.merchant.ID = uuid.New()
	if err := p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           p.merchant,
	}); err != nil {
		return err
	}

	if _, err := p.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  p.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	// Seed payment method data
	p.paymentMethod = dto.PaymentMethod{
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

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data:           p.paymentMethod,
	})
	if err != nil {
		p.Logger.Error(context.Background(),
			"error unable to seed test payment method", zap.Error(err))

		return err
	}

	p.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	return p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           p.currency,
	})
}

func (p *paymentRequestCompletionTest) iAmAuthenticatedAsUser(userID string) error {
	user, exists := p.users[userID]
	if !exists {
		return fmt.Errorf("user %s not found", userID)
	}

	p.currentUser = userID

	uID, ok := user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id for user %s", userID)
	}

	token, err := sso.GetAccessTokenFor(uID, &p.Platform.SSO)
	if err != nil {
		return err
	}

	p.accessToken = token

	_, err = p.Module.Auth.HandleSession(context.Background(), uID, dto.ClientInfo{
		DeviceFingerprint: "test-device-fingerprint",
	})

	return err
}

func (p *paymentRequestCompletionTest) iHaveCreatedAPaymentRequestToForAmountWithNote(
	payerUserID,
	amountStr,
	note string) error {
	amount, err := decimal.NewFromString(amountStr)
	if err != nil {
		return fmt.Errorf("invalid amount %s: %v", amountStr, err)
	}

	requesterData, exists := p.users[p.currentUser]
	if !exists {
		return fmt.Errorf("current user %s not found", p.currentUser)
	}

	payerData, exists := p.users[payerUserID]
	if !exists {
		return fmt.Errorf("payer user %s not found", payerUserID)
	}

	requesterSsoID, ok := requesterData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id for requester %s", p.currentUser)
	}

	payerSsoID, ok := payerData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id for payer %s", payerUserID)
	}

	paymentRequest := &dto.PaymentRequest{
		ID:          uuid.New(),
		RequesterID: requesterSsoID,
		PayerID:     payerSsoID,
		Amount:      amount,
		CurrencyID:  p.currency.ID,
		Note:        note,
		Status:      dto.PaymentRequestStatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_requests",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":           paymentRequest.ID,
			"requester_id": paymentRequest.RequesterID,
			"payer_id":     paymentRequest.PayerID,
			"amount":       paymentRequest.Amount,
			"currency_id":  paymentRequest.CurrencyID,
			"note":         paymentRequest.Note,
			"status":       string(paymentRequest.Status),
			"created_at":   paymentRequest.CreatedAt,
			"updated_at":   paymentRequest.UpdatedAt,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to seed payment request: %v", err)
	}

	p.createdPaymentRequest = paymentRequest

	return nil
}

func (p *paymentRequestCompletionTest) iHaveAcceptedThePaymentRequestCreatingAPaymentIntent() error {
	if p.createdPaymentRequest == nil {
		return fmt.Errorf("no payment request created")
	}

	payerUser, exists := p.users[p.currentUser]
	if !exists {
		return fmt.Errorf("current user %s not found", p.currentUser)
	}

	payerSsoID, ok := payerUser["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id for payer %s", p.currentUser)
	}

	userDetail := dto.UserDetail{
		SsoID: payerSsoID,
	}

	var ctx = context.WithValue(
		context.Background(),
		constant.ContextKey("x-user"),
		&userDetail,
	)

	paymentIntent, err := p.Module.PaymentRequest.AcceptPaymentRequest(
		ctx, p.createdPaymentRequest.ID.String(), dto.AcceptPaymentRequest{
			ReturnURL: "http://localhost:3000/callback",
		})
	if err != nil {
		return fmt.Errorf("failed to accept payment request: %v", err)
	}

	p.createdPaymentIntent = paymentIntent

	if _, err := p.PersistDB.UpdatePaymentIntent(context.Background(), db.UpdatePaymentIntentParams{
		ID:     paymentIntent.ID,
		Status: db.NullPaymentStatus{PaymentStatus: db.PaymentStatusPROCESSING, Valid: true},
		Extra:  utils.MapJSONOrNull(nil),
	}); err != nil {
		return err
	}

	return nil
}

func (p *paymentRequestCompletionTest) thePaymentProviderSendsSuccessfulCallbackForThePaymentIntent() error {
	if p.createdPaymentIntent == nil {
		return fmt.Errorf("no payment intent created")
	}

	confirmation := dto.WebPaymentConfirmation{
		PaymentID:              p.createdPaymentIntent.ID,
		PaymentMethodName:      constant.Telebirr,
		UniqueRefNo:            uuid.NewString(),
		PaymentProviderAccount: p.State.AccountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}

	_, err := p.Module.PaymentIntent.ProcessProviderCallback(context.Background(), confirmation)
	if err != nil {
		return fmt.Errorf("failed to process successful callback: %v", err)
	}

	return nil
}

func (p *paymentRequestCompletionTest) thePaymentProviderSendsFailedCallbackForThePaymentIntent() error {
	if p.createdPaymentIntent == nil {
		return fmt.Errorf("no payment intent created")
	}

	confirmation := dto.WebPaymentConfirmation{
		PaymentID:              p.createdPaymentIntent.ID,
		PaymentMethodName:      constant.Telebirr,
		UniqueRefNo:            uuid.NewString(),
		PaymentProviderAccount: p.State.AccountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolNO,
		ReasonFailed:           "Payment failed at provider",
		TransTime:              time.Now().Format(time.RFC3339),
	}

	_, err := p.Module.PaymentIntent.ProcessProviderCallback(context.Background(), confirmation)
	if err != nil {
		return fmt.Errorf("failed to process failed callback: %v", err)
	}

	return nil
}

func (p *paymentRequestCompletionTest) thePaymentRequestStatusShouldBe(expectedStatus string) error {
	if p.createdPaymentRequest == nil {
		return fmt.Errorf("no payment request created")
	}

	paymentRequest, err := p.PersistDB.GetPaymentRequestByID(context.Background(), p.createdPaymentRequest.ID)
	if err != nil {
		return fmt.Errorf("failed to get payment request: %v", err)
	}

	actualStatus := string(paymentRequest.Status)
	if actualStatus != expectedStatus {
		return fmt.Errorf("expected payment request status %s, got %s", expectedStatus, actualStatus)
	}

	return nil
}

func (p *paymentRequestCompletionTest) thePaymentIntentStatusShouldBe(expectedStatus string) error {
	if p.createdPaymentIntent == nil {
		return fmt.Errorf("no payment intent created")
	}

	paymentIntent, err := p.PersistDB.GetPaymentIntentDetail(context.Background(), db.GetPaymentIntentDetailParams{
		ID: p.createdPaymentIntent.ID,
	})
	if err != nil {
		return fmt.Errorf("failed to get payment intent: %v", err)
	}

	actualStatus := string(paymentIntent.Status)
	if actualStatus != expectedStatus {
		return fmt.Errorf("expected payment intent status %s, got %s", expectedStatus, actualStatus)
	}

	return nil
}

func (p *paymentRequestCompletionTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		p.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})

	ctx.Step(`^I am registered on the system:$`, p.iAmRegisteredOnTheSystem)
	ctx.Step(`^merchants are available:$`, p.merchantsAreAvailable)
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, p.iAmAuthenticatedAsUser)
	ctx.Step(
		`^I have created a payment request to "([^"]*)" for amount "([^"]*)" with note "([^"]*)"$`,
		p.iHaveCreatedAPaymentRequestToForAmountWithNote)
	ctx.Step(`^I have accepted the payment request creating a payment intent$`,
		p.iHaveAcceptedThePaymentRequestCreatingAPaymentIntent)
	ctx.Step(`^the payment provider sends successful callback for the payment intent$`,
		p.thePaymentProviderSendsSuccessfulCallbackForThePaymentIntent)
	ctx.Step(`^the payment provider sends failed callback for the payment intent$`,
		p.thePaymentProviderSendsFailedCallbackForThePaymentIntent)
	ctx.Step(`^the payment request status should be "([^"]*)"$`, p.thePaymentRequestStatusShouldBe)
	ctx.Step(`^the payment intent status should be "([^"]*)"$`, p.thePaymentIntentStatusShouldBe)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := p.PersistDB.TruncateTable(context.Background(), p.Logger, []string{
			"payment_requests", "payment_intents", "users", "currencies", "merchants", "wallets", "payment_methods",
		})
		if err != nil {
			return ctx, err
		}

		p.users = make(map[string]map[string]interface{})
		p.currentUser = ""
		p.accessToken = ""
		p.createdPaymentRequest = nil
		p.createdPaymentIntent = nil
		p.mockUsers = make([]sso.MockTable, 0)
		p.mockSSO = nil

		return ctx, nil
	})
}
