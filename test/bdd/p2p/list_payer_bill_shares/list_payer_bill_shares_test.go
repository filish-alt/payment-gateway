package list_payer_bill_shares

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

type listPayerBillSharesTest struct {
	test.Instance
	apiTest           src.ApiTest
	pgxSeeder         seed.DB
	users             map[string]map[string]interface{}
	currency          dto.Currency
	currentUser       string
	accessToken       string
	lastResponse      []dto.BillShare
	createdBillShares []dto.BillShare
	mockSSO           platform.SSO
	mockUsers         []sso.MockTable
	privateKey        *rsa.PrivateKey
	queryParams       map[string]interface{}
	merchant          dto.Merchant
	branch            dto.Branch
}

func TestListPayerBillShares(t *testing.T) {
	p := &listPayerBillSharesTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("list-payer-bill-shares-test")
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
	p.apiTest.RunTest(t, "list-payer-bill-shares-test",
		&src.TestOptions{
			Paths: []string{
				"feature/list_payer_bill_shares.feature",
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
func (b *listPayerBillSharesTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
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
func (b *listPayerBillSharesTest) iAmAuthenticatedAsUser(userID string) error {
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

// Bill share creation steps
func (b *listPayerBillSharesTest) iHaveCreatedTheFollowingBillShares(billShares *godog.Table) error {
	billShareRows, err := b.apiTest.ReadRows(billShares, nil, true)
	if err != nil {
		return err
	}

	var billShareData []map[string]interface{}

	err = json.Unmarshal([]byte(billShareRows), &billShareData)
	if err != nil {
		return err
	}

	b.createdBillShares = make([]dto.BillShare, 0)

	for i, billShareRow := range billShareData {
		note, ok := billShareRow["note"].(string)
		if !ok {
			note = fmt.Sprintf("Test bill share %d", i+1)
		}

		shareType, ok := billShareRow["share_type"].(string)
		if !ok {
			shareType = string(dto.BillShareTypeEqual)
		}

		status, ok := billShareRow["status"].(string)
		if !ok {
			status = string(dto.BillShareStatusActive)
		}

		amountStr, ok := billShareRow["amount"].(string)
		if !ok {
			amountStr = "100.00"
		}

		amount, err := decimal.NewFromString(amountStr)
		if err != nil {
			return fmt.Errorf("invalid amount: %v", err)
		}

		participantsStr, ok := billShareRow["participants"].(string)
		if !ok {
			return fmt.Errorf("participants are required")
		}

		// Parse participant user IDs
		var participantUserIDs []string

		err = json.Unmarshal([]byte(participantsStr), &participantUserIDs)
		if err != nil {
			return fmt.Errorf("invalid participants format: %v", err)
		}

		// Get payer SSO ID
		payerSSO, ok := b.users[b.currentUser]["sso_id"].(string)
		if !ok {
			return fmt.Errorf("invalid sso_id for current user %s", b.currentUser)
		}

		user, err := b.PersistDB.GetUserByID(context.Background(), payerSSO)
		if err != nil {
			return err
		}

		customer, err := b.PersistDB.CreateCustomer(context.Background(), db.CreateCustomerParams{
			MerchantID:  b.merchant.ID,
			PhoneNumber: user.Phone.String,
			FullName:    sql.StringOrNull(user.FirstName.String + " " + user.LastName.String),
			Email:       user.Email,
		})
		if err != nil {
			return err
		}

		// Create payment intent for this bill share
		paymentIntentID := uuid.New()

		err = b.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":             paymentIntentID,
				"amount":         amount,
				"currency_id":    b.currency.ID,
				"description":    note,
				"status":         constant.StatusSucceeded,
				"payment_type":   constant.PaymentTypeOneTime,
				"branch_id":      b.branch.ID,
				"customer_id":    customer.ID,
				"merchant_id":    b.merchant.ID,
				"bill_ref_no":    fmt.Sprintf("TXN-%s", uuid.NewString()[:8]),
				"split_bill":     constant.StatusBoolNO,
				"config_version": "1",
				"created_at":     time.Now().Add(-time.Duration(i) * time.Hour),
			},
		})
		if err != nil {
			return err
		}

		// Create bill share
		billShareID := uuid.New()

		err = b.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "bill_shares",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                billShareID,
				"payer_id":          payerSSO,
				"note":              note,
				"payment_intent_id": paymentIntentID,
				"share_type":        shareType,
				"status":            status,
				"created_at":        time.Now().Add(-time.Duration(i) * time.Hour),
				"updated_at":        time.Now().Add(-time.Duration(i) * time.Hour),
			},
		})
		if err != nil {
			return err
		}

		// Create participants
		participants := make([]dto.BillShareParticipant, 0)
		participantAmount := amount.Div(decimal.NewFromInt(int64(len(participantUserIDs))))

		for _, participantUserID := range participantUserIDs {
			participantData, exists := b.users[participantUserID]
			if !exists {
				return fmt.Errorf("participant user %s not found", participantUserID)
			}

			participantSSO, ok := participantData["sso_id"].(string)
			if !ok {
				return fmt.Errorf("invalid sso_id for participant user %s", participantUserID)
			}

			participantID := uuid.New()

			err = b.pgxSeeder.Feed(test.PgxSeederTable{
				TableName:      "bill_share_participants",
				PrimaryKeyName: "id",
				Data: map[string]interface{}{
					"id":         participantID,
					"share_id":   billShareID,
					"user_id":    participantSSO,
					"amount":     participantAmount,
					"status":     string(dto.BillShareParticipantStatusPENDING),
					"created_at": time.Now().Add(-time.Duration(i) * time.Hour),
					"updated_at": time.Now().Add(-time.Duration(i) * time.Hour),
				},
			})
			if err != nil {
				return err
			}

			participants = append(participants, dto.BillShareParticipant{
				ID:      participantID,
				ShareID: billShareID,
				UserID:  participantSSO,
				Amount:  participantAmount,
				Status:  dto.BillShareParticipantStatusPENDING,
			})
		}

		// Store created bill share info
		billShare := dto.BillShare{
			ID:              billShareID,
			PayerID:         payerSSO,
			Note:            note,
			PaymentIntentID: paymentIntentID,
			ShareType:       dto.BillShareType(shareType),
			Status:          dto.BillShareStatus(status),
			CreatedAt:       time.Now().Add(-time.Duration(i) * time.Hour),
			UpdatedAt:       time.Now().Add(-time.Duration(i) * time.Hour),
			Participants:    participants,
		}

		b.createdBillShares = append(b.createdBillShares, billShare)
	}

	return nil
}

