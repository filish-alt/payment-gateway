package payment_request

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

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type createPaymentRequestTest struct {
	test.Instance
	apiTest               src.ApiTest
	pgxSeeder             seed.DB
	users                 map[string]map[string]interface{}
	currency              dto.Currency
	merchant              dto.Merchant
	currentUser           string
	accessToken           string
	createdPaymentRequest *dto.PaymentRequest
	mockSSO               platform.SSO
	mockUsers             []sso.MockTable
	privateKey            *rsa.PrivateKey
	branch                dto.Branch
}

func TestCreatePaymentRequest(t *testing.T) {
	p := &createPaymentRequestTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("create-payment-request-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}

	// Load private key for mock SSO
	privateKey, err := utils.PrivateKey("../../../../" + viper.GetString("private_key"))
	if err != nil {
		t.Fatalf("Failed to load private key: %v", err)
	}

	p.privateKey = privateKey
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "create-payment-request-test",
		&src.TestOptions{
			Paths: []string{
				"feature/create_payment_request.feature",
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

// Background steps
func (b *createPaymentRequestTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
	body, err := b.apiTest.ReadRows(users, nil, true)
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

		walletID, ok := userRow["wallet_id"].(string)
		if !ok {
			return fmt.Errorf("wallet_id is required for user %s", userID)
		}

		uID := uuid.New()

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
			AccessToken:  fmt.Sprintf("access-token-for-%s", userID),
			RefreshToken: fmt.Sprintf("refresh-token-for-%s", userID),
			IDToken:      fmt.Sprintf("id-token-for-%s", userID),
			Code:         fmt.Sprintf("code-for-%s", userID),
			RedirectURI:  fmt.Sprintf("redirect-uri-for-%s", userID),
		}

		if err := seeds.CreateUsers(b.PersistDB.Pool, seeds.UserInfo{
			ID:         uID,
			FirstName:  firstName,
			MiddleName: middleName,
			LastName:   lastName,
			Email:      email,
			Phone:      phone,
			Gender:     "UNSPECIFIED",
			UserName:   userID,
			Password:   fmt.Sprintf("password_for_%s", userID),
		}, b.Logger, fmt.Sprintf("sso_%s", b.DBName)); err != nil {
			return err
		}

		b.mockUsers = append(b.mockUsers, mockUser)

		// Store user data for database seeding
		b.users[userID] = map[string]interface{}{
			"id":                      uuid.NewString(),
			"sso_id":                  uID.String(),
			"wallet_id":               walletID,
			"pg_receivable_wallet_id": walletID + "-receivable",
			"status":                  string(constant.StatusActive),
		}

		// Seed user in payment gateway database
		err = b.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           b.users[userID],
		})
		if err != nil {
			b.Logger.Error(context.Background(), "failed to seed user", zap.Error(err))
			return err
		}
	}

	// Initialize mock SSO with the created users
	b.mockSSO = sso.InitMockSSO(b.mockUsers, viper.GetString("service.sso.client_id"), b.privateKey, b.Logger)

	// Replace the platform SSO with our mock
	b.Platform.SSO = b.mockSSO

	return nil
}

func (b *createPaymentRequestTest) merchantsAreAvailable(merchant *godog.Table) error {
	body, err := b.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &b.merchant)
	if err != nil {
		return err
	}

	b.merchant.ID = uuid.New()
	if err := b.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           b.merchant,
	}); err != nil {
		return err
	}

	if _, err := b.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  b.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	//test currency data
	b.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	err = b.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           b.currency,
	})
	if err != nil {
		return err
	}

	if err := b.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: b.merchant.ID.String(),
		DomainID:   b.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}

	//seed test branch data
	b.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         b.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}

	err = b.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           b.branch,
	})
	if err != nil {
		return err
	}

	return nil
}

// Authentication steps
func (b *createPaymentRequestTest) iAmAuthenticatedAsUser(userID string) error {
	user, exists := b.users[userID]
	if !exists {
		return fmt.Errorf("user %s not found", userID)
	}

	b.currentUser = userID

	uID, ok := user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	token, err := sso.GetAccessTokenFor(uID, &b.Platform.SSO)
	if err != nil {
		return fmt.Errorf("failed to get access token: %v", err)
	}

	b.accessToken = token

	_, err = b.Module.Auth.HandleSession(context.Background(), uID, dto.ClientInfo{
		DeviceFingerprint: "test-device-fingerprint",
	})

	return err
}

