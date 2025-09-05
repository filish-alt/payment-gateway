package decline_transfer_request

import (
	"context"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/platform"
	"paymentgateway/platform/utils"
	"paymentgateway/test"
	"paymentgateway/test/seeds"
	"testing"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type declineMoneyRequestTest struct {
	test.Instance
	apiTest         src.ApiTest
	pgxSeeder       seed.DB
	users           map[string]map[string]interface{}
	currency        dto.Currency
	currentUser     string
	accessToken     string
	lastResponse    *dto.MoneyRequest
	createdTransfer *dto.MoneyRequest
	mockSSO         platform.SSO
	mockUsers       []sso.MockTable
	privateKey      *rsa.PrivateKey
}

func TestDeclineMoneyRequest(t *testing.T) {
	p := &declineMoneyRequestTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("decline-money-request-test")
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
	p.apiTest.RunTest(t, "decline-money-request-test",
		&src.TestOptions{
			Paths: []string{
				"feature/decline_money_request.feature",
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
func (b *declineMoneyRequestTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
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

		// Store user data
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

	// Create currency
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

	return nil
}

// Authentication steps
func (b *declineMoneyRequestTest) iAmAuthenticatedAsUser(userID string) error {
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
func (b *declineMoneyRequestTest) iHaveAPendingMoneyRequest(request *godog.Table) error {
	return b.createMoneyRequest(request, constant.StatusPending)
}

func (b *declineMoneyRequestTest) iHaveADeclinedMoneyRequest(request *godog.Table) error {
	return b.createMoneyRequest(request, constant.StatusDeclined)
}

func (b *declineMoneyRequestTest) createMoneyRequest(request *godog.Table, status constant.Status) error {
	body, err := b.apiTest.ReadRow(request, nil, true)
	if err != nil {
		return err
	}

	var requestData map[string]interface{}

	err = json.Unmarshal([]byte(body), &requestData)
	if err != nil {
		return err
	}

	senderUserID, ok := requestData["sender_user_id"].(string)
	if !ok {
		return fmt.Errorf("sender_user_id is required")
	}

	amountStr, ok := requestData["amount"].(string)
	if !ok {
		return fmt.Errorf("amount is required")
	}

	amount, err := decimal.NewFromString(amountStr)
	if err != nil {
		return fmt.Errorf("invalid amount: %v", err)
	}

	note, ok := requestData["note"].(string)
	if !ok {
		note = ""
	}

	// Get sender user data
	senderData, exists := b.users[senderUserID]
	if !exists {
		return fmt.Errorf("sender user %s not found", senderUserID)
	}

	senderSSO, ok := senderData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sender user sso_id is not a string")
	}

	// Create payment intent for this money request
	paymentIntentID := uuid.New()

	ssoID, ok := b.users[b.currentUser]["sso_id"].(string)
	if !ok {
		return fmt.Errorf("current user sso_id is not a string")
	}

	err = b.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                  paymentIntentID,
			"amount":              amount,
			"currency_id":         b.currency.ID,
			"description":         note,
			"status":              status,
			"payment_type":        constant.PaymentTypeP2P,
			"payer_user_id":       ssoID,
			"participant_user_id": senderSSO,
			"bill_ref_no":         fmt.Sprintf("REQ-%s", uuid.NewString()[:8]),
			"split_bill":          constant.StatusBoolNO,
			"config_version":      "1",
		},
	})
	if err != nil {
		return err
	}

	// Store created money request
	b.createdTransfer = &dto.MoneyRequest{
		ID:          paymentIntentID,
		RequesterID: senderSSO,
		FromUserID:  ssoID,
		Amount:      amount,
		Note:        note,
		Status:      status,
	}

	return nil
}

// Decline money request steps
func (b *declineMoneyRequestTest) iDeclineTheMoneyRequestWithReason(reason string) error {
	if b.createdTransfer == nil {
		return fmt.Errorf("no money request created yet")
	}

	requestBody := map[string]interface{}{
		"reason": reason,
	}

	js, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	b.apiTest.Method = http.MethodPost
	b.apiTest.URL = fmt.Sprintf("/api/v2/money-requests/%s/decline", b.createdTransfer.ID.String())
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)
	b.apiTest.Body = string(js)

	b.apiTest.SendRequest()

	return nil
}

func (b *declineMoneyRequestTest) iDeclineMoneyRequestWithInvalidIDAndReason(invalidID, reason string) error {
	requestBody := map[string]interface{}{
		"reason": reason,
	}

	js, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	b.apiTest.Method = http.MethodPost
	b.apiTest.URL = fmt.Sprintf("/api/v2/money-requests/%s/decline", invalidID)
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)
	b.apiTest.Body = string(js)

	b.apiTest.SendRequest()

	return nil
}

