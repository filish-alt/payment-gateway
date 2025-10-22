package initiateUserP2PPayment

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/platform"
	"paymentgateway/platform/utils"
	"paymentgateway/test"
	"paymentgateway/test/seeds"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type initiateUserP2PPaymentTest struct {
	test.Instance
	apiTest               src.ApiTest
	pgxSeeder             seed.DB
	users                 map[string]dto.UserDetail
	config                *db.AddConfigRow
	currency              *dto.Currency
	mockSSO               platform.SSO
	mockUsers             []sso.MockTable
	privateKey            *rsa.PrivateKey
	currentUser           *dto.UserDetail
	accessToken           string
	p2pPaymentRequest     dto.InitUserP2PPayment
	responsePaymentIntent *dto.PaymentIntent
	lastError             error
	sequentialPayments    []*dto.PaymentIntent
}

func TestInitiateUserP2PPayment(t *testing.T) {
	testSuite := &initiateUserP2PPaymentTest{
		users:              make(map[string]dto.UserDetail),
		mockUsers:          make([]sso.MockTable, 0),
		sequentialPayments: make([]*dto.PaymentIntent, 0),
	}

	instance, cleanDB := test.Initiate("../../../../")
	testSuite.Instance = instance
	testSuite.Logger = testSuite.Logger.Named("initiate-user-p2p-payment-test")
	testSuite.pgxSeeder = &test.PgxSeeder{
		DB: testSuite.Conn,
	}

	// Load private key for mock SSO
	privateKey, err := utils.PrivateKey("../../../../" + viper.GetString("private_key"))
	if err != nil {
		t.Fatalf("Failed to load private key: %v", err)
	}

	testSuite.privateKey = privateKey

	testSuite.apiTest.InitializeServer(testSuite.Server)
	testSuite.apiTest.RunTest(t, "initiate user P2P payment",
		&src.TestOptions{
			Paths: []string{
				"features/initiate_user_p2p_payment.feature",
			},
		},
		testSuite.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

// Background step implementations
func (t *initiateUserP2PPaymentTest) usersHaveBeenRegisteredInTheSystem(usersTable *godog.Table) error {
	body, err := t.apiTest.ReadRows(usersTable, nil, true)
	if err != nil {
		return err
	}

	var usersData []map[string]interface{}

	err = json.Unmarshal([]byte(body), &usersData)
	if err != nil {
		t.Logger.Error(context.Background(), "unable to unmarshal users data", zap.Error(err))
		return err
	}

	// Process and seed users data
	for _, userData := range usersData {
		userID, ok := userData["sso_id"].(string)
		if !ok {
			return fmt.Errorf("invalid sso_id type")
		}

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

		status := constant.StatusActive
		if val, ok := userData["status"].(string); ok {
			status = constant.Status(val)
		}

		// Create mock SSO user
		mockUser := sso.MockTable{
			UserInfo: dto.UserInfo{
				Sub:            userID,
				ID:             userID,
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

		uUID, err := uuid.Parse(userID)
		if err != nil {
			return err
		}

		// Create SSO user using seeds
		if err := seeds.CreateUsers(t.PersistDB.Pool, seeds.UserInfo{
			ID:         uUID,
			FirstName:  firstName,
			MiddleName: middleName,
			LastName:   lastName,
			Email:      email,
			Phone:      phone,
			Gender:     "UNSPECIFIED",
			UserName:   userID,
			Password:   fmt.Sprintf("password_for_%s", userID),
		}, t.Logger, fmt.Sprintf("sso_%s", t.DBName)); err != nil {
			return err
		}

		t.mockUsers = append(t.mockUsers, mockUser)

		// Create user wallet account in accounting system
		userAccount, err := t.Platform.Acc.CreateAccount(
			context.Background(), accounting_client.CreateAccountRequest{
				ParentID:      t.State.AccountingParams.UserWalletParentAccount,
				AccountHolder: userID,
				Name:          fmt.Sprintf("%s %s - Main Wallet", firstName, lastName),
				Balance:       decimal.NewFromFloat(1000.00), // Give initial balance for testing
			})
		if err != nil {
			return err
		}

		// Create user receivable account in accounting system
		userReceivableAccount, err := t.Platform.Acc.CreateAccount(
			context.Background(), accounting_client.CreateAccountRequest{
				ParentID:      t.State.AccountingParams.UserPgReceivableAccount,
				AccountHolder: userID,
				Name:          fmt.Sprintf("%s %s - Receivable", firstName, lastName),
				Balance:       decimal.Zero,
			})
		if err != nil {
			return err
		}

		// Create user DTO
		user := dto.UserDetail{
			ID:    uuid.New(),
			SsoID: userID,
			UserInfo: dto.UserInfo{
				FirstName:  firstName,
				MiddleName: middleName,
				LastName:   lastName,
				Phone:      phone,
				Email:      email,
			},
			WalletID:             userAccount.Data.ID,
			PGReceivableWalletID: userReceivableAccount.Data.ID,
			Status:               status,
		}

		// Seed local user data
		err = t.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                      user.ID,
				"sso_id":                  user.SsoID,
				"wallet_id":               userAccount.Data.ID,
				"pg_receivable_wallet_id": userReceivableAccount.Data.ID,
				"status":                  user.Status,
			},
		})
		if err != nil {
			t.Logger.Error(context.Background(), "error unable to seed test user", zap.Error(err))
			return err
		}

		t.users[userID] = user
	}

	// Initialize mock SSO with the created users
	t.mockSSO = sso.InitMockSSO(t.mockUsers, viper.GetString("service.sso.client_id"), t.privateKey, t.Logger)
	t.Platform.SSO = t.mockSSO

	return nil
}

func (t *initiateUserP2PPaymentTest) systemConfigurationIsAvailable() error {
	config, err := t.PersistDB.AddConfig(context.Background(), db.AddConfigParams{
		MinPayout:  decimal.NewFromInt(10),
		MaxPayout:  decimal.NewFromInt(1000000),
		Tax:        decimal.NewFromInt(10),
		Vat:        decimal.NewFromInt(10),
		ServiceFee: decimal.NewFromInt(5),
	})
	if err != nil {
		return err
	}

	t.config = &config

	return nil
}

func (t *initiateUserP2PPaymentTest) eTBCurrencyIsAvailable() error {
	currency := &dto.Currency{
		ID:     uuid.New(),
		Name:   "Ethiopian Birr",
		Code:   string(constant.ETB),
		Status: constant.StatusActive,
	}

	err := t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           currency,
	})
	if err != nil {
		t.Logger.Error(context.Background(), "error unable to seed test currency", zap.Error(err))
		return err
	}

	t.currency = currency

	return nil
}

