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

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type acceptPaymentRequestTest struct {
	test.Instance
	apiTest               src.ApiTest
	pgxSeeder             seed.DB
	users                 map[string]map[string]interface{}
	currency              dto.Currency
	merchant              dto.Merchant
	currentUser           string
	accessToken           string
	createdPaymentRequest *dto.PaymentRequest
	acceptedPaymentIntent *dto.PaymentIntent
	mockSSO               platform.SSO
	mockUsers             []sso.MockTable
	privateKey            *rsa.PrivateKey
}

func TestAcceptPaymentRequest(t *testing.T) {
	a := &acceptPaymentRequestTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	a.Instance = instance
	a.Logger.Named("accept-payment-request-test")
	a.pgxSeeder = &test.PgxSeeder{
		DB: a.Conn,
	}

	// Load private key for mock SSO
	privateKey, err := utils.PrivateKey("../../../../" + viper.GetString("private_key"))
	if err != nil {
		t.Fatalf("Failed to load private key: %v", err)
	}

	a.privateKey = privateKey
	a.apiTest.InitializeServer(a.Server)
	a.apiTest.RunTest(t, "accept-payment-request-test",
		&src.TestOptions{
			Paths: []string{
				"feature/accept_payment_request.feature",
			},
		},
		a.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

// Background steps
func (a *acceptPaymentRequestTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
	body, err := a.apiTest.ReadRows(users, nil, true)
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

		if err := seeds.CreateUsers(a.PersistDB.Pool, seeds.UserInfo{
			ID:         uID,
			FirstName:  firstName,
			MiddleName: middleName,
			LastName:   lastName,
			Email:      email,
			Phone:      phone,
			Gender:     "UNSPECIFIED",
			UserName:   userID,
			Password:   fmt.Sprintf("password_for_%s", userID),
		}, a.Logger, fmt.Sprintf("sso_%s", a.DBName)); err != nil {
			return err
		}

		a.mockUsers = append(a.mockUsers, mockUser)

		// Store user data for database seeding
		a.users[userID] = map[string]interface{}{
			"id":                      uuid.NewString(),
			"sso_id":                  uID.String(),
			"wallet_id":               walletID,
			"pg_receivable_wallet_id": walletID + "-receivable",
			"status":                  string(constant.StatusActive),
		}

		// Seed user in payment gateway database
		err = a.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           a.users[userID],
		})
		if err != nil {
			a.Logger.Error(context.Background(), "failed to seed user", zap.Error(err))
			return err
		}
	}

	// Initialize mock SSO with the created users
	a.mockSSO = sso.InitMockSSO(a.mockUsers, viper.GetString("service.sso.client_id"), a.privateKey, a.Logger)

	// Replace the platform SSO with our mock
	a.Platform.SSO = a.mockSSO

	return nil
}

func (a *acceptPaymentRequestTest) merchantsAreAvailable(merchant *godog.Table) error {
	body, err := a.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &a.merchant)
	if err != nil {
		return err
	}

	a.merchant.ID = uuid.New()
	if err := a.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           a.merchant,
	}); err != nil {
		return err
	}

	if _, err := a.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  a.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	a.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	return a.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           a.currency,
	})
}

func (a *acceptPaymentRequestTest) iAmAuthenticatedAsUser(userID string) error {
	user := a.users[userID]
	a.currentUser = userID

	uID, ok := user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", a.currentUser)
	}

	token, err := sso.GetAccessTokenFor(uID, &a.Platform.SSO)
	if err != nil {
		return err
	}

	a.accessToken = token

	_, err = a.Module.Auth.HandleSession(context.Background(), uID, dto.ClientInfo{
		DeviceFingerprint: "test-device-fingerprint",
	})

	return err
}

