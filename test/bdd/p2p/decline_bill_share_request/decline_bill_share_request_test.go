package decline_bill_share_request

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

type declineBillShareRequestTest struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	users         map[string]map[string]interface{}
	currency      dto.Currency
	merchant      dto.Merchant
	paymentID     uuid.UUID
	payment       dto.InitPaymentIntent
	currentUser   string
	accessToken   string
	billShareID   uuid.UUID
	participantID uuid.UUID
	lastResponse  *dto.BillShare
	mockSSO       platform.SSO
	mockUsers     []sso.MockTable
	privateKey    *rsa.PrivateKey
	branch        dto.Branch
}

func TestDeclineBillShareRequest(t *testing.T) {
	p := &declineBillShareRequestTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("decline-bill-share-request-test")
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
	p.apiTest.RunTest(t, "decline-bill-share-request-test",
		&src.TestOptions{
			Paths: []string{
				"feature/decline_bill_share_request.feature",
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

// Background steps - similar to cancel test but with setup for decline scenario
func (d *declineBillShareRequestTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
	body, err := d.apiTest.ReadRows(users, nil, true)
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

		if err := seeds.CreateUsers(d.PersistDB.Pool, seeds.UserInfo{
			ID:         uID,
			FirstName:  firstName,
			MiddleName: middleName,
			LastName:   lastName,
			Email:      email,
			Phone:      phone,
			Gender:     "UNSPECIFIED",
			UserName:   userID,
			Password:   fmt.Sprintf("password_for_%s", userID),
		}, d.Logger, fmt.Sprintf("sso_%s", d.DBName)); err != nil {
			return err
		}

		d.mockUsers = append(d.mockUsers, mockUser)

		// Store user data for database seeding
		d.users[userID] = map[string]interface{}{
			"id":                      uuid.NewString(),
			"sso_id":                  uID.String(),
			"wallet_id":               walletID,
			"pg_receivable_wallet_id": walletID + "-receivable",
			"status":                  string(constant.StatusActive),
		}

		// Seed user in payment gateway database
		err = d.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           d.users[userID],
		})
		if err != nil {
			d.Logger.Error(context.Background(), "failed to seed user", zap.Error(err))
			return err
		}
	}

	// Initialize mock SSO with the created users
	d.mockSSO = sso.InitMockSSO(d.mockUsers, viper.GetString("service.sso.client_id"), d.privateKey, d.Logger)

	// Replace the platform SSO with our mock
	d.Platform.SSO = d.mockSSO

	return nil
}

func (d *declineBillShareRequestTest) merchantsAreAvailable(merchant *godog.Table) error {
	body, err := d.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &d.merchant)
	if err != nil {
		return err
	}

	d.merchant.ID = uuid.New()
	if err := d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           d.merchant,
	}); err != nil {
		return err
	}

	if _, err := d.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  d.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	d.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           d.currency,
	})
	if err != nil {
		return err
	}

	if err := d.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: d.merchant.ID.String(),
		DomainID:   d.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}

	d.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         d.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}

	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           d.branch,
	})
	if err != nil {
		return err
	}

	return nil
}

func (d *declineBillShareRequestTest) userIsAuthenticatedAndHasCreatedAPaymentIntent(
	userID string,
	payment *godog.Table) error {
	// Authenticate as the user
	if err := d.iAmAuthenticatedAsUser(userID); err != nil {
		return err
	}

	// Create payment intent
	return d.paymentIntentsAreCreated(payment)
}

