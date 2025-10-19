package get_user_bill_share_requests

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

type getUserBillShareRequestsTest struct {
	test.Instance
	apiTest              src.ApiTest
	pgxSeeder            seed.DB
	users                map[string]map[string]interface{}
	currency             dto.Currency
	merchant             dto.Merchant
	paymentID            uuid.UUID
	payment              dto.InitPaymentIntent
	currentUser          string
	accessToken          string
	lastRequestsResponse []dto.BillShareRequest
	createdBillShares    []*dto.BillShare
	mockSSO              platform.SSO
	mockUsers            []sso.MockTable
	privateKey           *rsa.PrivateKey
	branch               dto.Branch
}

func TestGetUserBillShareRequests(t *testing.T) {
	p := &getUserBillShareRequestsTest{
		users:             make(map[string]map[string]interface{}),
		mockUsers:         make([]sso.MockTable, 0),
		createdBillShares: make([]*dto.BillShare, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("get-user-bill-share-requests-test")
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
	p.apiTest.RunTest(t, "get-user-bill-share-requests-test",
		&src.TestOptions{
			Paths: []string{
				"feature/get_user_bill_share_requests.feature",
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

// Background steps (similar to other tests)
func (b *getUserBillShareRequestsTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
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

func (b *getUserBillShareRequestsTest) merchantsAreAvailable(merchant *godog.Table) error {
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

func (b *getUserBillShareRequestsTest) paymentIntentsAreCreated(payment *godog.Table) error {
	userData, exists := b.users[b.currentUser]
	if !exists {
		return fmt.Errorf("current user %s not found", b.currentUser)
	}

	body, err := b.apiTest.ReadRow(payment, []src.Type{
		{
			Column: "amount",
			Kind:   src.Any,
		},
		{
			Column: "currency",
			Kind:   src.Any,
		},
		{
			Column: "split_bill",
			Kind:   src.Any,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &b.payment)
	if err != nil {
		return err
	}

	b.payment.BranchID = b.branch.ID
	b.payment.CurrencyID = b.currency.ID

	uID, ok := userData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	user, err := b.PersistDB.GetUserByID(context.Background(), uID)
	if err != nil {
		return err
	}

	cus, err := b.PersistDB.CreateCustomer(context.Background(), db.CreateCustomerParams{
		MerchantID:  b.merchant.ID,
		PhoneNumber: user.Phone.String,
		FullName:    sql.StringOrNull(user.FirstName.String + " " + user.LastName.String),
		Email:       sql.StringOrNull(user.Email.String),
	})
	if err != nil {
		return err
	}

	pID := uuid.New()
	b.paymentID = pID
	b.payment.Customer.ID = cus.ID

	wallet, err := b.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), b.merchant.ID)
	if err != nil {
		return err
	}

	err = b.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     pID,
			"amount":                 b.payment.Amount,
			"currency_id":            b.payment.CurrencyID,
			"branch_id":              b.payment.BranchID,
			"customer_id":            b.payment.Customer.ID,
			"merchant_id":            b.merchant.ID,
			"status":                 constant.StatusSucceeded,
			"bill_ref_no":            b.payment.BillRefNO,
			"description":            b.payment.Description,
			"return_url":             b.payment.ReturnURL,
			"callback_url":           b.payment.CallBackURL,
			"payment_type":           constant.PaymentTypeOneTime,
			"third_party_payment_id": uuid.NewString(),
			"wallet_id":              wallet.ID,
		},
	})
	if err != nil {
		return err
	}

	return nil
}

// Authentication steps
func (b *getUserBillShareRequestsTest) iAmAuthenticatedAsUser(userID string) error {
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

// Bill share creation (reused for setup)
func (b *getUserBillShareRequestsTest) iCreateABillShareWithTheFollowingDetails(shareDetails *godog.Table) error {
	body, err := b.apiTest.ReadRow(shareDetails, nil, true)
	if err != nil {
		return err
	}

	var shareData map[string]interface{}

	err = json.Unmarshal([]byte(body), &shareData)
	if err != nil {
		return err
	}

	// Extract share type from the data
	shareType, ok := shareData["share_type"].(string)
	if !ok {
		return fmt.Errorf("share_type is required")
	}

	return b.createBillShareRequest(shareData, shareType)
}

func (b *getUserBillShareRequestsTest) createBillShareRequest(
	shareData map[string]interface{}, shareType string,
) error {
	note, ok := shareData["note"].(string)
	if !ok && shareData["note"] != nil {
		return fmt.Errorf("invalid type for note")
	}

	participantsStr, ok := shareData["participants"].(string)
	if !ok && shareData["participants"] != nil {
		return fmt.Errorf("invalid type for participants")
	}

	// Use stored payment intent ID from the test setup
	paymentIntentID := b.paymentID

	participants := []dto.CreateBillShareParticipant{}

	if shareType == "EQUAL" && participantsStr != "" {
		parsedParticipants, err := b.parseEqualParticipants(participantsStr)
		if err != nil {
			return err
		}

		participants = append(participants, parsedParticipants...)
	}

	// Create the request body
	requestBody := map[string]interface{}{
		"share_type":        shareType,
		"participants":      participants,
		"payment_intent_id": paymentIntentID,
	}

	// Add optional fields if they exist
	if note != "" {
		requestBody["note"] = note
	}

	b.apiTest.SetBodyMap(requestBody)
	b.apiTest.Method = http.MethodPost
	b.apiTest.URL = "/api/v2/bill-shares"
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)

	b.apiTest.SendRequest()

	return nil
}

func (b *getUserBillShareRequestsTest) parseEqualParticipants(
	participantsStr string,
) ([]dto.CreateBillShareParticipant, error) {
	participants := []dto.CreateBillShareParticipant{}
	if participantsStr == "" {
		return participants, nil
	}

	participantIDs := strings.Split(participantsStr, ",")
	for _, participantID := range participantIDs {
		participantID = strings.TrimSpace(participantID)

		userData, exists := b.users[participantID]
		if !exists {
			return nil, fmt.Errorf("current user %s not found", b.currentUser)
		}

		ssoID, ok := userData["sso_id"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid sso_id type for participant %s", participantID)
		}

		participants = append(participants, dto.CreateBillShareParticipant{
			UserID: ssoID,
			Amount: decimal.Zero,
		})
	}

	return participants, nil
}
func (b *getUserBillShareRequestsTest) theBillShareShouldBeCreatedSuccessfully() error {
	if err := b.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	var billShare dto.BillShare
	if err := b.apiTest.UnmarshalResponseBodyPath("data", &billShare); err != nil {
		return err
	}

	b.createdBillShares = append(b.createdBillShares, &billShare)

	return nil
}

// Get bill share requests steps
func (b *getUserBillShareRequestsTest) iGetMyBillShareRequests() error {
	b.apiTest.Method = http.MethodGet
	b.apiTest.URL = "/api/v2/bill-shares/requests"
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)
	b.apiTest.Body = ""

	b.apiTest.SendRequest()

	return nil
}

// Validation steps
func (b *getUserBillShareRequestsTest) theRequestsShouldBeRetrievedSuccessfully() error {
	if err := b.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	var requests []dto.BillShareRequest
	if err := b.apiTest.UnmarshalResponseBodyPath("data", &requests); err != nil {
		return err
	}

	b.lastRequestsResponse = requests

	return nil
}

func (b *getUserBillShareRequestsTest) iShouldHaveBillShareRequests(expectedCount int) error {
	if b.lastRequestsResponse == nil {
		return fmt.Errorf("no requests response available")
	}

	if len(b.lastRequestsResponse) != expectedCount {
		return fmt.Errorf("expected %d requests, got %d", expectedCount, len(b.lastRequestsResponse))
	}

	return nil
}

func (b *getUserBillShareRequestsTest) theFirstRequestShouldHaveDescription(expectedDescription string) error {
	if len(b.lastRequestsResponse) == 0 {
		return fmt.Errorf("no requests available")
	}

	if b.lastRequestsResponse[0].Note != expectedDescription {
		return fmt.Errorf("expected note '%s', got '%s'", expectedDescription, b.lastRequestsResponse[0].Note)
	}

	return nil
}

func (b *getUserBillShareRequestsTest) theFirstRequestShouldHaveStatus(expectedStatus string) error {
	if len(b.lastRequestsResponse) == 0 {
		return fmt.Errorf("no requests available")
	}

	if string(b.lastRequestsResponse[0].Status) != expectedStatus {
		return fmt.Errorf("expected status %s, got %s", expectedStatus, b.lastRequestsResponse[0].Status)
	}

	return nil
}

func (b *getUserBillShareRequestsTest) theFirstRequestShouldHaveShareType(expectedShareType string) error {
	if len(b.lastRequestsResponse) == 0 {
		return fmt.Errorf("no requests available")
	}

	if string(b.lastRequestsResponse[0].ShareType) != expectedShareType {
		return fmt.Errorf("expected share type %s, got %s", expectedShareType, b.lastRequestsResponse[0].ShareType)
	}

	return nil
}

func (b *getUserBillShareRequestsTest) theFirstRequestPayerShouldBe(expectedPayer string) error {
	if len(b.lastRequestsResponse) == 0 {
		return fmt.Errorf("no requests available")
	}

	user, ok := b.users[expectedPayer]
	if !ok {
		return fmt.Errorf("user not found")
	}

	ssoID, ok := user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for user %s", expectedPayer)
	}

	if b.lastRequestsResponse[0].PayerID != ssoID {
		return fmt.Errorf("expected payer %s, got %s", expectedPayer, b.lastRequestsResponse[0].PayerID)
	}

	return nil
}

func (b *getUserBillShareRequestsTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		b.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, b.iAmRegisteredOnTheSystem)
	ctx.Step(`^merchants are available:$`, b.merchantsAreAvailable)
	ctx.Step(`^payment intents are created:$`, b.paymentIntentsAreCreated)

	// Authentication steps
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, b.iAmAuthenticatedAsUser)

	// Bill share creation steps (for setup)
	ctx.Step(`^I create a bill share with the following details:$`, b.iCreateABillShareWithTheFollowingDetails)
	ctx.Step(`^the bill share should be created successfully$`, b.theBillShareShouldBeCreatedSuccessfully)

	// Get bill share requests steps
	ctx.Step(`^I get my bill share requests$`, b.iGetMyBillShareRequests)

	// Validation steps
	ctx.Step(`^the requests should be retrieved successfully$`, b.theRequestsShouldBeRetrievedSuccessfully)
	ctx.Step(`^I should have (\d+) bill share requests?$`, b.iShouldHaveBillShareRequests)
	ctx.Step(`^the first request should have note "([^"]*)"$`, b.theFirstRequestShouldHaveDescription)
	ctx.Step(`^the first request should have status "([^"]*)"$`, b.theFirstRequestShouldHaveStatus)
	ctx.Step(`^the first request should have share type "([^"]*)"$`, b.theFirstRequestShouldHaveShareType)
	ctx.Step(`^the first request payer should be "([^"]*)"$`, b.theFirstRequestPayerShouldBe)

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
			b.lastRequestsResponse = nil
			b.createdBillShares = make([]*dto.BillShare, 0)
			b.mockUsers = make([]sso.MockTable, 0)
			b.mockSSO = nil

			return ctx, nil
		})
}