// Setup steps
func (a *acceptPaymentRequestTest) iHaveCreatedAPaymentRequestToForAmountWithNote(
	payerUserID,
	amountStr,
	note string) error {
	amount, err := decimal.NewFromString(amountStr)
	if err != nil {
		return fmt.Errorf("invalid amount %s", err)
	}

	requesterData := a.users[a.currentUser]
	payerData := a.users[payerUserID]

	requesterSsoID, ok := requesterData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", a.currentUser)
	}

	payerSsoID, ok := payerData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", payerSsoID)
	}

	paymentRequest := &dto.PaymentRequest{
		ID:          uuid.New(),
		RequesterID: requesterSsoID,
		PayerID:     payerSsoID,
		Amount:      amount,
		CurrencyID:  a.currency.ID,
		Note:        note,
		Status:      dto.PaymentRequestStatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err = a.pgxSeeder.Feed(test.PgxSeederTable{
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

	a.createdPaymentRequest = paymentRequest

	return err
}

func (a *acceptPaymentRequestTest) iHaveCreatedAPaymentRequestToForAmountWithNoteThatExpiresInThePast(
	payerUserID,
	amountStr,
	note string) error {
	amount, err := decimal.NewFromString(amountStr)
	if err != nil {
		return fmt.Errorf("invalid amount %s", err)
	}

	requesterData := a.users[a.currentUser]
	payerData := a.users[payerUserID]

	requesterSsoID, ok := requesterData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", a.currentUser)
	}

	payerSsoID, ok := payerData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", payerSsoID)
	}

	// Create payment request that expires in the past
	pastTime := time.Now().Add(-24 * time.Hour)
	paymentRequest := &dto.PaymentRequest{
		ID:          uuid.New(),
		RequesterID: requesterSsoID,
		PayerID:     payerSsoID,
		Amount:      amount,
		CurrencyID:  a.currency.ID,
		Note:        note,
		Status:      dto.PaymentRequestStatusPending,
		CreatedAt:   time.Now().Add(-25 * time.Hour),
		UpdatedAt:   time.Now().Add(-25 * time.Hour),
		ExpiresAt:   &pastTime,
	}

	err = a.pgxSeeder.Feed(test.PgxSeederTable{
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
			"expires_at":   paymentRequest.ExpiresAt,
		},
	})

	a.createdPaymentRequest = paymentRequest

	return err
}

func (a *acceptPaymentRequestTest) iHaveDeclinedThePaymentRequestWithReason(reason string) error {
	_, err := a.PersistDB.DeclinePaymentRequest(context.Background(), db.DeclinePaymentRequestParams{
		ID:            a.createdPaymentRequest.ID,
		DeclineReason: sql.StringOrNull(reason),
	})

	return err
}

func (a *acceptPaymentRequestTest) iHaveCancelledThePaymentRequestWithReason(reason string) error {
	_, err := a.PersistDB.CancelPaymentRequest(context.Background(), db.CancelPaymentRequestParams{
		ID:           a.createdPaymentRequest.ID,
		CancelReason: sql.StringOrNull(reason),
	})

	return err
}

func (a *acceptPaymentRequestTest) iHaveAlreadyAcceptedThePaymentRequest() error {
	// Update the payment request status to accepted
	a.createdPaymentRequest.Status = dto.PaymentRequestStatusAccepted
	a.createdPaymentRequest.UpdatedAt = time.Now()
	_, err := a.PersistDB.AcceptPaymentRequest(context.Background(), a.createdPaymentRequest.ID)

	return err
}

// Action steps
func (a *acceptPaymentRequestTest) iAcceptThePaymentRequestWith(details *godog.Table) error {
	body, err := a.apiTest.ReadRow(details, nil, true)
	if err != nil {
		return err
	}

	var requestData map[string]interface{}

	err = json.Unmarshal([]byte(body), &requestData)
	if err != nil {
		return err
	}

	requestBody := map[string]interface{}{
		"return_url": requestData["return_url"],
	}

	a.apiTest.SetBodyMap(requestBody)
	a.apiTest.Method = http.MethodPost
	a.apiTest.URL = fmt.Sprintf("/api/v2/payment-requests/%s/accept", a.createdPaymentRequest.ID.String())
	a.apiTest.SetHeader("Content-Type", "application/json")
	a.apiTest.SetHeader("Authorization", "Bearer "+a.accessToken)
	a.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	a.apiTest.SendRequest()

	return nil
}