func (t *initiateUserP2PPaymentTest) thereIsAnInactiveUserInTheSystem(userTable *godog.Table) error {
	return t.usersHaveBeenRegisteredInTheSystem(userTable)
}

// Authentication steps
func (t *initiateUserP2PPaymentTest) iAmLoggedInAsUser(userID string) error {
	user, exists := t.users[userID]
	if !exists {
		return fmt.Errorf("user %s not found in test data", userID)
	}

	t.currentUser = &user

	// Generate access token
	accessToken, err := sso.GetAccessTokenFor(userID, &t.Platform.SSO)
	if err != nil {
		return err
	}

	t.accessToken = accessToken

	// Handle session
	_, err = t.Module.Auth.HandleSession(context.Background(), userID, dto.ClientInfo{
		DeviceFingerprint: "test-device-fingerprint",
	})
	if err != nil {
		return err
	}

	return nil
}

// P2P payment action steps
func (t *initiateUserP2PPaymentTest) iInitiateAP2PPaymentWithDetails(paymentTable *godog.Table) error {
	return t.processP2PPaymentRequest(paymentTable, false)
}

func (t *initiateUserP2PPaymentTest) iAttemptToInitiateAP2PPaymentWithDetails(paymentTable *godog.Table) error {
	return t.processP2PPaymentRequest(paymentTable, true)
}

func (t *initiateUserP2PPaymentTest) processP2PPaymentRequest(paymentTable *godog.Table, expectError bool) error {
	body, err := t.apiTest.ReadRow(paymentTable, nil, true)
	if err != nil {
		return err
	}

	var paymentData map[string]interface{}

	err = json.Unmarshal([]byte(body), &paymentData)
	if err != nil {
		return err
	}

	// Build payment request
	request := dto.InitUserP2PPayment{}

	if recipientID, ok := paymentData["recipient_user_id"].(string); ok {
		request.RecipientUserID = recipientID
	}

	if amountStr, ok := paymentData["amount"].(string); ok {
		if amountFloat, err := strconv.ParseFloat(amountStr, 64); err == nil {
			request.Amount = decimal.NewFromFloat(amountFloat)
		}
	}

	if description, ok := paymentData["description"].(string); ok {
		request.Description = description
	}

	if returnURL, ok := paymentData["return_url"].(string); ok {
		request.ReturnURL = returnURL
	}

	t.p2pPaymentRequest = request

	// Prepare API call
	requestData, err := json.Marshal(request)
	if err != nil {
		return err
	}

	t.apiTest.Body = string(requestData)
	t.apiTest.URL = "/api/v2/p2p/pay"
	t.apiTest.Method = http.MethodPost
	t.apiTest.SetHeader("Content-Type", "application/json")

	if t.accessToken != "" {
		t.apiTest.SetHeader("Authorization", "Bearer "+t.accessToken)
	}

	t.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")

	t.apiTest.SendRequest()

	// Parse response if successful
	if err := t.apiTest.AssertStatusCode(http.StatusCreated); err == nil && !expectError {
		var response struct {
			Data dto.PaymentIntent `json:"data"`
		}
		if err := json.Unmarshal([]byte(t.apiTest.ResponseBody), &response); err == nil {
			t.responsePaymentIntent = &response.Data
		}
	}

	return nil
}