// Request steps
func (b *listPayerBillSharesTest) iRequestToListMyBillSharesWithQuery(query *godog.Table) error {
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
	if page, ok := b.queryParams["page"]; ok {
		queryString += fmt.Sprintf("page=%v", page)
	}

	if perPage, ok := b.queryParams["per_page"]; ok {
		if queryString != "" {
			queryString += "&"
		}

		queryString += fmt.Sprintf("per_page=%v", perPage)
	}

	if filterStr, ok := b.queryParams["filter"]; ok {
		if queryString != "" {
			queryString += "&"
		}

		queryString += fmt.Sprintf("filter=%s", filterStr)
	}

	if sortStr, ok := b.queryParams["sort"]; ok {
		if queryString != "" {
			queryString += "&"
		}

		queryString += fmt.Sprintf("sort=%s", sortStr)
	}

	queryString += "&link_operator=AND"

	url := "/api/v2/bill-shares"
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

func (b *listPayerBillSharesTest) iRequestToListMyBillSharesWithoutFilters() error {
	url := "/api/v2/bill-shares"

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
func (b *listPayerBillSharesTest) theRequestShouldSucceedWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *listPayerBillSharesTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *listPayerBillSharesTest) iShouldGetAListOfBillShares(expectedCount int) error {
	var billShares []dto.BillShare
	if err := b.apiTest.UnmarshalResponseBodyPath("data", &billShares); err != nil {
		return err
	}

	if len(billShares) != expectedCount {
		return fmt.Errorf("expected %d bill shares, got %d", expectedCount, len(billShares))
	}

	b.lastResponse = billShares

	return nil
}

func (b *listPayerBillSharesTest) theBillSharesShouldBeOrderedByCreationDate() error {
	if len(b.lastResponse) <= 1 {
		return nil // No ordering to check for 0 or 1 item
	}

	// Check that bill shares are ordered by creation date (newest first)
	for i := 0; i < len(b.lastResponse)-1; i++ {
		if b.lastResponse[i].CreatedAt.Before(b.lastResponse[i+1].CreatedAt) {
			return fmt.Errorf("bill shares are not properly ordered by creation date")
		}
	}

	return nil
}

func (b *listPayerBillSharesTest) allBillSharesShouldHaveStatus(expectedStatus string) error {
	for _, billShare := range b.lastResponse {
		if string(billShare.Status) != expectedStatus {
			return fmt.Errorf("expected all bill shares to have status %s, but found %s", expectedStatus, billShare.Status)
		}
	}

	return nil
}

func (b *listPayerBillSharesTest) allBillSharesShouldHaveShareType(expectedShareType string) error {
	for _, billShare := range b.lastResponse {
		if string(billShare.ShareType) != expectedShareType {
			return fmt.Errorf("expected all bill shares to have share type %s, but found %s",
				expectedShareType, billShare.ShareType)
		}
	}

	return nil
}

func (b *listPayerBillSharesTest) theResponseShouldContainPaginationMetadata() error {
	// Check if metadata exists
	var metadata map[string]interface{}
	if err := b.apiTest.UnmarshalResponseBodyPath("meta_data", &metadata); err != nil {
		return fmt.Errorf("expected pagination metadata in response: %v", err)
	}

	// Check required pagination fields
	requiredFields := []string{"total", "page", "per_page"}
	for _, field := range requiredFields {
		if _, exists := metadata[field]; !exists {
			return fmt.Errorf("expected pagination field '%s' in metadata", field)
		}
	}

	return nil
}

func (b *listPayerBillSharesTest) iShouldGetErrorMessage(expectedMessage string) error {
	return b.apiTest.AssertStringValueOnPathInResponse("error.message", expectedMessage)
}

func (b *listPayerBillSharesTest) merchantsAreAvailable(merchant *godog.Table) error {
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

func (b *listPayerBillSharesTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		b.apiTest.SetHeader("Content-Type", "application/json")
		b.queryParams = make(map[string]interface{})

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, b.iAmRegisteredOnTheSystem)
	ctx.Step(`^merchants are available:$`, b.merchantsAreAvailable)

	// Authentication steps
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, b.iAmAuthenticatedAsUser)

	// Bill share creation steps
	ctx.Step(`^I have created the following bill shares:$`, b.iHaveCreatedTheFollowingBillShares)

	// Request steps
	ctx.Step(`^I request to list my bill shares with query:$`, b.iRequestToListMyBillSharesWithQuery)
	ctx.Step(`^I request to list my bill shares$`, b.iRequestToListMyBillSharesWithoutFilters)

	// Validation steps
	ctx.Step(`^the request should succeed with status code (\d+)$`, b.theRequestShouldSucceedWithStatusCode)
	ctx.Step(`^the request should fail with status code (\d+)$`, b.theRequestShouldFailWithStatusCode)
	ctx.Step(`^I should get a list of (\d+) bill shares$`, b.iShouldGetAListOfBillShares)
	ctx.Step(`^the bill shares should be ordered by creation date$`, b.theBillSharesShouldBeOrderedByCreationDate)
	ctx.Step(`^all bill shares should have status "([^"]*)"$`, b.allBillSharesShouldHaveStatus)
	ctx.Step(`^all bill shares should have share type "([^"]*)"$`, b.allBillSharesShouldHaveShareType)
	ctx.Step(`^the response should contain pagination metadata$`, b.theResponseShouldContainPaginationMetadata)
	ctx.Step(`^I should get error message "([^"]*)"$`, b.iShouldGetErrorMessage)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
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
		b.lastResponse = nil
		b.createdBillShares = nil
		b.mockUsers = make([]sso.MockTable, 0)
		b.mockSSO = nil
		b.queryParams = make(map[string]interface{})

		return ctx, nil
	})
}