func (d *declineBillShareRequestTest) paymentIntentsAreCreated(payment *godog.Table) error {
	userData, exists := d.users[d.currentUser]
	if !exists {
		return fmt.Errorf("current user %s not found", d.currentUser)
	}

	body, err := d.apiTest.ReadRow(payment, []src.Type{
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

	err = json.Unmarshal([]byte(body), &d.payment)
	if err != nil {
		return err
	}

	d.payment.BranchID = d.branch.ID
	d.payment.CurrencyID = d.currency.ID
	cID := uuid.New()

	ssoID, ok := userData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", d.currentUser)
	}

	user, err := d.PersistDB.GetUserByID(context.Background(), ssoID)
	if err != nil {
		return err
	}

	if err := d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":           cID,
			"full_name":    user.FirstName.String + " " + user.LastName.String,
			"phone_number": user.Phone.String,
			"email":        user.Email.String,
			"merchant_id":  d.merchant.ID,
		},
	}); err != nil {
		return err
	}

	pID := uuid.New()
	d.paymentID = pID
	d.payment.Customer.ID = cID

	wallet, err := d.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), d.merchant.ID)
	if err != nil {
		return err
	}

	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     pID,
			"amount":                 d.payment.Amount,
			"currency_id":            d.payment.CurrencyID,
			"branch_id":              d.payment.BranchID,
			"customer_id":            cID,
			"merchant_id":            d.merchant.ID,
			"status":                 constant.StatusSucceeded,
			"bill_ref_no":            d.payment.BillRefNO,
			"description":            d.payment.Description,
			"return_url":             d.payment.ReturnURL,
			"callback_url":           d.payment.CallBackURL,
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
func (d *declineBillShareRequestTest) iAmAuthenticatedAsUser(userID string) error {
	user, exists := d.users[userID]
	if !exists {
		return fmt.Errorf("user %s not found", userID)
	}

	d.currentUser = userID

	uID, ok := user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	token, err := sso.GetAccessTokenFor(uID, &d.Platform.SSO)
	if err != nil {
		return fmt.Errorf("failed to get access token: %v", err)
	}

	d.accessToken = token

	_, err = d.Module.Auth.HandleSession(context.Background(), uID, dto.ClientInfo{
		DeviceFingerprint: "test-device-fingerprint",
	})

	return err
}

func (d *declineBillShareRequestTest) userHasCreatedABillShareWithTheFollowingDetails(
	userID string,
	shareDetails *godog.Table) error {
	// Switch to the specified user temporarily
	originalUser := d.currentUser
	originalToken := d.accessToken

	// Authenticate as the specified user
	if err := d.iAmAuthenticatedAsUser(userID); err != nil {
		return err
	}

	// Create the bill share
	err := d.createBillShareForUser(shareDetails)

	// Switch back to original user
	d.currentUser = originalUser
	d.accessToken = originalToken

	return err
}

func (d *declineBillShareRequestTest) createBillShareForUser(shareDetails *godog.Table) error {
	body, err := d.apiTest.ReadRow(shareDetails, nil, true)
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

	note, ok := shareData["note"].(string)
	if !ok && shareData["note"] != nil {
		return fmt.Errorf("invalid type for note")
	}

	participantsStr, ok := shareData["participants"].(string)
	if !ok && shareData["participants"] != nil {
		return fmt.Errorf("invalid type for participants")
	}

	var participants []dto.CreateBillShareParticipant

	switch shareType {
	case "EQUAL":
		participants, err = d.parseEqualParticipants(participantsStr)
		if err != nil {
			return err
		}
	case "CUSTOM":
		return fmt.Errorf("custom share type not implemented in this test")
	}

	// Create the request body
	requestBody := map[string]interface{}{
		"share_type":        shareType,
		"participants":      participants,
		"payment_intent_id": d.paymentID,
	}

	// Add optional fields if they exist
	if note != "" {
		requestBody["note"] = note
	}

	js, err := json.Marshal(requestBody)
	if err != nil {
		panic(err)
	}

	d.apiTest.Body = string(js)
	d.apiTest.Method = http.MethodPost
	d.apiTest.URL = "/api/v2/bill-shares"
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	d.apiTest.SetHeader("Authorization", "Bearer "+d.accessToken)
	d.apiTest.SendRequest()

	// Extract bill share ID from response
	if err := d.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	var billShare dto.BillShare
	if err := d.apiTest.UnmarshalResponseBodyPath("data", &billShare); err != nil {
		return err
	}

	d.billShareID = billShare.ID
	d.lastResponse = &billShare

	// Find the current user's participant ID for future status updates
	for _, participant := range billShare.Participants {
		currentUserData, exists := d.users[d.currentUser]
		if !exists {
			continue
		}

		currentUserSsoID, ok := currentUserData["sso_id"].(string)
		if !ok {
			continue
		}

		if participant.UserID == currentUserSsoID {
			d.participantID = participant.ID
			break
		}
	}

	return nil
}