// Payment request creation steps
func (b *createPaymentRequestTest) iCreateAPaymentRequestWith(requestDetails *godog.Table) error {
	body, err := b.apiTest.ReadRow(requestDetails, nil, true)
	if err != nil {
		return err
	}

	var requestData map[string]interface{}

	err = json.Unmarshal([]byte(body), &requestData)
	if err != nil {
		return err
	}

	// Build the request body
	requestBody := map[string]interface{}{}

	payerIDStr, ok := requestData["payer_id"].(string)
	if !ok || payerIDStr == "" {
		// Do nothing if payer_id is not present or empty
	} else if payerIDStr == "non-existent" {
		requestBody["payer_id"] = "non-existent-user-id"
	} else {
		payerUser, exists := b.users[payerIDStr]
		if !exists {
			return fmt.Errorf("payer user %s not found", payerIDStr)
		}

		ssoID, ok := payerUser["sso_id"].(string)
		if !ok {
			return fmt.Errorf("sso_id type assertion failed for payer user %s", payerIDStr)
		}

		requestBody["payer_id"] = ssoID
	}

	if amountStr, ok := requestData["amount"].(string); ok && amountStr != "" {
		if amount, err := decimal.NewFromString(amountStr); err == nil {
			requestBody["amount"] = amount
		} else {
			return fmt.Errorf("invalid amount format: %s", amountStr)
		}
	}

	if expiresAtStr, ok := requestData["expires_at"].(string); ok && expiresAtStr != "" {
		if expiresAt, err := time.Parse(time.RFC3339, expiresAtStr); err == nil {
			requestBody["expires_at"] = expiresAt.Format(time.RFC3339)
		} else {
			return fmt.Errorf("invalid expires_at format: %s", expiresAtStr)
		}
	}

	if note, ok := requestData["note"].(string); ok {
		requestBody["note"] = note
	}

	if currencyCode, ok := requestData["currency_code"].(string); ok && currencyCode != "" {
		requestBody["currency_id"] = b.currency.ID
	}

	js, err := json.Marshal(requestBody)
	if err != nil {
		panic(err)
	}

	b.apiTest.Body = string(js)
	b.apiTest.Method = http.MethodPost
	b.apiTest.URL = "/api/v2/payment-requests"
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)

	b.apiTest.SendRequest()

	return nil
}

func (b *createPaymentRequestTest) thePaymentRequestShouldBeCreatedSuccessfully() error {
	if err := b.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	var paymentRequest dto.PaymentRequest
	if err := b.apiTest.UnmarshalResponseBodyPath("data", &paymentRequest); err != nil {
		return err
	}

	b.createdPaymentRequest = &paymentRequest

	return nil
}

// Validation steps for payment request
func (b *createPaymentRequestTest) theRequestShouldHaveStatus(expectedStatus string) error {
	if b.createdPaymentRequest == nil {
		return fmt.Errorf("no request response available")
	}

	if string(b.createdPaymentRequest.Status) != expectedStatus {
		return fmt.Errorf("expected status %s, got %s", expectedStatus, b.createdPaymentRequest.Status)
	}

	return nil
}

func (b *createPaymentRequestTest) theRequestAmountShouldBe(expectedAmount string) error {
	if b.createdPaymentRequest == nil {
		return fmt.Errorf("no request response available")
	}

	expectedAmountDecimal, err := decimal.NewFromString(expectedAmount)
	if err != nil {
		return fmt.Errorf("invalid expected amount: %v", err)
	}

	if !b.createdPaymentRequest.Amount.Equal(expectedAmountDecimal) {
		return fmt.Errorf("expected amount %s, got %s", expectedAmount, b.createdPaymentRequest.Amount.String())
	}

	return nil
}

