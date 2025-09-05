package cancel_money_request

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

type cancelMoneyRequestTest struct {
	test.Instance
	apiTest        src.ApiTest
	pgxSeeder      seed.DB
	users          map[string]map[string]interface{}
	currency       dto.Currency
	currentUser    string
	accessToken    string
	createdRequest *dto.MoneyRequest
	lastResponse   *dto.MoneyRequest
	mockSSO        platform.SSO
	mockUsers      []sso.MockTable
	privateKey     *rsa.PrivateKey
}

func TestCancelMoneyRequest(t *testing.T) {
	p := &cancelMoneyRequestTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("cancel-money-request-test")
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
	p.apiTest.RunTest(t, "cancel-money-request-test",
		&src.TestOptions{
			Paths: []string{
				"feature/cancel_money_request.feature",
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
func (c *cancelMoneyRequestTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
	body, err := c.apiTest.ReadRows(users, nil, true)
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

		if err := seeds.CreateUsers(c.PersistDB.Pool, seeds.UserInfo{
			ID:         uID,
			FirstName:  firstName,
			MiddleName: middleName,
			LastName:   lastName,
			Email:      email,
			Phone:      phone,
			Gender:     "UNSPECIFIED",
			UserName:   userID,
			Password:   fmt.Sprintf("password_for_%s", userID),
		}, c.Logger); err != nil {
			return err
		}

		c.mockUsers = append(c.mockUsers, mockUser)

		// Store user data
		c.users[userID] = map[string]interface{}{
			"id":                      uuid.NewString(),
			"sso_id":                  uID.String(),
			"wallet_id":               walletID,
			"pg_receivable_wallet_id": walletID + "-receivable",
			"status":                  string(constant.StatusActive),
		}

		// Seed user in payment gateway database
		err = c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           c.users[userID],
		})
		if err != nil {
			c.Logger.Error(context.Background(), "failed to seed user", zap.Error(err))
			return err
		}
	}

	// Initialize mock SSO with the created users
	c.mockSSO = sso.InitMockSSO(c.mockUsers, viper.GetString("service.sso.client_id"), c.privateKey, c.Logger)

	// Replace the platform SSO with our mock
	c.Platform.SSO = c.mockSSO

	// Create currency
	c.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           c.currency,
	})
	if err != nil {
		return err
	}

	return nil
}

func (c *cancelMoneyRequestTest) iAmAuthenticatedAsUser(userID string) error {
	user, exists := c.users[userID]
	if !exists {
		return fmt.Errorf("user %s not found", userID)
	}

	c.currentUser = userID

	uID, ok := user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	token, err := sso.GetAccessTokenFor(uID, &c.Platform.SSO)
	if err != nil {
		return fmt.Errorf("failed to get access token: %v", err)
	}

	c.accessToken = token

	_, err = c.Module.Auth.HandleSession(context.Background(), uID, dto.ClientInfo{
		DeviceFingerprint: "test-device-fingerprint",
	})

	return err
}

func (c *cancelMoneyRequestTest) iHaveCreatedAMoneyRequestWithTheFollowingDetails(requestDetails *godog.Table) error {
	body, err := c.apiTest.ReadRow(requestDetails, nil, true)
	if err != nil {
		return err
	}

	var requestData map[string]interface{}

	err = json.Unmarshal([]byte(body), &requestData)
	if err != nil {
		return err
	}

	fromUserID, ok := requestData["from_user_id"].(string)
	if !ok {
		return fmt.Errorf("from_user_id is required")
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

	// Get from user data
	fromUserData, exists := c.users[fromUserID]
	if !exists {
		return fmt.Errorf("from user %s not found", fromUserID)
	}

	fromUserSSO, ok := fromUserData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("from user sso_id is not a string")
	}

	// Create payment intent for this money request
	paymentIntentID := uuid.New()

	requesterSSO, ok := c.users[c.currentUser]["sso_id"].(string)
	if !ok {
		return fmt.Errorf("requester user sso_id is not a string")
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                  paymentIntentID,
			"amount":              amount,
			"currency_id":         c.currency.ID,
			"description":         note,
			"status":              constant.StatusPending,
			"payment_type":        constant.PaymentTypeP2P,
			"payer_user_id":       fromUserSSO,
			"participant_user_id": requesterSSO,
			"bill_ref_no":         fmt.Sprintf("REQ-%s", uuid.NewString()[:8]),
			"split_bill":          constant.StatusBoolNO,
			"config_version":      "1",
		},
	})
	if err != nil {
		return err
	}

	// Store created money request
	c.createdRequest = &dto.MoneyRequest{
		ID:          paymentIntentID,
		RequesterID: requesterSSO,
		FromUserID:  fromUserSSO,
		Amount:      amount,
		Note:        note,
		Status:      constant.StatusPending,
	}

	return nil
}

func (c *cancelMoneyRequestTest) theMoneyRequestStatusHasBeenUpdatedTo(status string) error {
	if c.createdRequest == nil {
		return fmt.Errorf("no money request created")
	}

	// Update the payment intent status directly in the database
	_, err := c.Conn.Exec(context.Background(),
		"UPDATE payment_intents SET status = $1, updated_at = NOW() WHERE id = $2",
		status, c.createdRequest.ID)
	if err != nil {
		return fmt.Errorf("failed to update payment intent status: %v", err)
	}

	return nil
}