func (t *initiateUserP2PPaymentTest) iInitiateP2PPaymentsInSequence(paymentsTable *godog.Table) error {
	body, err := t.apiTest.ReadRows(paymentsTable, nil, true)
	if err != nil {
		return err
	}

	var paymentsData []map[string]interface{}

	err = json.Unmarshal([]byte(body), &paymentsData)
	if err != nil {
		return err
	}

	for _, paymentData := range paymentsData {
		request := dto.InitUserP2PPayment{}

		if recipientID, ok := paymentData["recipient_user_id"].(string); ok {
			request.RecipientUserID = recipientID
		}

		if amountStr, ok := paymentData["amount"].(string); ok {
			if amountFloat, err := strconv.ParseFloat(amountStr, 64); err == nil {
				request.Amount = decimal.NewFromFloat(amountFloat)
			}
		}

		if description, ok := paymentData["description"].(string); ok {
			request.Description = description
		}

		// Make API call
		requestData, err := json.Marshal(request)
		if err != nil {
			return err
		}

		t.apiTest.Body = string(requestData)
		t.apiTest.URL = "/api/v2/p2p/pay"
		t.apiTest.Method = http.MethodPost
		t.apiTest.SetHeader("Content-Type", "application/json")
		t.apiTest.SetHeader("Authorization", "Bearer "+t.accessToken)
		t.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")

		t.apiTest.SendRequest()

		if t.apiTest.AssertStatusCode(http.StatusCreated) != nil {
			return fmt.Errorf("sequential payment failed with status %d", t.apiTest.Response.Code)
		}

		var response struct {
			Data dto.PaymentIntent `json:"data"`
		}
		if err := json.Unmarshal([]byte(t.apiTest.ResponseBody), &response); err != nil {
			return err
		}

		t.sequentialPayments = append(t.sequentialPayments, &response.Data)
	}

	return nil
}

// Assertion steps
func (t *initiateUserP2PPaymentTest) theP2PPaymentShouldBeInitiatedSuccessfully() error {
	return t.apiTest.AssertStatusCode(http.StatusCreated)
}

func (t *initiateUserP2PPaymentTest) theP2PPaymentShouldFailWithError(expectedError string) error {
	codes := []int{http.StatusBadRequest, http.StatusUnauthorized, http.StatusInternalServerError, http.StatusNotFound}
	for _, code := range codes {
		if err := t.apiTest.AssertStatusCode(code); err == nil {
			return t.apiTest.AssertStringValueOnPathInResponse("error.message", expectedError)
		}
	}

	return fmt.Errorf("unexpected status code: %d", t.apiTest.Response.Code)
}

func (t *initiateUserP2PPaymentTest) theP2PPaymentShouldFailWithValidationError(expectedError string) error {
	if err := t.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	// Check if the error message contains the expected validation error
	return t.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedError)
}