func (a *acceptPaymentRequestTest) iAcceptAPaymentRequestWithIdWith(requestID string, details *godog.Table) error {
	body, err := a.apiTest.ReadRow(details, nil, true)
	if err != nil {
		return err
	}

	var requestData map[string]interface{}

	err = json.Unmarshal([]byte(body), &requestData)
	if err != nil {
		return err
	}

	requestBody := map[string]interface{}{
		"return_url": requestData["return_url"],
	}

	a.apiTest.SetBodyMap(requestBody)

	a.apiTest.Method = http.MethodPost
	a.apiTest.URL = fmt.Sprintf("/api/v2/payment-requests/%s/accept", requestID)
	a.apiTest.SetHeader("Content-Type", "application/json")
	a.apiTest.SetHeader("Authorization", "Bearer "+a.accessToken)
	a.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")

	a.apiTest.SendRequest()

	return nil
}

func (a *acceptPaymentRequestTest) iAcceptThePaymentRequestWithEmptyData() error {
	requestBody := map[string]interface{}{}

	a.apiTest.SetBodyMap(requestBody)

	a.apiTest.Method = http.MethodPost
	a.apiTest.URL = fmt.Sprintf("/api/v2/payment-requests/%s/accept", a.createdPaymentRequest.ID.String())
	a.apiTest.SetHeader("Content-Type", "application/json")
	a.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")

	a.apiTest.SetHeader("Authorization", "Bearer "+a.accessToken)
	a.apiTest.SendRequest()

	return nil
}

// Validation steps
func (a *acceptPaymentRequestTest) theRequestShouldSucceedWithStatusCode(expectedCode int) error {
	return a.apiTest.AssertStatusCode(expectedCode)
}

func (a *acceptPaymentRequestTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return a.apiTest.AssertStatusCode(expectedCode)
}

func (a *acceptPaymentRequestTest) iShouldGetErrorMessage(expectedMessage string) error {
	return a.apiTest.AssertStringValueOnPathInResponse("error.message", expectedMessage)
}

func (a *acceptPaymentRequestTest) iShouldGetFieldErrorMessage(expectedMessage string) error {
	return a.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedMessage)
}

func (a *acceptPaymentRequestTest) iShouldGetAPaymentIntent() error {
	var paymentIntent dto.PaymentIntent

	err := a.apiTest.UnmarshalResponseBodyPath("data", &paymentIntent)
	if err != nil {
		return err
	}

	if paymentIntent.ID == uuid.Nil {
		return fmt.Errorf("payment intent ID is empty")
	}

	a.acceptedPaymentIntent = &paymentIntent

	return nil
}

func (a *acceptPaymentRequestTest) thePaymentIntentAmountShouldBe(expectedAmount string) error {
	if a.acceptedPaymentIntent == nil {
		return fmt.Errorf("no payment intent available")
	}

	expectedDecimal, err := decimal.NewFromString(expectedAmount)
	if err != nil {
		return fmt.Errorf("invalid amount %s", err)
	}

	if !a.acceptedPaymentIntent.Amount.Equal(expectedDecimal) {
		return fmt.Errorf("expected amount %s, got %s", expectedAmount, a.acceptedPaymentIntent.Amount.String())
	}

	return nil
}

func (a *acceptPaymentRequestTest) thePaymentIntentPayerShouldBe(expectedPayer string) error {
	if a.acceptedPaymentIntent == nil {
		return fmt.Errorf("no payment intent available")
	}

	payerData := a.users[expectedPayer]

	expectedPayerSsoID, ok := payerData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", payerData)
	}

	if a.acceptedPaymentIntent.PayerUserID != expectedPayerSsoID {
		return fmt.Errorf("expected payer %s, got %s", expectedPayerSsoID, a.acceptedPaymentIntent.PayerUserID)
	}

	return nil
}