// Validation steps
func (b *declineMoneyRequestTest) theRequestShouldSucceedWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *declineMoneyRequestTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *declineMoneyRequestTest) theMoneyRequestShouldBeUpdatedToDeclinedStatus() error {
	var request dto.MoneyRequest
	if err := b.apiTest.UnmarshalResponseBodyPath("data", &request); err != nil {
		return err
	}

	if request.Status != constant.StatusDeclined {
		return fmt.Errorf("expected request status to be DECLINED, got %s", request.Status)
	}

	b.lastResponse = &request

	return nil
}

func (b *declineMoneyRequestTest) theReturnedMoneyRequestShouldHaveTheOriginalData() error {
	if b.lastResponse == nil {
		return fmt.Errorf("no request response available")
	}

	if b.createdTransfer == nil {
		return fmt.Errorf("no created request to compare against")
	}

	// Verify that the returned data matches the original created request (except status)
	if b.lastResponse.ID != b.createdTransfer.ID {
		return fmt.Errorf("returned request ID doesn't match original")
	}

	if b.lastResponse.Amount.Cmp(b.createdTransfer.Amount) != 0 {
		return fmt.Errorf("returned request amount doesn't match original")
	}

	return nil
}

func (b *declineMoneyRequestTest) iShouldGetErrorMessage(expectedMessage string) error {
	return b.apiTest.AssertStringValueOnPathInResponse("error.message", expectedMessage)
}

func (b *declineMoneyRequestTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		b.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, b.iAmRegisteredOnTheSystem)

	// Authentication steps
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, b.iAmAuthenticatedAsUser)

	// Money request creation steps
	ctx.Step(`^I have a pending money request:$`, b.iHaveAPendingMoneyRequest)
	ctx.Step(`^I have a declined money request:$`, b.iHaveADeclinedMoneyRequest)

	// Decline money request steps
	ctx.Step(
		`^I decline the money request with reason "([^"]*)"$`,
		b.iDeclineTheMoneyRequestWithReason,
	)
	ctx.Step(
		`^I decline money request with invalid ID "([^"]*)" and reason "([^"]*)"$`,
		b.iDeclineMoneyRequestWithInvalidIDAndReason,
	)

	// Validation steps
	ctx.Step(`^the request should succeed with status code (\d+)$`, b.theRequestShouldSucceedWithStatusCode)
	ctx.Step(`^the request should fail with status code (\d+)$`, b.theRequestShouldFailWithStatusCode)
	ctx.Step(
		`^the money request should be updated to declined status$`,
		b.theMoneyRequestShouldBeUpdatedToDeclinedStatus,
	)
	ctx.Step(
		`^the returned money request should have the original data$`,
		b.theReturnedMoneyRequestShouldHaveTheOriginalData,
	)
	ctx.Step(`^I should get error message "([^"]*)"$`, b.iShouldGetErrorMessage)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := b.PersistDB.TruncateTable(context.Background(), b.Logger,
			[]string{
				"payment_intents",
				"wallets",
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
		b.lastResponse = nil
		b.createdTransfer = nil
		b.mockUsers = make([]sso.MockTable, 0)
		b.mockSSO = nil

		return ctx, nil
	})
}