func (t *initiateUserP2PPaymentTest) thePaymentIntentShouldBeCreatedWith(intentTable *godog.Table) error {
	if t.responsePaymentIntent == nil {
		return fmt.Errorf("no payment intent in response")
	}

	body, err := t.apiTest.ReadRow(intentTable, nil, true)
	if err != nil {
		return err
	}

	var expectedData map[string]interface{}

	err = json.Unmarshal([]byte(body), &expectedData)
	if err != nil {
		return err
	}

	if paymentType, ok := expectedData["payment_type"].(string); ok {
		if string(t.responsePaymentIntent.PaymentType) != paymentType {
			return fmt.Errorf("expected payment type %s, got %s", paymentType, t.responsePaymentIntent.PaymentType)
		}
	}

	if status, ok := expectedData["status"].(string); ok {
		if string(t.responsePaymentIntent.Status) != status {
			return fmt.Errorf("expected status %s, got %s", status, t.responsePaymentIntent.Status)
		}
	}

	if amountStr, ok := expectedData["amount"].(string); ok {
		expectedAmount, err := decimal.NewFromString(amountStr)
		if err != nil {
			return err
		}

		if !t.responsePaymentIntent.Amount.Equal(expectedAmount) {
			return fmt.Errorf("expected amount %s, got %s", expectedAmount, t.responsePaymentIntent.Amount)
		}
	}

	if description, ok := expectedData["description"].(string); ok {
		if t.responsePaymentIntent.Description != description {
			return fmt.Errorf("expected description %s, got %s", description, t.responsePaymentIntent.Description)
		}
	}

	if payerUserID, ok := expectedData["payer_user_id"].(string); ok {
		if t.responsePaymentIntent.PayerUserID != payerUserID {
			return fmt.Errorf("expected payer user ID %s, got %s", payerUserID, t.responsePaymentIntent.PayerUserID)
		}
	}

	if participantUserID, ok := expectedData["participant_user_id"].(string); ok {
		if t.responsePaymentIntent.ParticipantUserID != participantUserID {
			return fmt.Errorf("expected participant user ID %s, got %s",
				participantUserID, t.responsePaymentIntent.ParticipantUserID)
		}
	}

	return nil
}

func (t *initiateUserP2PPaymentTest) thePaymentIntentShouldHaveAUniqueReferenceNumber() error {
	if t.responsePaymentIntent == nil {
		return fmt.Errorf("no payment intent in response")
	}

	if t.responsePaymentIntent.BillRefNO == "" {
		return fmt.Errorf("payment intent should have a reference number")
	}

	if len(t.responsePaymentIntent.BillRefNO) < 8 {
		return fmt.Errorf("reference number should be at least 8 characters long")
	}

	return nil
}

func (t *initiateUserP2PPaymentTest) thePaymentIntentCurrencyShouldBeETB() error {
	if t.responsePaymentIntent == nil {
		return fmt.Errorf("no payment intent in response")
	}

	if t.currency == nil {
		return fmt.Errorf("ETB currency not available in test")
	}

	if t.responsePaymentIntent.CurrencyID != t.currency.ID {
		return fmt.Errorf("expected currency to be ETB")
	}

	return nil
}

func (t *initiateUserP2PPaymentTest) thePaymentIntentShouldBeCreatedWithDefaultDescription(
	expectedDescription string) error {
	if t.responsePaymentIntent == nil {
		return fmt.Errorf("no payment intent in response")
	}

	if t.responsePaymentIntent.Description != expectedDescription {
		return fmt.Errorf("expected description %s, got %s", expectedDescription, t.responsePaymentIntent.Description)
	}

	return nil
}

func (t *initiateUserP2PPaymentTest) thePaymentIntentShouldHaveETBCurrency() error {
	return t.thePaymentIntentCurrencyShouldBeETB()
}

func (t *initiateUserP2PPaymentTest) thePaymentIntentShouldIncludeTheReturnURL(expectedReturnURL string) error {
	if t.responsePaymentIntent == nil {
		return fmt.Errorf("no payment intent in response")
	}

	if t.responsePaymentIntent.ReturnURL != expectedReturnURL {
		return fmt.Errorf("expected return URL %s, got %s", expectedReturnURL, t.responsePaymentIntent.ReturnURL)
	}

	return nil
}

func (t *initiateUserP2PPaymentTest) thePaymentIntentAmountShouldBe(expectedAmount string) error {
	if t.responsePaymentIntent == nil {
		return fmt.Errorf("no payment intent in response")
	}

	expected, err := decimal.NewFromString(expectedAmount)
	if err != nil {
		return err
	}

	if !t.responsePaymentIntent.Amount.Equal(expected) {
		return fmt.Errorf("expected amount %s, got %s", expected, t.responsePaymentIntent.Amount)
	}

	return nil
}

func (t *initiateUserP2PPaymentTest) thePaymentIntentDescriptionShouldContainTheFullText() error {
	if t.responsePaymentIntent == nil {
		return fmt.Errorf("no payment intent in response")
	}

	if t.responsePaymentIntent.Description != t.p2pPaymentRequest.Description {
		return fmt.Errorf("description should contain the full text from request")
	}

	return nil
}

func (t *initiateUserP2PPaymentTest) allP2PPaymentsShouldBeInitiatedSuccessfully() error {
	if len(t.sequentialPayments) == 0 {
		return fmt.Errorf("no sequential payments recorded")
	}

	for i, payment := range t.sequentialPayments {
		if payment.Status != constant.StatusPending {
			return fmt.Errorf("payment %d should have PENDING status", i+1)
		}

		if payment.PaymentType != constant.PaymentTypeP2P {
			return fmt.Errorf("payment %d should have P2P type", i+1)
		}
	}

	return nil
}

