package list_user_transfers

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
	"time"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"github.com/spf13/viper"
	"go.uber.org/zap"
)

type listUserMoneyRequestsTest struct {
	test.Instance
	apiTest          src.ApiTest
	pgxSeeder        seed.DB
	users            map[string]map[string]interface{}
	currency         dto.Currency
	currentUser      string
	accessToken      string
	lastResponse     []dto.MoneyRequest
	createdTransfers []dto.MoneyRequest
	mockSSO          platform.SSO
	mockUsers        []sso.MockTable
	privateKey       *rsa.PrivateKey
	queryParams      map[string]interface{}
}

func TestListUserMoneyRequests(t *testing.T) {
	p := &listUserMoneyRequestsTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("list-user-money-requests-test")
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
	p.apiTest.RunTest(t, "list-user-money-requests-test",
		&src.TestOptions{
			Paths: []string{
				"feature/list_user_money_requests.feature",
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
func (b *listUserMoneyRequestsTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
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
func (b *listUserMoneyRequestsTest) iAmAuthenticatedAsUser(userID string) error {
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

// Transfer creation steps
func (b *listUserMoneyRequestsTest) iHaveCreatedTheFollowingDirectTransfers(transfers *godog.Table) error {
	transferRows, err := b.apiTest.ReadRows(transfers, nil, true)
	if err != nil {
		return err
	}

	var transferData []map[string]interface{}

	err = json.Unmarshal([]byte(transferRows), &transferData)
	if err != nil {
		return err
	}

	b.createdTransfers = make([]dto.MoneyRequest, 0)

	for _, transferRow := range transferData {
		recipientUserID, ok := transferRow["recipient_user_id"].(string)
		if !ok {
			return fmt.Errorf("recipient_user_id is required")
		}

		amountStr, ok := transferRow["amount"].(string)
		if !ok {
			return fmt.Errorf("amount is required")
		}

		amount, err := decimal.NewFromString(amountStr)
		if err != nil {
			return fmt.Errorf("invalid amount: %v", err)
		}

		note, ok := transferRow["note"].(string)
		if !ok {
			note = ""
		}

		// Get recipient user data
		recipientData, exists := b.users[recipientUserID]
		if !exists {
			return fmt.Errorf("recipient user %s not found", recipientUserID)
		}

		recipientSSO, ok := recipientData["sso_id"].(string)
		if !ok {
			return fmt.Errorf("invalid sso_id for recipient user %s", recipientUserID)
		}

		// Create payment intent for this transfer
		paymentIntentID := uuid.New()

		participantSSO, ok := b.users[b.currentUser]["sso_id"].(string)
		if !ok {
			return fmt.Errorf("invalid sso_id for current user %s", b.currentUser)
		}

		err = b.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                  paymentIntentID,
				"amount":              amount,
				"currency_id":         b.currency.ID,
				"description":         note,
				"status":              constant.StatusPending,
				"payment_type":        constant.PaymentTypeP2P,
				"payer_user_id":       recipientSSO,
				"participant_user_id": participantSSO,
				"bill_ref_no":         fmt.Sprintf("TXN-%s", uuid.NewString()[:8]),
				"split_bill":          constant.StatusBoolNO,
				"config_version":      "1",
				"created_at":          time.Now().Add(-time.Duration(len(b.createdTransfers)) * time.Minute),
			},
		})
		if err != nil {
			return err
		}

		// Store created transfer info
		transfer := dto.MoneyRequest{
			ID:          paymentIntentID,
			RequesterID: participantSSO,
			FromUserID:  recipientSSO,
			Amount:      amount,
			Note:        note,
			Status:      constant.StatusPending,
			CreatedAt:   time.Now().Add(-time.Duration(len(b.createdTransfers)) * time.Minute),
		}

		b.createdTransfers = append(b.createdTransfers, transfer)
	}

	return nil
}

// Request steps
func (b *listUserMoneyRequestsTest) iRequestToListMyTransfersWithQuery(query *godog.Table) error {
	body, err := b.apiTest.ReadRow(query, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &b.queryParams)
	if err != nil {
		return err
	}

	// Build query string
	queryString := ""
	if limit, ok := b.queryParams["limit"]; ok {
		queryString += fmt.Sprintf("limit=%v", limit)
	}

	if offset, ok := b.queryParams["offset"]; ok {
		if queryString != "" {
			queryString += "&"
		}

		queryString += fmt.Sprintf("offset=%v", offset)
	}

	url := "/api/v2/money-requests"
	if queryString != "" {
		url += "?" + queryString
	}

	b.apiTest.Method = http.MethodGet
	b.apiTest.URL = url
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)
	b.apiTest.Body = ""

	b.apiTest.SendRequest()

	return nil
}

// Validation steps
func (b *listUserMoneyRequestsTest) theRequestShouldSucceedWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *listUserMoneyRequestsTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *listUserMoneyRequestsTest) iShouldGetAListOfTransfers(expectedCount int) error {
	var transfers []dto.MoneyRequest
	if err := b.apiTest.UnmarshalResponseBodyPath("data", &transfers); err != nil {
		return err
	}

	if len(transfers) != expectedCount {
		return fmt.Errorf("expected %d money requests, got %d", expectedCount, len(transfers))
	}

	b.lastResponse = transfers

	return nil
}

func (b *listUserMoneyRequestsTest) theTransfersShouldBeOrderedByCreationDate() error {
	if len(b.lastResponse) <= 1 {
		return nil // No ordering to check for 0 or 1 item
	}

	// Check that money requests are ordered by creation date (newest first)
	for i := 0; i < len(b.lastResponse)-1; i++ {
		if b.lastResponse[i].CreatedAt.Before(b.lastResponse[i+1].CreatedAt) {
			return fmt.Errorf("money requests are not properly ordered by creation date")
		}
	}

	return nil
}

func (b *listUserMoneyRequestsTest) iShouldGetErrorMessage(expectedMessage string) error {
	return b.apiTest.AssertStringValueOnPathInResponse("error.message", expectedMessage)
}

func (b *listUserMoneyRequestsTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		b.apiTest.SetHeader("Content-Type", "application/json")
		b.queryParams = make(map[string]interface{})

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, b.iAmRegisteredOnTheSystem)

	// Authentication steps
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, b.iAmAuthenticatedAsUser)

	// Money request creation steps
	ctx.Step(`^I have created the following money requests:$`, b.iHaveCreatedTheFollowingDirectTransfers)

	// Request steps
	ctx.Step(`^I request to list my money requests with query:$`, b.iRequestToListMyTransfersWithQuery)

	// Validation steps
	ctx.Step(`^the request should succeed with status code (\d+)$`, b.theRequestShouldSucceedWithStatusCode)
	ctx.Step(`^the request should fail with status code (\d+)$`, b.theRequestShouldFailWithStatusCode)
	ctx.Step(`^I should get a list of (\d+) money requests$`, b.iShouldGetAListOfTransfers)
	ctx.Step(`^the money requests should be ordered by creation date$`, b.theTransfersShouldBeOrderedByCreationDate)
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
		b.createdTransfers = nil
		b.mockUsers = make([]sso.MockTable, 0)
		b.mockSSO = nil
		b.queryParams = make(map[string]interface{})

		return ctx, nil
	})
}
