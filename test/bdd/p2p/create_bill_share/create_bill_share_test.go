package create_bill_share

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

type billShareCreationTest struct {
	test.Instance
	apiTest      src.ApiTest
	pgxSeeder    seed.DB
	users        map[string]map[string]interface{}
	currency     dto.Currency
	merchant     dto.Merchant
	paymentID    uuid.UUID
	payment      dto.InitPaymentIntent
	currentUser  string
	accessToken  string
	lastResponse *dto.BillShare
	mockSSO      platform.SSO
	mockUsers    []sso.MockTable
	privateKey   *rsa.PrivateKey
	branch       dto.Branch
}

func TestBillShareCreation(t *testing.T) {
	p := &billShareCreationTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("bill-share-creation-test")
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
	p.apiTest.RunTest(t, "bill-share-creation-test",
		&src.TestOptions{
			Paths: []string{
				"feature/create_bill_share.feature",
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
func (b *billShareCreationTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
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

func (b *billShareCreationTest) merchantsAreAvailable(merchant *godog.Table) error {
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

func (b *billShareCreationTest) paymentIntentsAreCreated(payment *godog.Table) error {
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
	cID := uuid.New()

	ssoID, ok := userData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", b.currentUser)
	}

	user, err := b.PersistDB.GetUserByID(context.Background(), ssoID)
	if err != nil {
		return err
	}

	if err := b.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":           cID,
			"full_name":    user.FirstName.String + " " + user.LastName.String,
			"phone_number": user.Phone.String,
			"email":        user.Email.String,
			"merchant_id":  b.merchant.ID,
		},
	}); err != nil {
		return err
	}

	pID := uuid.New()
	b.paymentID = pID
	b.payment.Customer.ID = cID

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
			"customer_id":            cID,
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
func (b *billShareCreationTest) iAmAuthenticatedAsUser(userID string) error {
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
func (b *billShareCreationTest) iCreateABillShareWithTheFollowingDetails(shareDetails *godog.Table) error {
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

func (b *billShareCreationTest) createBillShareRequest(shareData map[string]interface{}, shareType string) error {
	note, ok := shareData["note"].(string)
	if !ok && shareData["note"] != nil {
		return fmt.Errorf("invalid type for note")
	}

	participantsStr, ok := shareData["participants"].(string)
	if !ok && shareData["participants"] != nil {
		return fmt.Errorf("invalid type for participants")
	}

	participantAmountsStr, ok := shareData["participant_amounts"].(string)
	if !ok && shareData["participant_amounts"] != nil {
		return fmt.Errorf("invalid type for participant_amounts")
	}

	// Use stored payment intent ID from the test setup
	paymentIntentID := b.paymentID

	var participants []dto.CreateBillShareParticipant

	var err error

	switch shareType {
	case "EQUAL":
		participants, err = b.parseEqualParticipants(participantsStr)
		if err != nil {
			return err
		}
	case "CUSTOM":
		participants, err = b.parseCustomParticipants(participantAmountsStr)
		if err != nil {
			return err
		}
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

	js, err := json.Marshal(requestBody)
	if err != nil {
		panic(err) // this is intentional - since we don't expect a marshalling error
	}

	b.apiTest.Body = string(js)
	b.apiTest.Method = http.MethodPost
	b.apiTest.URL = "/api/v2/bill-shares"
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)
	b.apiTest.SendRequest()

	return nil
}

// Helper function for parsing EQUAL participants
func (b *billShareCreationTest) parseEqualParticipants(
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

// Helper function for parsing CUSTOM participants
func (b *billShareCreationTest) parseCustomParticipants(
	participantAmountsStr string,
) ([]dto.CreateBillShareParticipant, error) {
	participants := []dto.CreateBillShareParticipant{}
	if participantAmountsStr == "" {
		return participants, nil
	}

	participantAmounts := strings.Split(participantAmountsStr, ",")
	for _, participantAmount := range participantAmounts {
		parts := strings.Split(participantAmount, ":")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid participant amount format: %s", participantAmount)
		}

		participantID := strings.TrimSpace(parts[0])
		amountStr := strings.TrimSpace(parts[1])

		amount, err := decimal.NewFromString(amountStr)
		if err != nil {
			return nil, fmt.Errorf("invalid amount for participant %s: %v", participantID, err)
		}

		userData, exists := b.users[participantID]
		if !exists {
			return nil, fmt.Errorf("current user %s not found", participantID)
		}

		ssoID, ok := userData["sso_id"].(string)
		if !ok {
			return nil, fmt.Errorf("invalid sso_id type for participant %s", participantID)
		}

		participants = append(participants, dto.CreateBillShareParticipant{
			UserID: ssoID,
			Amount: amount,
		})
	}

	return participants, nil
}

// Validation steps
func (b *billShareCreationTest) theBillShareShouldBeCreatedSuccessfully() error {
	if err := b.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	var billShare dto.BillShare
	if err := b.apiTest.UnmarshalResponseBodyPath("data", &billShare); err != nil {
		return err
	}

	b.lastResponse = &billShare

	return nil
}

func (b *billShareCreationTest) theBillShareShouldHaveStatus(expectedStatus string) error {
	if b.lastResponse == nil {
		return fmt.Errorf("no bill share response available")
	}

	if string(b.lastResponse.Status) != expectedStatus {
		return fmt.Errorf("expected status %s, got %s", expectedStatus, b.lastResponse.Status)
	}

	return nil
}

func (b *billShareCreationTest) eachParticipantShouldHaveAmount(expectedAmount string) error {
	if b.lastResponse == nil {
		return fmt.Errorf("no bill share response available")
	}

	expectedAmountDecimal, err := decimal.NewFromString(expectedAmount)
	if err != nil {
		return fmt.Errorf("invalid expected amount: %v", err)
	}

	for _, participant := range b.lastResponse.Participants {
		if !participant.Amount.Equal(expectedAmountDecimal) {
			return fmt.Errorf("participant %s has amount %s, expected %s",
				participant.UserID, participant.Amount.String(), expectedAmount)
		}
	}

	return nil
}

func (b *billShareCreationTest) participantShouldHaveAmount(participantID, expectedAmount string) error {
	if b.lastResponse == nil {
		return fmt.Errorf("no bill share response available")
	}

	expectedAmountDecimal, err := decimal.NewFromString(expectedAmount)
	if err != nil {
		return fmt.Errorf("invalid expected amount: %v", err)
	}

	for _, participant := range b.lastResponse.Participants {
		user, ok := b.users[participantID]
		if !ok {
			return fmt.Errorf("user not found")
		}

		ssoID, ok := user["sso_id"].(string)
		if !ok {
			return fmt.Errorf("invalid sso_id type for participant %s", participantID)
		}

		if participant.UserID == ssoID {
			if !participant.Amount.Equal(expectedAmountDecimal) {
				return fmt.Errorf("participant %s has amount %s, expected %v",
					user["sso_id"], participant.Amount.String(), expectedAmount)
			}

			return nil
		}
	}

	return fmt.Errorf("participant %s not found in response", participantID)
}

func (b *billShareCreationTest) theBillSharePayerShouldBe(expectedPayer string) error {
	if b.lastResponse == nil {
		return fmt.Errorf("no bill share response available")
	}

	user, ok := b.users[expectedPayer]
	if !ok {
		return fmt.Errorf("user not found")
	}

	ssoID, ok := user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", expectedPayer)
	}

	if b.lastResponse.PayerID != ssoID {
		return fmt.Errorf("expected payer %s, got %s", expectedPayer, b.lastResponse.PayerID)
	}

	return nil
}

func (b *billShareCreationTest) theResponseShouldContainAValidBillShareID() error {
	if b.lastResponse == nil {
		return fmt.Errorf("no bill share response available")
	}

	if b.lastResponse.ID == uuid.Nil {
		return fmt.Errorf("bill share ID is nil or invalid")
	}

	return nil
}

func (b *billShareCreationTest) theBillShareDescriptionShouldBe(expectedDescription string) error {
	if b.lastResponse == nil {
		return fmt.Errorf("no bill share response available")
	}

	if b.lastResponse.Note != expectedDescription {
		return fmt.Errorf("expected note '%s', got '%s'", expectedDescription, b.lastResponse.Note)
	}

	return nil
}

func (b *billShareCreationTest) theBillShareShouldHaveShareType(expectedShareType string) error {
	if b.lastResponse == nil {
		return fmt.Errorf("no bill share response available")
	}

	if string(b.lastResponse.ShareType) != expectedShareType {
		return fmt.Errorf("expected share type %s, got %s", expectedShareType, b.lastResponse.ShareType)
	}

	return nil
}

// Error validation steps
func (b *billShareCreationTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *billShareCreationTest) iShouldGetErrorMessage(expectedMessage string) error {
	return b.apiTest.AssertStringValueOnPathInResponse("error.message", expectedMessage)
}

func (b *billShareCreationTest) iShouldGetFieldErrorMessage(expectedMessage string) error {
	return b.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedMessage)
}

func (b *billShareCreationTest) InitializeScenario(ctx *godog.ScenarioContext) {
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

	// Bill share creation steps
	ctx.Step(`^I create a bill share with the following details:$`, b.iCreateABillShareWithTheFollowingDetails)

	// Validation steps
	ctx.Step(`^the bill share should be created successfully$`, b.theBillShareShouldBeCreatedSuccessfully)
	ctx.Step(`^the bill share should have status "([^"]*)"$`, b.theBillShareShouldHaveStatus)
	ctx.Step(`^the bill share should have share type "([^"]*)"$`, b.theBillShareShouldHaveShareType)
	ctx.Step(`^each participant should have amount "([^"]*)"$`, b.eachParticipantShouldHaveAmount)
	ctx.Step(`^participant "([^"]*)" should have amount "([^"]*)"$`, b.participantShouldHaveAmount)
	ctx.Step(`^the bill share payer should be "([^"]*)"$`, b.theBillSharePayerShouldBe)
	ctx.Step(`^the response should contain a valid bill share ID$`, b.theResponseShouldContainAValidBillShareID)
	ctx.Step(`^the bill share note should be "([^"]*)"$`, b.theBillShareDescriptionShouldBe)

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
			b.lastResponse = nil
			b.mockUsers = make([]sso.MockTable, 0)
			b.mockSSO = nil

			return ctx, nil
		})
}