func (t *initiateUserP2PPaymentTest) eachPaymentIntentShouldHaveUniqueReferenceNumbers() error {
	if len(t.sequentialPayments) == 0 {
		return fmt.Errorf("no sequential payments recorded")
	}

	refNumbers := make(map[string]bool)

	for i, payment := range t.sequentialPayments {
		if payment.BillRefNO == "" {
			return fmt.Errorf("payment %d should have a reference number", i+1)
		}

		if refNumbers[payment.BillRefNO] {
			return fmt.Errorf("payment %d has duplicate reference number: %s", i+1, payment.BillRefNO)
		}

		refNumbers[payment.BillRefNO] = true
	}

	return nil
}

func (t *initiateUserP2PPaymentTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		t.apiTest.Method = http.MethodPost
		t.apiTest.SetHeader("Content-Type", "application/json")

		// Reset test state
		t.currentUser = nil
		t.accessToken = ""
		t.responsePaymentIntent = nil
		t.lastError = nil
		t.sequentialPayments = make([]*dto.PaymentIntent, 0)

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^users have been registered in the system:$`, t.usersHaveBeenRegisteredInTheSystem)
	ctx.Step(`^system configuration is available$`, t.systemConfigurationIsAvailable)
	ctx.Step(`^ETB currency is available$`, t.eTBCurrencyIsAvailable)
	ctx.Step(`^there is an inactive user in the system:$`, t.thereIsAnInactiveUserInTheSystem)

	// Authentication steps
	ctx.Step(`^I am logged in as user "([^"]*)"$`, t.iAmLoggedInAsUser)

	// Action steps
	ctx.Step(`^I initiate a P2P payment with details:$`, t.iInitiateAP2PPaymentWithDetails)
	ctx.Step(`^I attempt to initiate a P2P payment with details:$`, t.iAttemptToInitiateAP2PPaymentWithDetails)
	ctx.Step(`^I initiate P2P payments in sequence:$`, t.iInitiateP2PPaymentsInSequence)

	// Assertion steps
	ctx.Step(`^the P2P payment should be initiated successfully$`, t.theP2PPaymentShouldBeInitiatedSuccessfully)
	ctx.Step(`^the P2P payment should fail with error "([^"]*)"$`, t.theP2PPaymentShouldFailWithError)
	ctx.Step(`^the P2P payment should fail with validation error "([^"]*)"$`, t.theP2PPaymentShouldFailWithValidationError)
	ctx.Step(`^the payment intent should be created with:$`, t.thePaymentIntentShouldBeCreatedWith)
	ctx.Step(`^the payment intent should have a unique reference number$`,
		t.thePaymentIntentShouldHaveAUniqueReferenceNumber)
	ctx.Step(`^the payment intent currency should be ETB$`,
		t.thePaymentIntentCurrencyShouldBeETB)
	ctx.Step(`^the payment intent should be created with default description "([^"]*)"$`,
		t.thePaymentIntentShouldBeCreatedWithDefaultDescription)
	ctx.Step(`^the payment intent should have ETB currency$`, t.thePaymentIntentShouldHaveETBCurrency)
	ctx.Step(`^the payment intent should include the return URL "([^"]*)"$`, t.thePaymentIntentShouldIncludeTheReturnURL)
	ctx.Step(`^the payment intent amount should be "([^"]*)"$`,
		t.thePaymentIntentAmountShouldBe)
	ctx.Step(`^the payment intent description should contain the full text$`,
		t.thePaymentIntentDescriptionShouldContainTheFullText)
	ctx.Step(`^all P2P payments should be initiated successfully$`, t.allP2PPaymentsShouldBeInitiatedSuccessfully)
	ctx.Step(`^each payment intent should have unique reference numbers$`,
		t.eachPaymentIntentShouldHaveUniqueReferenceNumbers)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		// Cleanup test data
		err := t.PersistDB.TruncateTable(context.Background(), t.Logger,
			[]string{"payment_intents", "currencies", "users", "configs"})
		if err != nil {
			t.Logger.Error(ctx, "error while truncating tables", zap.Error(err))
			return ctx, err
		}

		// Reset state
		t.users = make(map[string]dto.UserDetail)
		t.mockUsers = make([]sso.MockTable, 0)
		t.config = nil
		t.currency = nil
		t.currentUser = nil
		t.accessToken = ""
		t.responsePaymentIntent = nil
		t.lastError = nil

		return ctx, nil
	})
}