// Helper function for parsing EQUAL participants
func (d *declineBillShareRequestTest) parseEqualParticipants(
	participantsStr string,
) ([]dto.CreateBillShareParticipant, error) {
	participants := []dto.CreateBillShareParticipant{}
	if participantsStr == "" {
		return participants, nil
	}

	participantIDs := strings.Split(participantsStr, ",")
	for _, participantID := range participantIDs {
		participantID = strings.TrimSpace(participantID)

		userData, exists := d.users[participantID]
		if !exists {
			return nil, fmt.Errorf("current user %s not found", participantID)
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

// Status update steps
func (d *declineBillShareRequestTest) myParticipantStatusHasBeenUpdatedTo(status string) error {
	// First, find the participant ID for the current user
	if d.participantID == uuid.Nil {
		if err := d.findParticipantID(); err != nil {
			return err
		}
	}

	// Update participant status directly in the database
	_, err := d.PersistDB.UpdateBillShareParticipantStatus(context.Background(), db.UpdateBillShareParticipantStatusParams{
		ID:     d.participantID,
		Status: db.BillShareParticipantStatus(status),
	})
	if err != nil {
		return fmt.Errorf("failed to update participant status: %v", err)
	}

	return nil
}
func (d *declineBillShareRequestTest) findParticipantID() error {
	// Try to find it from the current bill share
	billShare, err := d.PersistDB.GetBillshareWithParticipants(context.Background(), d.billShareID)
	if err != nil {
		return fmt.Errorf("failed to get bill share: %v", err)
	}

	var participants []dto.BillShareParticipant
	if err := json.Unmarshal(billShare.BillShareParticipants.Bytes, &participants); err != nil {
		return fmt.Errorf("failed to unmarshal participants: %v", err)
	}

	currentUserData, exists := d.users[d.currentUser]
	if !exists {
		return fmt.Errorf("current user not found")
	}

	currentUserSsoID, ok := currentUserData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id")
	}

	for _, participant := range participants {
		if participant.UserID == currentUserSsoID {
			d.participantID = participant.ID
			break
		}
	}

	if d.participantID == uuid.Nil {
		return fmt.Errorf("participant ID not found for current user")
	}

	return nil
}
func (d *declineBillShareRequestTest) theBillShareStatusHasBeenUpdatedTo(status string) error {
	// Update the bill share status directly in the database
	_, err := d.PersistDB.UpdateBillShare(context.Background(), db.UpdateBillShareParams{
		ID: d.billShareID,
		Status: db.NullBillShareStatus{
			BillShareStatus: db.BillShareStatus(status),
			Valid:           true,
		},
	})
	if err != nil {
		return fmt.Errorf("failed to update bill share status: %v", err)
	}

	return nil
}

// Decline bill share request steps
func (d *declineBillShareRequestTest) iDeclineTheBillShareRequestWithTheFollowingDetails(
	declineDetails *godog.Table) error {
	body, err := d.apiTest.ReadRow(declineDetails, nil, true)
	if err != nil {
		return err
	}

	var declineData map[string]interface{}

	err = json.Unmarshal([]byte(body), &declineData)
	if err != nil {
		return err
	}

	reason, ok := declineData["reason"].(string)
	if !ok && declineData["reason"] != nil {
		return fmt.Errorf("invalid type for reason")
	}

	// Create the request body
	requestBody := map[string]interface{}{}
	if reason != "" {
		requestBody["reason"] = reason
	}

	js, err := json.Marshal(requestBody)
	if err != nil {
		panic(err)
	}

	d.apiTest.Body = string(js)
	d.apiTest.Method = http.MethodPost
	d.apiTest.URL = fmt.Sprintf("/api/v2/bill-shares/%s/decline", d.billShareID.String())
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	d.apiTest.SetHeader("Authorization", "Bearer "+d.accessToken)
	d.apiTest.SendRequest()

	return nil
}

func (d *declineBillShareRequestTest) iDeclineTheBillShareRequestWithNoReason() error {
	// Create empty request body
	requestBody := map[string]interface{}{}

	js, err := json.Marshal(requestBody)
	if err != nil {
		panic(err)
	}

	d.apiTest.Body = string(js)
	d.apiTest.Method = http.MethodPost
	d.apiTest.URL = fmt.Sprintf("/api/v2/bill-shares/%s/decline", d.billShareID.String())
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	d.apiTest.SetHeader("Authorization", "Bearer "+d.accessToken)
	d.apiTest.SendRequest()

	return nil
}

func (d *declineBillShareRequestTest) iDeclineABillShareRequestWithInvalidID(invalidID string) error {
	// Create empty request body
	requestBody := map[string]interface{}{}

	js, err := json.Marshal(requestBody)
	if err != nil {
		panic(err)
	}

	d.apiTest.Body = string(js)
	d.apiTest.Method = http.MethodPost
	d.apiTest.URL = fmt.Sprintf("/api/v2/bill-shares/%s/decline", invalidID)
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	d.apiTest.SetHeader("Authorization", "Bearer "+d.accessToken)
	d.apiTest.SendRequest()

	return nil
}

// Validation steps
func (d *declineBillShareRequestTest) theDeclineShouldBeSuccessful() error {
	if err := d.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	var billShare dto.BillShare
	if err := d.apiTest.UnmarshalResponseBodyPath("data", &billShare); err != nil {
		return err
	}

	d.lastResponse = &billShare

	return nil
}

func (d *declineBillShareRequestTest) myParticipantStatusShouldBe(expectedStatus string) error {
	if d.lastResponse == nil {
		return fmt.Errorf("no bill share response available")
	}

	currentUserData, exists := d.users[d.currentUser]
	if !exists {
		return fmt.Errorf("current user not found")
	}

	currentUserSsoID, ok := currentUserData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id")
	}

	for _, participant := range d.lastResponse.Participants {
		if participant.UserID == currentUserSsoID {
			if string(participant.Status) != expectedStatus {
				return fmt.Errorf("expected participant status %s, got %s", expectedStatus, participant.Status)
			}

			return nil
		}
	}

	return fmt.Errorf("participant not found in response")
}

// Error validation steps
func (d *declineBillShareRequestTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return d.apiTest.AssertStatusCode(expectedCode)
}

func (d *declineBillShareRequestTest) iShouldGetErrorMessage(expectedMessage string) error {
	return d.apiTest.AssertStringValueOnPathInResponse("error.message", expectedMessage)
}

func (d *declineBillShareRequestTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		d.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, d.iAmRegisteredOnTheSystem)
	ctx.Step(`^merchants are available:$`, d.merchantsAreAvailable)
	ctx.Step(
		`^user "([^"]*)" is authenticated and has created a payment intent:$`,
		d.userIsAuthenticatedAndHasCreatedAPaymentIntent,
	)

	// Authentication steps
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, d.iAmAuthenticatedAsUser)

	// Bill share creation steps
	ctx.Step(
		`^user "([^"]*)" has created a bill share with the following details:$`,
		d.userHasCreatedABillShareWithTheFollowingDetails)

	// Status update steps
	ctx.Step(`^my participant status has been updated to "([^"]*)"$`, d.myParticipantStatusHasBeenUpdatedTo)
	ctx.Step(`^the bill share status has been updated to "([^"]*)"$`, d.theBillShareStatusHasBeenUpdatedTo)

	// Decline bill share request steps
	ctx.Step(
		`^I decline the bill share request with the following details:$`,
		d.iDeclineTheBillShareRequestWithTheFollowingDetails)
	ctx.Step(`^I decline the bill share request with no reason$`, d.iDeclineTheBillShareRequestWithNoReason)
	ctx.Step(`^I decline a bill share request with invalid ID "([^"]*)"$`, d.iDeclineABillShareRequestWithInvalidID)

	// Validation steps
	ctx.Step(`^the decline should be successful$`, d.theDeclineShouldBeSuccessful)
	ctx.Step(`^my participant status should be "([^"]*)"$`, d.myParticipantStatusShouldBe)

	// Error validation steps
	ctx.Step(`^the request should fail with status code (\d+)$`, d.theRequestShouldFailWithStatusCode)
	ctx.Step(`^I should get error message "([^"]*)"$`, d.iShouldGetErrorMessage)

	ctx.After(
		func(
			ctx context.Context,
			_ *godog.Scenario,
			_ error,
		) (context.Context, error) {
			err := d.PersistDB.TruncateTable(context.Background(), d.Logger,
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
				d.Logger.Error(ctx, "error while truncating tables")
				return ctx, err
			}

			// Reset test state
			d.users = make(map[string]map[string]interface{})
			d.currentUser = ""
			d.accessToken = ""
			d.lastResponse = nil
			d.mockUsers = make([]sso.MockTable, 0)
			d.mockSSO = nil
			d.billShareID = uuid.Nil
			d.participantID = uuid.Nil

			return ctx, nil
		})
}