func (a *acceptPaymentRequestTest) thePaymentIntentParticipantShouldBe(expectedParticipant string) error {
	if a.acceptedPaymentIntent == nil {
		return fmt.Errorf("no payment intent available")
	}

	participantData := a.users[expectedParticipant]

	expectedParticipantSsoID, ok := participantData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", a.currentUser)
	}

	if a.acceptedPaymentIntent.ParticipantUserID != expectedParticipantSsoID {
		return fmt.Errorf(
			"expected participant %s, got %s",
			expectedParticipantSsoID,
			a.acceptedPaymentIntent.ParticipantUserID)
	}

	return nil
}

func (a *acceptPaymentRequestTest) theOriginalPaymentRequestStatusShouldBe(expectedStatus string) error {
	// Fetch the payment request from the database to check its status
	paymentRequest, err := a.PersistDB.GetPaymentRequestByID(context.Background(), a.createdPaymentRequest.ID)
	if err != nil {
		return err
	}

	if string(paymentRequest.Status) != expectedStatus {
		return fmt.Errorf("expected payment request status %s, got %s", expectedStatus, paymentRequest.Status)
	}

	return nil
}

func (a *acceptPaymentRequestTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		a.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, a.iAmRegisteredOnTheSystem)
	ctx.Step(`^merchants are available:$`, a.merchantsAreAvailable)
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, a.iAmAuthenticatedAsUser)

	// Setup steps
	ctx.Step(
		`^I have created a payment request to "([^"]*)" for amount "([^"]*)" with note "([^"]*)"$`,
		a.iHaveCreatedAPaymentRequestToForAmountWithNote)
	ctx.Step(
		`^I have created a payment request to "([^"]*)" for amount "([^"]*)" with note "([^"]*)" that expires in the past$`,
		a.iHaveCreatedAPaymentRequestToForAmountWithNoteThatExpiresInThePast)
	ctx.Step(`^I have declined the payment request with reason "([^"]*)"$`, a.iHaveDeclinedThePaymentRequestWithReason)
	ctx.Step(`^I have cancelled the payment request with reason "([^"]*)"$`, a.iHaveCancelledThePaymentRequestWithReason)
	ctx.Step(`^I have already accepted the payment request$`, a.iHaveAlreadyAcceptedThePaymentRequest)

	// Action steps
	ctx.Step(`^I accept the payment request with:$`, a.iAcceptThePaymentRequestWith)
	ctx.Step(`^I accept a payment request with id "([^"]*)" with:$`, a.iAcceptAPaymentRequestWithIdWith)
	ctx.Step(`^I accept the payment request with empty data$`, a.iAcceptThePaymentRequestWithEmptyData)

	// Validation steps
	ctx.Step(`^the request should succeed with status code (\d+)$`, a.theRequestShouldSucceedWithStatusCode)
	ctx.Step(`^the request should fail with status code (\d+)$`, a.theRequestShouldFailWithStatusCode)
	ctx.Step(`^I should get error message "([^"]*)"$`, a.iShouldGetErrorMessage)
	ctx.Step(`^I should get field error message "([^"]*)"$`, a.iShouldGetFieldErrorMessage)
	ctx.Step(`^I should get a payment intent$`, a.iShouldGetAPaymentIntent)
	ctx.Step(`^the payment intent amount should be "([^"]*)"$`, a.thePaymentIntentAmountShouldBe)
	ctx.Step(`^the payment intent payer should be "([^"]*)"$`, a.thePaymentIntentPayerShouldBe)
	ctx.Step(`^the payment intent participant should be "([^"]*)"$`, a.thePaymentIntentParticipantShouldBe)
	ctx.Step(`^the original payment request status should be "([^"]*)"$`, a.theOriginalPaymentRequestStatusShouldBe)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := a.PersistDB.TruncateTable(context.Background(), a.Logger, []string{
			"payment_requests", "payment_intents", "users", "currencies", "merchants", "wallets",
		})
		if err != nil {
			return ctx, err
		}

		// Reset state
		a.users = make(map[string]map[string]interface{})
		a.currentUser = ""
		a.accessToken = ""
		a.createdPaymentRequest = nil
		a.acceptedPaymentIntent = nil
		a.mockUsers = make([]sso.MockTable, 0)
		a.mockSSO = nil

		return ctx, nil
	})
}
