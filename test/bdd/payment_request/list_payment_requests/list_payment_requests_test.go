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
	"strings"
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

type listPaymentRequestsTest struct {
	test.Instance
	apiTest         src.ApiTest
	pgxSeeder       seed.DB
	users           map[string]map[string]interface{}
	currency        dto.Currency
	merchant        dto.Merchant
	currentUser     string
	accessToken     string
	paymentRequests []*dto.PaymentRequest
	mockSSO         platform.SSO
	mockUsers       []sso.MockTable
	privateKey      *rsa.PrivateKey
	branch          dto.Branch
}

func TestListPaymentRequests(t *testing.T) {
	p := &listPaymentRequestsTest{
		users:           make(map[string]map[string]interface{}),
		mockUsers:       make([]sso.MockTable, 0),
		paymentRequests: make([]*dto.PaymentRequest, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("list-payment-requests-test")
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
	p.apiTest.RunTest(t, "list-payment-requests-test",
		&src.TestOptions{
			Paths: []string{
				"feature/list_payment_requests.feature",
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
func (b *listPaymentRequestsTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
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

func (b *listPaymentRequestsTest) merchantsAreAvailable(merchant *godog.Table) error {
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
func (b *listPaymentRequestsTest) iAmAuthenticatedAsUser(userID string) error {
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

// Setup payment request data
func (b *listPaymentRequestsTest) iHaveReceivedTheFollowingPaymentRequests(requests *godog.Table) error {
	body, err := b.apiTest.ReadRows(requests, nil, true)
	if err != nil {
		return err
	}

	var requestRows []map[string]interface{}

	err = json.Unmarshal([]byte(body), &requestRows)
	if err != nil {
		return err
	}

	for _, requestRow := range requestRows {
		requesterUserID, ok := requestRow["requester_user_id"].(string)
		if !ok {
			return fmt.Errorf("requester_user_id is required")
		}

		amountStr, ok := requestRow["amount"].(string)
		if !ok {
			return fmt.Errorf("amount is required")
		}

		amount, err := decimal.NewFromString(amountStr)
		if err != nil {
			return fmt.Errorf("invalid amount: %v", err)
		}

		note, ok := requestRow["note"].(string)
		if !ok {
			return fmt.Errorf("note is required")
		}

		statusStr, ok := requestRow["status"].(string)
		if !ok {
			statusStr = "PENDING"
		}

		requesterUser, exists := b.users[requesterUserID]
		if !exists {
			return fmt.Errorf("requester user %s not found", requesterUserID)
		}

		requesterSsoID, ok := requesterUser["sso_id"].(string)
		if !ok {
			return fmt.Errorf("sso_id type assertion failed for requester user %s", requesterUserID)
		}

		currentUserData, exists := b.users[b.currentUser]
		if !exists {
			return fmt.Errorf("current user %s not found", b.currentUser)
		}

		payerSsoID, ok := currentUserData["sso_id"].(string)
		if !ok {
			return fmt.Errorf("sso_id type assertion failed for current user %s", b.currentUser)
		}

		// Create payment request directly in database
		paymentRequest := &dto.PaymentRequest{
			ID:          uuid.New(),
			RequesterID: requesterSsoID,
			PayerID:     payerSsoID,
			Amount:      amount,
			CurrencyID:  b.currency.ID,
			Note:        note,
			Status:      dto.PaymentRequestStatus(statusStr),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		// Seed payment request in database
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
		if err != nil {
			return err
		}

		b.paymentRequests = append(b.paymentRequests, paymentRequest)
	}

	return nil
}

func (b *listPaymentRequestsTest) iHaveSentTheFollowingPaymentRequests(requests *godog.Table) error {
	body, err := b.apiTest.ReadRows(requests, nil, true)
	if err != nil {
		return err
	}

	var requestRows []map[string]interface{}

	err = json.Unmarshal([]byte(body), &requestRows)
	if err != nil {
		return err
	}

	for _, requestRow := range requestRows {
		payerUserID, ok := requestRow["payer_user_id"].(string)
		if !ok {
			return fmt.Errorf("payer_user_id is required")
		}

		amountStr, ok := requestRow["amount"].(string)
		if !ok {
			return fmt.Errorf("amount is required")
		}

		amount, err := decimal.NewFromString(amountStr)
		if err != nil {
			return fmt.Errorf("invalid amount: %v", err)
		}

		note, ok := requestRow["note"].(string)
		if !ok {
			return fmt.Errorf("note is required")
		}

		statusStr, ok := requestRow["status"].(string)
		if !ok {
			statusStr = "PENDING"
		}

		payerUser, exists := b.users[payerUserID]
		if !exists {
			return fmt.Errorf("payer user %s not found", payerUserID)
		}

		payerSsoID, ok := payerUser["sso_id"].(string)
		if !ok {
			return fmt.Errorf("sso_id type assertion failed for payer user %s", payerUserID)
		}

		currentUserData, exists := b.users[b.currentUser]
		if !exists {
			return fmt.Errorf("current user %s not found", b.currentUser)
		}

		requesterSsoID, ok := currentUserData["sso_id"].(string)
		if !ok {
			return fmt.Errorf("sso_id type assertion failed for current user %s", b.currentUser)
		}

		// Create payment request directly in database
		paymentRequest := &dto.PaymentRequest{
			ID:          uuid.New(),
			RequesterID: requesterSsoID,
			PayerID:     payerSsoID,
			Amount:      amount,
			CurrencyID:  b.currency.ID,
			Note:        note,
			Status:      dto.PaymentRequestStatus(statusStr),
			CreatedAt:   time.Now(),
			UpdatedAt:   time.Now(),
		}

		// Seed payment request in database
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
		if err != nil {
			return err
		}

		b.paymentRequests = append(b.paymentRequests, paymentRequest)
	}

	return nil
}

// Request operations
func (b *listPaymentRequestsTest) iRequestToListMyPaymentRequestsWithQuery(query *godog.Table) error {
	body, err := b.apiTest.ReadRow(query, nil, true)
	if err != nil {
		return err
	}

	var queryData map[string]interface{}

	err = json.Unmarshal([]byte(body), &queryData)
	if err != nil {
		return err
	}

	// Build query parameters
	queryParams := []string{}

	if per_page, ok := queryData["per_page"].(string); ok && per_page != "" {
		queryParams = append(queryParams, fmt.Sprintf("per_page=%s", per_page))
	}

	if page, ok := queryData["page"].(string); ok && page != "" {
		queryParams = append(queryParams, fmt.Sprintf("page=%s", page))
	}

	if filterStr, ok := queryData["filter"].(string); ok && filterStr != "" {
		queryParams = append(queryParams, fmt.Sprintf("filter=%s", filterStr))
	}

	if search, ok := queryData["search"].(string); ok && search != "" {
		queryParams = append(queryParams, fmt.Sprintf("search=%s", search))
	}

	url := "/api/v2/payment-requests"
	if len(queryParams) > 0 {
		url += "?" + strings.Join(queryParams, "&")
	}

	b.apiTest.Method = http.MethodGet
	b.apiTest.URL = url
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)

	b.apiTest.SendRequest()

	return nil
}

// Validation steps
func (b *listPaymentRequestsTest) theRequestShouldSucceedWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *listPaymentRequestsTest) iShouldGetAListOfPaymentRequests(expectedCount int) error {
	var responseData map[string]interface{}

	err := json.Unmarshal([]byte(b.apiTest.ResponseBody), &responseData)
	if err != nil {
		return err
	}

	data, ok := responseData["data"].([]interface{})
	if !ok {
		return fmt.Errorf("expected data to be an array")
	}

	actualCount := len(data)
	if actualCount != expectedCount {
		return fmt.Errorf("expected %d payment requests, got %d", expectedCount, actualCount)
	}

	return nil
}

func (b *listPaymentRequestsTest) thePaymentRequestsShouldBeOrderedByCreationDate() error {
	var responseData map[string]interface{}

	err := json.Unmarshal([]byte(b.apiTest.ResponseBody), &responseData)
	if err != nil {
		return err
	}

	data, ok := responseData["data"].([]interface{})
	if !ok {
		return fmt.Errorf("expected data to be an array")
	}

	if len(data) < 2 {
		return nil // No need to check ordering with less than 2 items
	}

	for i := 1; i < len(data); i++ {
		current, ok := data[i].(map[string]interface{})
		if !ok {
			return fmt.Errorf("invalid payment request format at index %d", i)
		}

		previous, ok := data[i-1].(map[string]interface{})
		if !ok {
			return fmt.Errorf("invalid payment request format at index %d", i-1)
		}

		currentCreatedAt, ok := current["created_at"].(string)
		if !ok {
			return fmt.Errorf("missing created_at field at index %d", i)
		}

		previousCreatedAt, ok := previous["created_at"].(string)
		if !ok {
			return fmt.Errorf("missing created_at field at index %d", i-1)
		}

		currentTime, err := time.Parse(time.RFC3339, currentCreatedAt)
		if err != nil {
			return fmt.Errorf("invalid created_at format at index %d: %v", i, err)
		}

		previousTime, err := time.Parse(time.RFC3339, previousCreatedAt)
		if err != nil {
			return fmt.Errorf("invalid created_at format at index %d: %v", i-1, err)
		}

		// Assuming descending order (newest first)
		if currentTime.After(previousTime) {
			return fmt.Errorf("payment requests are not ordered by creation date (descending)")
		}
	}

	return nil
}

func (b *listPaymentRequestsTest) allPaymentRequestsShouldHaveStatus(expectedStatus string) error {
	var responseData map[string]interface{}

	err := json.Unmarshal([]byte(b.apiTest.ResponseBody), &responseData)
	if err != nil {
		return err
	}

	data, ok := responseData["data"].([]interface{})
	if !ok {
		return fmt.Errorf("expected data to be an array")
	}

	for i, item := range data {
		paymentRequest, ok := item.(map[string]interface{})
		if !ok {
			return fmt.Errorf("invalid payment request format at index %d", i)
		}

		status, ok := paymentRequest["status"].(string)
		if !ok {
			return fmt.Errorf("missing status field at index %d", i)
		}

		if status != expectedStatus {
			return fmt.Errorf("payment request at index %d has status %s, expected %s", i, status, expectedStatus)
		}
	}

	return nil
}

func (b *listPaymentRequestsTest) theFirstPaymentRequestShouldContainInTheNote(expectedText string) error {
	var responseData map[string]interface{}

	err := json.Unmarshal([]byte(b.apiTest.ResponseBody), &responseData)
	if err != nil {
		return err
	}

	data, ok := responseData["data"].([]interface{})
	if !ok {
		return fmt.Errorf("expected data to be an array")
	}

	if len(data) == 0 {
		return fmt.Errorf("no payment requests found")
	}

	firstRequest, ok := data[0].(map[string]interface{})
	if !ok {
		return fmt.Errorf("invalid first payment request format")
	}

	note, ok := firstRequest["note"].(string)
	if !ok {
		return fmt.Errorf("missing note field in first payment request")
	}

	if !strings.Contains(strings.ToLower(note), strings.ToLower(expectedText)) {
		return fmt.Errorf("first payment request note '%s' does not contain '%s'", note, expectedText)
	}

	return nil
}

func (b *listPaymentRequestsTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		b.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, b.iAmRegisteredOnTheSystem)
	ctx.Step(`^merchants are available:$`, b.merchantsAreAvailable)

	// Authentication steps
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, b.iAmAuthenticatedAsUser)

	// Setup payment request data
	ctx.Step(`^I have received the following payment requests:$`, b.iHaveReceivedTheFollowingPaymentRequests)
	ctx.Step(`^I have sent the following payment requests:$`, b.iHaveSentTheFollowingPaymentRequests)

	// Request operations
	ctx.Step(`^I request to list my payment requests with query:$`, b.iRequestToListMyPaymentRequestsWithQuery)

	// Validation steps
	ctx.Step(`^the request should succeed with status code (\d+)$`, b.theRequestShouldSucceedWithStatusCode)
	ctx.Step(`^I should get a list of (\d+) payment requests$`, b.iShouldGetAListOfPaymentRequests)
	ctx.Step(`^the payment requests should be ordered by creation date$`,
		b.thePaymentRequestsShouldBeOrderedByCreationDate)
	ctx.Step(`^all payment requests should have status "([^"]*)"$`, b.allPaymentRequestsShouldHaveStatus)
	ctx.Step(`^the first payment request should contain "([^"]*)" in the note$`,
		b.theFirstPaymentRequestShouldContainInTheNote)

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
			b.paymentRequests = make([]*dto.PaymentRequest, 0)
			b.mockUsers = make([]sso.MockTable, 0)
			b.mockSSO = nil

			return ctx, nil
		})
}
