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
)

type cancelPaymentRequestTest struct {
	test.Instance
	apiTest                src.ApiTest
	pgxSeeder              seed.DB
	users                  map[string]map[string]interface{}
	currency               dto.Currency
	merchant               dto.Merchant
	currentUser            string
	accessToken            string
	createdPaymentRequest  *dto.PaymentRequest
	canceledPaymentRequest *dto.PaymentRequest
	mockSSO                platform.SSO
	mockUsers              []sso.MockTable
	privateKey             *rsa.PrivateKey
}

func TestCancelPaymentRequest(t *testing.T) {
	p := &cancelPaymentRequestTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("cancel-payment-request-test")
	p.pgxSeeder = &test.PgxSeeder{DB: p.Conn}

	privateKey, err := utils.PrivateKey("../../../../" + viper.GetString("private_key"))
	if err != nil {
		t.Fatalf("Failed to load private key: %v", err)
	}

	p.privateKey = privateKey
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "cancel-payment-request-test",
		&src.TestOptions{
			Paths: []string{"feature/cancel_payment_request.feature"},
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

func (b *cancelPaymentRequestTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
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

		mockUser := sso.MockTable{
			UserInfo: dto.UserInfo{
				Sub:        uID.String(),
				ID:         uID.String(),
				FirstName:  firstName,
				MiddleName: middleName,
				LastName:   lastName,
				Email:      email,
				Phone:      phone,
			},
			AccessToken: fmt.Sprintf("access-token-for-%s", userID),
		}

		if err := seeds.CreateUsers(b.PersistDB.Pool, seeds.UserInfo{
			ID:         uID,
			FirstName:  firstName,
			MiddleName: middleName,
			LastName:   lastName,
			Email:      email,
			Phone:      phone,
			UserName:   userID,
			Password:   fmt.Sprintf("password_for_%s", userID),
		}, b.Logger, fmt.Sprintf("sso_%s", b.DBName)); err != nil {
			return err
		}

		b.mockUsers = append(b.mockUsers, mockUser)

		b.users[userID] = map[string]interface{}{
			"id":                      uuid.NewString(),
			"sso_id":                  uID.String(),
			"wallet_id":               walletID,
			"pg_receivable_wallet_id": walletID + "-receivable",
			"status":                  string(constant.StatusActive),
		}

		err = b.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           b.users[userID],
		})
		if err != nil {
			return err
		}
	}

	b.mockSSO = sso.InitMockSSO(b.mockUsers, viper.GetString("service.sso.client_id"), b.privateKey, b.Logger)
	b.Platform.SSO = b.mockSSO

	return nil
}

func (b *cancelPaymentRequestTest) merchantsAreAvailable(merchant *godog.Table) error {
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

	b.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	return b.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           b.currency,
	})
}

func (b *cancelPaymentRequestTest) iAmAuthenticatedAsUser(userID string) error {
	user := b.users[userID]
	b.currentUser = userID

	uID, ok := user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", b.currentUser)
	}

	token, err := sso.GetAccessTokenFor(uID, &b.Platform.SSO)
	if err != nil {
		return err
	}

	b.accessToken = token

	_, err = b.Module.Auth.HandleSession(context.Background(), uID, dto.ClientInfo{
		DeviceFingerprint: "test-device-fingerprint",
	})

	return err
}

