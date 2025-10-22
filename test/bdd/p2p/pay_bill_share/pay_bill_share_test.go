package pay_bill_share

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

type payBillShareTest struct {
	test.Instance
	apiTest             src.ApiTest
	pgxSeeder           seed.DB
	users               map[string]map[string]interface{}
	currency            dto.Currency
	merchant            dto.Merchant
	paymentID           uuid.UUID
	payment             dto.InitPaymentIntent
	currentUser         string
	accessToken         string
	lastPaymentResponse *dto.PaymentIntent
	createdBillShare    *dto.BillShare
	mockSSO             platform.SSO
	mockUsers           []sso.MockTable
	privateKey          *rsa.PrivateKey
	branch              dto.Branch
}

func TestPayBillShare(t *testing.T) {
	p := &payBillShareTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("pay-bill-share-test")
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
	p.apiTest.RunTest(t, "pay-bill-share-test",
		&src.TestOptions{
			Paths: []string{
				"feature/pay_bill_share.feature",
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

// Background and setup methods (similar to other tests)
func (b *payBillShareTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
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

func (b *payBillShareTest) merchantsAreAvailable(merchant *godog.Table) error {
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

func (b *payBillShareTest) paymentIntentsAreCreated(payment *godog.Table) error {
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
		return fmt.Errorf("invalid sso_id type for current user")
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
func (b *payBillShareTest) iAmAuthenticatedAsUser(userID string) error {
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
func (b *payBillShareTest) iCreateABillShareWithTheFollowingDetails(shareDetails *godog.Table) error {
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

func (b *payBillShareTest) createBillShareRequest(shareData map[string]interface{}, shareType string) error {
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
		parsedParticipants, err := b.parseParticipants(participantsStr)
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

func (b *payBillShareTest) theBillShareShouldBeCreatedSuccessfully() error {
	if err := b.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	var billShare dto.BillShare
	if err := b.apiTest.UnmarshalResponseBodyPath("data", &billShare); err != nil {
		return err
	}

	b.createdBillShare = &billShare

	return nil
}

// parseParticipants extracts participant information from a comma-separated string
func (b *payBillShareTest) parseParticipants(participantsStr string) ([]dto.CreateBillShareParticipant, error) {
	participants := []dto.CreateBillShareParticipant{}

	participantIDs := strings.Split(participantsStr, ",")
	for _, participantID := range participantIDs {
		participantID = strings.TrimSpace(participantID)
		if participantID != "" {
			userData, exists := b.users[participantID]
			if !exists {
				return nil, fmt.Errorf("participant user %s not found", participantID)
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
	}

	return participants, nil
}

// Pay bill share steps
func (b *payBillShareTest) iPayForTheBillShareWith(paymentDetails *godog.Table) error {
	if b.createdBillShare == nil {
		return fmt.Errorf("no bill share created yet")
	}

	body, err := b.apiTest.ReadRow(paymentDetails, nil, true)
	if err != nil {
		return err
	}

	var paymentData map[string]interface{}

	err = json.Unmarshal([]byte(body), &paymentData)
	if err != nil {
		return err
	}

	// Build the request body
	requestBody := map[string]interface{}{}

	if note, ok := paymentData["note"].(string); ok {
		requestBody["note"] = note
	}

	requestBody["return_url"] = "localhost:3000"

	js, err := json.Marshal(requestBody)
	if err != nil {
		panic(err)
	}

	b.apiTest.Body = string(js)
	b.apiTest.Method = http.MethodPost
	b.apiTest.URL = fmt.Sprintf("/api/v2/bill-shares/%s/pay", b.createdBillShare.ID.String())
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)

	b.apiTest.SendRequest()

	return nil
}

// Helper step implementations for error scenarios
func (b *payBillShareTest) participantHasAlreadyPaidTheirShare(participantID string) error {
	if b.createdBillShare == nil {
		return fmt.Errorf("no bill share created yet")
	}

	// Find participant in the created bill share
	var participantUUID uuid.UUID

	for _, p := range b.createdBillShare.Participants {
		user, exists := b.users[participantID]
		if !exists {
			return fmt.Errorf("user %s not found", participantID)
		}

		ssoID, ok := user["sso_id"].(string)
		if !ok {
			return fmt.Errorf("invalid sso_id type for user %s", participantID)
		}

		if p.UserID == ssoID {
			participantUUID = p.ID
			break
		}
	}

	if participantUUID == uuid.Nil {
		return fmt.Errorf("participant not found in bill share")
	}

	// Update participant status to COMPLETED directly in database
	_, err := b.PersistDB.UpdateBillShareParticipantStatus(context.Background(),
		db.UpdateBillShareParticipantStatusParams{
			ID:     participantUUID,
			Status: db.BillShareParticipantStatus(dto.BillShareParticipantStatusPAID),
		})

	return err
}

func (b *payBillShareTest) theBillShareStatusIsUpdatedTo(status string) error {
	if b.createdBillShare == nil {
		return fmt.Errorf("no bill share created yet")
	}

	// Update bill share status directly in database
	_, err := b.PersistDB.UpdateBillShare(context.Background(),
		db.UpdateBillShareParams{
			ID:     b.createdBillShare.ID,
			Status: db.NullBillShareStatus{BillShareStatus: db.BillShareStatus(status), Valid: true},
		})

	return err
}

// Validation steps
func (b *payBillShareTest) thePaymentShouldBeInitiatedSuccessfully() error {
	if err := b.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	var payment dto.PaymentIntent
	if err := b.apiTest.UnmarshalResponseBodyPath("data", &payment); err != nil {
		return err
	}

	b.lastPaymentResponse = &payment

	return nil
}

func (b *payBillShareTest) thePaymentIntentShouldHaveStatus(expectedStatus string) error {
	if b.lastPaymentResponse == nil {
		return fmt.Errorf("no payment response available")
	}

	if string(b.lastPaymentResponse.Status) != expectedStatus {
		return fmt.Errorf("expected status %s, got %s", expectedStatus, b.lastPaymentResponse.Status)
	}

	return nil
}

func (b *payBillShareTest) thePaymentIntentShouldHavePaymentType(expectedType string) error {
	if b.lastPaymentResponse == nil {
		return fmt.Errorf("no payment response available")
	}

	if string(b.lastPaymentResponse.PaymentType) != expectedType {
		return fmt.Errorf("expected payment type %s, got %s", expectedType, b.lastPaymentResponse.PaymentType)
	}

	return nil
}

func (b *payBillShareTest) thePaymentDescriptionShouldBe(expectedDescription string) error {
	if b.lastPaymentResponse == nil {
		return fmt.Errorf("no payment response available")
	}

	if b.lastPaymentResponse.Description != expectedDescription {
		return fmt.Errorf(
			"expected payment note '%s', got '%s'",
			expectedDescription, b.lastPaymentResponse.Description,
		)
	}

	return nil
}

// Error validation steps
func (b *payBillShareTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *payBillShareTest) iShouldGetErrorMessage(expectedMessage string) error {
	return b.apiTest.AssertStringValueOnPathInResponse("error.message", expectedMessage)
}

func (b *payBillShareTest) InitializeScenario(ctx *godog.ScenarioContext) {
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

	// Setup helper steps
	ctx.Step(`^participant "([^"]*)" has already paid their share$`, b.participantHasAlreadyPaidTheirShare)
	ctx.Step(`^the bill share status is updated to "([^"]*)"$`, b.theBillShareStatusIsUpdatedTo)

	// Pay bill share steps
	ctx.Step(`^I pay for the bill share with:$`, b.iPayForTheBillShareWith)

	// Validation steps
	ctx.Step(`^the payment should be initiated successfully$`, b.thePaymentShouldBeInitiatedSuccessfully)
	ctx.Step(`^the payment intent should have status "([^"]*)"$`, b.thePaymentIntentShouldHaveStatus)
	ctx.Step(`^the payment intent should have payment type "([^"]*)"$`, b.thePaymentIntentShouldHavePaymentType)
	ctx.Step(`^the payment note should be "([^"]*)"$`, b.thePaymentDescriptionShouldBe)

	// Error validation steps
	ctx.Step(`^the request should fail with status code (\d+)$`, b.theRequestShouldFailWithStatusCode)
	ctx.Step(`^I should get error message "([^"]*)"$`, b.iShouldGetErrorMessage)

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
			b.lastPaymentResponse = nil
			b.createdBillShare = nil
			b.mockUsers = make([]sso.MockTable, 0)
			b.mockSSO = nil

			return ctx, nil
		})
}