func (c *cancelMoneyRequestTest) iCancelTheMoneyRequestWithTheFollowingDetails(cancelDetails *godog.Table) error {
	if c.createdRequest == nil {
		return fmt.Errorf("no money request created")
	}

	body, err := c.apiTest.ReadRow(cancelDetails, nil, true)
	if err != nil {
		return err
	}

	var cancelData map[string]interface{}

	err = json.Unmarshal([]byte(body), &cancelData)
	if err != nil {
		return err
	}

	reason, ok := cancelData["reason"].(string)
	if !ok {
		reason = ""
	}

	// Create the cancel request
	requestBody := map[string]interface{}{
		"reason": reason,
	}

	js, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = fmt.Sprintf("/api/v2/money-requests/%s/cancel", c.createdRequest.ID.String())
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.accessToken)
	c.apiTest.Body = string(js)

	c.apiTest.SendRequest()

	return nil
}

func (c *cancelMoneyRequestTest) iCancelTheMoneyRequestWithNoReason() error {
	if c.createdRequest == nil {
		return fmt.Errorf("no money request created")
	}

	// Create the cancel request with empty reason
	requestBody := map[string]interface{}{
		"reason": "",
	}

	js, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = fmt.Sprintf("/api/v2/money-requests/%s/cancel", c.createdRequest.ID.String())
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.accessToken)
	c.apiTest.Body = string(js)

	c.apiTest.SendRequest()

	return nil
}

func (c *cancelMoneyRequestTest) iCancelAMoneyRequestWithInvalidID(invalidID string) error {
	// Create the cancel request
	requestBody := map[string]interface{}{
		"reason": "Test reason",
	}

	js, err := json.Marshal(requestBody)
	if err != nil {
		return err
	}

	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = fmt.Sprintf("/api/v2/money-requests/%s/cancel", invalidID)
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.accessToken)
	c.apiTest.Body = string(js)

	c.apiTest.SendRequest()

	return nil
}

func (c *cancelMoneyRequestTest) theMoneyRequestShouldBeCancelledSuccessfully() error {
	return c.apiTest.AssertStatusCode(http.StatusOK)
}

func (c *cancelMoneyRequestTest) theMoneyRequestShouldHaveStatus(expectedStatus string) error {
	var request dto.MoneyRequest
	if err := c.apiTest.UnmarshalResponseBodyPath("data", &request); err != nil {
		return err
	}

	if string(request.Status) != expectedStatus {
		return fmt.Errorf("expected status %s but got %s", expectedStatus, request.Status)
	}

	c.lastResponse = &request

	return nil
}

func (c *cancelMoneyRequestTest) theRequestShouldFailWithStatusCode(statusCode int) error {
	return c.apiTest.AssertStatusCode(statusCode)
}

func (c *cancelMoneyRequestTest) iShouldGetErrorMessage(message string) error {
	return c.apiTest.AssertStringValueOnPathInResponse("error.message", message)
}

func (c *cancelMoneyRequestTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		c.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, c.iAmRegisteredOnTheSystem)

	// Authentication steps
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, c.iAmAuthenticatedAsUser)

	// Money request creation steps
	ctx.Step(
		`^I have created a money request with the following details:$`,
		c.iHaveCreatedAMoneyRequestWithTheFollowingDetails)
	ctx.Step(`^the money request status has been updated to "([^"]*)"$`, c.theMoneyRequestStatusHasBeenUpdatedTo)

	// Cancel money request steps
	ctx.Step(`^I cancel the money request with the following details:$`, c.iCancelTheMoneyRequestWithTheFollowingDetails)
	ctx.Step(`^I cancel the money request with no reason$`, c.iCancelTheMoneyRequestWithNoReason)
	ctx.Step(`^I cancel a money request with invalid ID "([^"]*)"$`, c.iCancelAMoneyRequestWithInvalidID)

	// Validation steps
	ctx.Step(`^the money request should be cancelled successfully$`, c.theMoneyRequestShouldBeCancelledSuccessfully)
	ctx.Step(`^the money request should have status "([^"]*)"$`, c.theMoneyRequestShouldHaveStatus)
	ctx.Step(`^the request should fail with status code (\d+)$`, c.theRequestShouldFailWithStatusCode)
	ctx.Step(`^I should get error message "([^"]*)"$`, c.iShouldGetErrorMessage)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := c.PersistDB.TruncateTable(context.Background(), c.Logger,
			[]string{
				"payment_intents",
				"wallets",
				"users",
				"currencies",
			})
		if err != nil {
			c.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		// Reset test state
		c.users = make(map[string]map[string]interface{})
		c.currentUser = ""
		c.accessToken = ""
		c.lastResponse = nil
		c.createdRequest = nil
		c.mockUsers = make([]sso.MockTable, 0)
		c.mockSSO = nil

		return ctx, nil
	})
}