func (b *createPaymentRequestTest) theRequestNoteShouldBe(expectedNote string) error {
	if b.createdPaymentRequest == nil {
		return fmt.Errorf("no request response available")
	}

	if b.createdPaymentRequest.Note != expectedNote {
		return fmt.Errorf("expected note '%s', got '%s'", expectedNote, b.createdPaymentRequest.Note)
	}

	return nil
}

func (b *createPaymentRequestTest) theRequesterShouldBe(expectedRequester string) error {
	if b.createdPaymentRequest == nil {
		return fmt.Errorf("no request response available")
	}

	user, ok := b.users[expectedRequester]
	if !ok {
		return fmt.Errorf("user not found")
	}

	ssoID, ok := user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso_id type assertion failed for user %s", expectedRequester)
	}

	if b.createdPaymentRequest.RequesterID != ssoID {
		return fmt.Errorf("expected requester %s, got %s", expectedRequester, b.createdPaymentRequest.RequesterID)
	}

	return nil
}

func (b *createPaymentRequestTest) theRequestPayerShouldBe(expectedPayer string) error {
	if b.createdPaymentRequest == nil {
		return fmt.Errorf("no request response available")
	}

	user, ok := b.users[expectedPayer]
	if !ok {
		return fmt.Errorf("user not found")
	}

	ssoID, ok := user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso_id type assertion failed for user %s", expectedPayer)
	}

	if b.createdPaymentRequest.PayerID != ssoID {
		return fmt.Errorf("expected payer %s, got %s", expectedPayer, b.createdPaymentRequest.PayerID)
	}

	return nil
}

// Error validation steps
func (b *createPaymentRequestTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *createPaymentRequestTest) iShouldGetErrorMessage(expectedMessage string) error {
	return b.apiTest.AssertStringValueOnPathInResponse("error.message", expectedMessage)
}

func (b *createPaymentRequestTest) iShouldGetFieldErrorMessage(expectedMessage string) error {
	return b.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedMessage)
}

func (b *createPaymentRequestTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		b.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, b.iAmRegisteredOnTheSystem)
	ctx.Step(`^merchants are available:$`, b.merchantsAreAvailable)

	// Authentication steps
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, b.iAmAuthenticatedAsUser)

	// Payment request creation steps
	ctx.Step(`^I create a payment request with:$`, b.iCreateAPaymentRequestWith)
	ctx.Step(`^the payment request should be created successfully$`, b.thePaymentRequestShouldBeCreatedSuccessfully)

	// Payment request validation steps
	ctx.Step(`^the request should have status "([^"]*)"$`, b.theRequestShouldHaveStatus)
	ctx.Step(`^the request amount should be "([^"]*)"$`, b.theRequestAmountShouldBe)
	ctx.Step(`^the request note should be "([^"]*)"$`, b.theRequestNoteShouldBe)
	ctx.Step(`^the requester should be "([^"]*)"$`, b.theRequesterShouldBe)
	ctx.Step(`^the request payer should be "([^"]*)"$`, b.theRequestPayerShouldBe)

	// Error validation steps
	ctx.Step(`^the request should fail with status code (\d+)$`, b.theRequestShouldFailWithStatusCode)
	ctx.Step(`^I should get error message "([^"]*)"$`, b.iShouldGetErrorMessage)
	ctx.Step(`^I should get field error message "([^"]*)"$`, b.iShouldGetFieldErrorMessage)

	ctx.After(
		func(
			ctx context.Context,
			_ *godog.Scenario,
			_ error,
		) (context.Context, error) {
			err := b.PersistDB.TruncateTable(context.Background(), b.Logger,
				[]string{
					"payment_requests",
					"bill_share_participants",
					"bill_shares",
					"payment_intents",
					"customers",
					"wallets",
					"merchants",
					"users",
					"currencies",
				})
			if err != nil {
				b.Logger.Error(ctx, "error while truncating tables")
				return ctx, err
			}

			// Reset test state
			b.users = make(map[string]map[string]interface{})
			b.currentUser = ""
			b.accessToken = ""
			b.createdPaymentRequest = nil
			b.mockUsers = make([]sso.MockTable, 0)
			b.mockSSO = nil

			return ctx, nil
		})
}
