package direct_transfer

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

type createMoneyRequestTest struct {
	test.Instance
	apiTest         src.ApiTest
	pgxSeeder       seed.DB
	users           map[string]map[string]interface{}
	currency        dto.Currency
	merchant        dto.Merchant
	currentUser     string
	accessToken     string
	createdTransfer *dto.MoneyRequest
	mockSSO         platform.SSO
	mockUsers       []sso.MockTable
	privateKey      *rsa.PrivateKey
	branch          dto.Branch
}

func TestCreateMoneyRequest(t *testing.T) {
	p := &createMoneyRequestTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("create-money-transfer-test")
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
	p.apiTest.RunTest(t, "create-money-transfer-test",
		&src.TestOptions{
			Paths: []string{
				"feature/create_money_request.feature",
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
func (b *createMoneyRequestTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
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
		}, b.Logger); err != nil {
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

func (b *createMoneyRequestTest) merchantsAreAvailable(merchant *godog.Table) error {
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
func (b *createMoneyRequestTest) iAmAuthenticatedAsUser(userID string) error {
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

// Money request creation steps
func (b *createMoneyRequestTest) iCreateAMoneyRequestWith(requestDetails *godog.Table) error {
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

	fromUserIDStr, ok := requestData["from_user_id"].(string)
	if !ok || fromUserIDStr == "" {
		// Do nothing if from_user_id is not present or empty
	} else if fromUserIDStr == "non-existent" {
		requestBody["from_user_id"] = "non-existent-user-id"
	} else {
		fromUser, exists := b.users[fromUserIDStr]
		if !exists {
			return fmt.Errorf("from user %s not found", fromUserIDStr)
		}

		ssoID, ok := fromUser["sso_id"].(string)
		if !ok {
			return fmt.Errorf("sso_id type assertion failed for from user %s", fromUserIDStr)
		}

		requestBody["from_user_id"] = ssoID
	}

	if amountStr, ok := requestData["amount"].(string); ok && amountStr != "" {
		if amount, err := decimal.NewFromString(amountStr); err == nil {
			requestBody["amount"] = amount
		} else {
			return fmt.Errorf("invalid amount format: %s", amountStr)
		}
	}

	if note, ok := requestData["note"].(string); ok {
		requestBody["note"] = note
	}

	requestBody["return_url"] = "localhost:3000"

	js, err := json.Marshal(requestBody)
	if err != nil {
		panic(err)
	}

	b.apiTest.Body = string(js)
	b.apiTest.Method = http.MethodPost
	b.apiTest.URL = "/api/v2/money-requests"
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)

	b.apiTest.SendRequest()

	return nil
}

func (b *createMoneyRequestTest) theMoneyRequestShouldBeCreatedSuccessfully() error {
	if err := b.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	var transfer dto.MoneyRequest
	if err := b.apiTest.UnmarshalResponseBodyPath("data", &transfer); err != nil {
		return err
	}

	b.createdTransfer = &transfer

	return nil
}

// Validation steps for money request
func (b *createMoneyRequestTest) theRequestShouldHaveStatus(expectedStatus string) error {
	if b.createdTransfer == nil {
		return fmt.Errorf("no request response available")
	}

	if string(b.createdTransfer.Status) != expectedStatus {
		return fmt.Errorf("expected status %s, got %s", expectedStatus, b.createdTransfer.Status)
	}

	return nil
}

func (b *createMoneyRequestTest) theRequestAmountShouldBe(expectedAmount string) error {
	if b.createdTransfer == nil {
		return fmt.Errorf("no request response available")
	}

	expectedAmountDecimal, err := decimal.NewFromString(expectedAmount)
	if err != nil {
		return fmt.Errorf("invalid expected amount: %v", err)
	}

	if !b.createdTransfer.Amount.Equal(expectedAmountDecimal) {
		return fmt.Errorf("expected amount %s, got %s", expectedAmount, b.createdTransfer.Amount.String())
	}

	return nil
}

func (b *createMoneyRequestTest) theRequestNoteShouldBe(expectedNote string) error {
	if b.createdTransfer == nil {
		return fmt.Errorf("no request response available")
	}

	if b.createdTransfer.Note != expectedNote {
		return fmt.Errorf("expected note '%s', got '%s'", expectedNote, b.createdTransfer.Note)
	}

	return nil
}

func (b *createMoneyRequestTest) theRequesterShouldBe(expectedRequester string) error {
	if b.createdTransfer == nil {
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

	if b.createdTransfer.RequesterID != ssoID {
		return fmt.Errorf("expected requester %s, got %s", expectedRequester, b.createdTransfer.RequesterID)
	}

	return nil
}

func (b *createMoneyRequestTest) theRequestFromUserShouldBe(expectedFromUser string) error {
	if b.createdTransfer == nil {
		return fmt.Errorf("no request response available")
	}

	user, ok := b.users[expectedFromUser]
	if !ok {
		return fmt.Errorf("user not found")
	}

	ssoID, ok := user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso_id type assertion failed for user %s", expectedFromUser)
	}

	if b.createdTransfer.FromUserID != ssoID {
		return fmt.Errorf("expected from_user %s, got %s", expectedFromUser, b.createdTransfer.FromUserID)
	}

	return nil
}

// Error validation steps
func (b *createMoneyRequestTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *createMoneyRequestTest) iShouldGetErrorMessage(expectedMessage string) error {
	return b.apiTest.AssertStringValueOnPathInResponse("error.message", expectedMessage)
}

func (b *createMoneyRequestTest) iShouldGetFieldErrorMessage(expectedMessage string) error {
	return b.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedMessage)
}

func (b *createMoneyRequestTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		b.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, b.iAmRegisteredOnTheSystem)
	ctx.Step(`^merchants are available:$`, b.merchantsAreAvailable)

	// Authentication steps
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, b.iAmAuthenticatedAsUser)

	// Money request creation steps
	ctx.Step(`^I create a money request with:$`, b.iCreateAMoneyRequestWith)
	ctx.Step(`^the money request should be created successfully$`, b.theMoneyRequestShouldBeCreatedSuccessfully)

	// Money request validation steps
	ctx.Step(`^the request should have status "([^"]*)"$`, b.theRequestShouldHaveStatus)
	ctx.Step(`^the request amount should be "([^"]*)"$`, b.theRequestAmountShouldBe)
	ctx.Step(`^the request note should be "([^"]*)"$`, b.theRequestNoteShouldBe)
	ctx.Step(`^the requester should be "([^"]*)"$`, b.theRequesterShouldBe)
	ctx.Step(`^the request from_user should be "([^"]*)"$`, b.theRequestFromUserShouldBe)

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
			b.createdTransfer = nil
			b.mockUsers = make([]sso.MockTable, 0)
			b.mockSSO = nil

			return ctx, nil
		})
}