func (b *cancelPaymentRequestTest) iHaveCreatedAPaymentRequestToForAmountWithNote(
	payerUserID, amountStr, note string) error {
	amount, err := decimal.NewFromString(amountStr)
	if err != nil {
		return fmt.Errorf("invalid amount %s", err)
	}

	requesterData := b.users[b.currentUser]
	payerData := b.users[payerUserID]

	requesterSsoID, ok := requesterData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", b.currentUser)
	}

	payerSsoID, ok := payerData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", b.currentUser)
	}

	paymentRequest := &dto.PaymentRequest{
		ID:          uuid.New(),
		RequesterID: requesterSsoID,
		PayerID:     payerSsoID,
		Amount:      amount,
		CurrencyID:  b.currency.ID,
		Note:        note,
		Status:      dto.PaymentRequestStatusPending,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err = b.pgxSeeder.Feed(test.PgxSeederTable{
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

	b.createdPaymentRequest = paymentRequest

	return err
}

func (b *cancelPaymentRequestTest) iHaveCreatedAPaymentRequestToForAmountWithNoteThatExpiresInThePast(
	payerUserID, amountStr, note string) error {
	amount, err := decimal.NewFromString(amountStr)
	if err != nil {
		return fmt.Errorf("invalid amount %s", err)
	}

	requesterData := b.users[b.currentUser]
	payerData := b.users[payerUserID]

	requesterSsoID, ok := requesterData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", b.currentUser)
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
		CurrencyID:  b.currency.ID,
		Note:        note,
		Status:      dto.PaymentRequestStatusPending,
		CreatedAt:   time.Now().Add(-25 * time.Hour),
		UpdatedAt:   time.Now().Add(-25 * time.Hour),
		ExpiresAt:   &pastTime,
	}

	err = b.pgxSeeder.Feed(test.PgxSeederTable{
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

	b.createdPaymentRequest = paymentRequest

	return err
}

func (b *cancelPaymentRequestTest) iHaveAlreadyCancelledThePaymentRequestWithReason(reason string) error {
	_, err := b.PersistDB.CancelPaymentRequest(context.Background(), db.CancelPaymentRequestParams{
		ID:           b.createdPaymentRequest.ID,
		CancelReason: sql.StringOrNull(reason),
	})

	return err
}

func (b *cancelPaymentRequestTest) iHaveAlreadyAcceptedThePaymentRequest() error {
	// Update the payment request status to accepted
	b.createdPaymentRequest.Status = dto.PaymentRequestStatusAccepted
	b.createdPaymentRequest.UpdatedAt = time.Now()
	_, err := b.PersistDB.AcceptPaymentRequest(context.Background(), b.createdPaymentRequest.ID)

	return err
}

func (b *cancelPaymentRequestTest) iHaveDeclinedThePaymentRequestWithReason(reason string) error {
	_, err := b.PersistDB.DeclinePaymentRequest(context.Background(), db.DeclinePaymentRequestParams{
		ID:            b.createdPaymentRequest.ID,
		DeclineReason: sql.StringOrNull(reason),
	})

	return err
}

func (b *cancelPaymentRequestTest) iCancelThePaymentRequestWith(details *godog.Table) error {
	body, err := b.apiTest.ReadRow(details, nil, true)
	if err != nil {
		return err
	}

	var requestData map[string]interface{}

	err = json.Unmarshal([]byte(body), &requestData)
	if err != nil {
		return err
	}

	requestBody := map[string]interface{}{}
	if reason, ok := requestData["reason"].(string); ok {
		requestBody["reason"] = reason
	}

	b.apiTest.SetBodyMap(requestBody)
	b.apiTest.Method = http.MethodPost
	b.apiTest.URL = fmt.Sprintf("/api/v2/payment-requests/%s/cancel", b.createdPaymentRequest.ID.String())
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")

	b.apiTest.SendRequest()

	return nil
}

func (b *cancelPaymentRequestTest) iCancelThePaymentRequestWithEmptyReason() error {
	requestBody := map[string]interface{}{}

	b.apiTest.SetBodyMap(requestBody)

	b.apiTest.Method = http.MethodPost
	b.apiTest.URL = fmt.Sprintf("/api/v2/payment-requests/%s/cancel", b.createdPaymentRequest.ID.String())
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")

	b.apiTest.SendRequest()

	return nil
}

func (b *cancelPaymentRequestTest) iCancelAPaymentRequestWithIdWith(requestID string, details *godog.Table) error {
	body, err := b.apiTest.ReadRow(details, nil, true)
	if err != nil {
		return err
	}

	var requestData map[string]interface{}

	err = json.Unmarshal([]byte(body), &requestData)
	if err != nil {
		return err
	}

	requestBody := map[string]interface{}{
		"reason": requestData["reason"],
	}

	b.apiTest.SetBodyMap(requestBody)

	b.apiTest.Method = http.MethodPost
	b.apiTest.URL = fmt.Sprintf("/api/v2/payment-requests/%s/cancel", requestID)
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")

	b.apiTest.SendRequest()

	return nil
}

func (b *cancelPaymentRequestTest) iCancelMyOwnPaymentRequest() error {
	// Cancel without reason since it's your own request
	requestBody := map[string]interface{}{}

	b.apiTest.SetBodyMap(requestBody)

	b.apiTest.Method = http.MethodPost
	b.apiTest.URL = fmt.Sprintf("/api/v2/payment-requests/%s/cancel", b.createdPaymentRequest.ID.String())
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")

	b.apiTest.SendRequest()

	return nil
}

func (b *cancelPaymentRequestTest) theRequestShouldSucceedWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *cancelPaymentRequestTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *cancelPaymentRequestTest) iShouldGetErrorMessage(expectedMessage string) error {
	return b.apiTest.AssertStringValueOnPathInResponse("error.message", expectedMessage)
}

func (b *cancelPaymentRequestTest) thePaymentRequestShouldHaveStatus(expectedStatus string) error {
	var paymentRequest dto.PaymentRequest

	err := b.apiTest.UnmarshalResponseBodyPath("data", &paymentRequest)
	if err != nil {
		return err
	}

	if string(paymentRequest.Status) != expectedStatus {
		return fmt.Errorf("expected status %s, got %s", expectedStatus, paymentRequest.Status)
	}

	b.canceledPaymentRequest = &paymentRequest

	return nil
}

func (b *cancelPaymentRequestTest) thePaymentRequestShouldHaveCancelReason(expectedReason string) error {
	if b.canceledPaymentRequest == nil {
		return fmt.Errorf("no canceled payment request available")
	}

	if b.canceledPaymentRequest.CancelReason != expectedReason {
		return fmt.Errorf("expected cancel reason '%s', got '%s'", expectedReason, b.canceledPaymentRequest.CancelReason)
	}

	return nil
}

func (b *cancelPaymentRequestTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		b.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, b.iAmRegisteredOnTheSystem)
	ctx.Step(`^merchants are available:$`, b.merchantsAreAvailable)
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, b.iAmAuthenticatedAsUser)

	// Setup steps
	ctx.Step(`^I have created a payment request to "([^"]*)" for amount "([^"]*)" with note "([^"]*)"$`,
		b.iHaveCreatedAPaymentRequestToForAmountWithNote)
	ctx.Step(
		`^I have created a payment request to "([^"]*)" for amount "([^"]*)" with note "([^"]*)" that expires in the past$`,
		b.iHaveCreatedAPaymentRequestToForAmountWithNoteThatExpiresInThePast)
	ctx.Step(`^I have already cancelled the payment request with reason "([^"]*)"$`,
		b.iHaveAlreadyCancelledThePaymentRequestWithReason)
	ctx.Step(`^I have already accepted the payment request$`, b.iHaveAlreadyAcceptedThePaymentRequest)
	ctx.Step(`^I have declined the payment request with reason "([^"]*)"$`, b.iHaveDeclinedThePaymentRequestWithReason)

	// Action steps
	ctx.Step(`^I cancel the payment request with:$`, b.iCancelThePaymentRequestWith)
	ctx.Step(`^I cancel the payment request with empty reason$`, b.iCancelThePaymentRequestWithEmptyReason)
	ctx.Step(`^I cancel a payment request with id "([^"]*)" with:$`, b.iCancelAPaymentRequestWithIdWith)
	ctx.Step(`^I cancel my own payment request$`, b.iCancelMyOwnPaymentRequest)

	// Validation steps
	ctx.Step(`^the request should succeed with status code (\d+)$`, b.theRequestShouldSucceedWithStatusCode)
	ctx.Step(`^the request should fail with status code (\d+)$`, b.theRequestShouldFailWithStatusCode)
	ctx.Step(`^I should get error message "([^"]*)"$`, b.iShouldGetErrorMessage)
	ctx.Step(`^the payment request should have status "([^"]*)"$`, b.thePaymentRequestShouldHaveStatus)
	ctx.Step(`^the payment request should have cancel reason "([^"]*)"$`, b.thePaymentRequestShouldHaveCancelReason)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := b.PersistDB.TruncateTable(context.Background(), b.Logger, []string{
			"payment_requests", "payment_intents", "users", "currencies", "merchants", "wallets",
		})
		if err != nil {
			return ctx, err
		}

		// Reset state
		b.users = make(map[string]map[string]interface{})
		b.currentUser = ""
		b.accessToken = ""
		b.createdPaymentRequest = nil
		b.canceledPaymentRequest = nil
		b.mockUsers = make([]sso.MockTable, 0)
		b.mockSSO = nil

		return ctx, nil
	})
}
