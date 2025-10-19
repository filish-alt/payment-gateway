package cancel_bill_share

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

type cancelBillShareTest struct {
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
	billShareID  uuid.UUID
	lastResponse *dto.BillShare
	mockSSO      platform.SSO
	mockUsers    []sso.MockTable
	privateKey   *rsa.PrivateKey
	branch       dto.Branch
}

func TestCancelBillShare(t *testing.T) {
	p := &cancelBillShareTest{
		users:     make(map[string]map[string]interface{}),
		mockUsers: make([]sso.MockTable, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("cancel-bill-share-test")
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
	p.apiTest.RunTest(t, "cancel-bill-share-test",
		&src.TestOptions{
			Paths: []string{
				"feature/cancel_bill_share.feature",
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

// Background steps - reuse from create_bill_share test
func (c *cancelBillShareTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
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
		}, c.Logger, fmt.Sprintf("sso_%s", c.DBName)); err != nil {
			return err
		}

		c.mockUsers = append(c.mockUsers, mockUser)

		// Store user data for database seeding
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

	return nil
}

func (c *cancelBillShareTest) merchantsAreAvailable(merchant *godog.Table) error {
	body, err := c.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &c.merchant)
	if err != nil {
		return err
	}

	c.merchant.ID = uuid.New()
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           c.merchant,
	}); err != nil {
		return err
	}

	if _, err := c.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  c.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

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

	if err := c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: c.merchant.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}

	c.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         c.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           c.branch,
	})
	if err != nil {
		return err
	}

	return nil
}

func (c *cancelBillShareTest) paymentIntentsAreCreated(payment *godog.Table) error {
	userData, exists := c.users[c.currentUser]
	if !exists {
		return fmt.Errorf("current user %s not found", c.currentUser)
	}

	body, err := c.apiTest.ReadRow(payment, []src.Type{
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

	err = json.Unmarshal([]byte(body), &c.payment)
	if err != nil {
		return err
	}

	c.payment.BranchID = c.branch.ID
	c.payment.CurrencyID = c.currency.ID
	cID := uuid.New()

	ssoID, ok := userData["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id type for participant %s", c.currentUser)
	}

	user, err := c.PersistDB.GetUserByID(context.Background(), ssoID)
	if err != nil {
		return err
	}

	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":           cID,
			"full_name":    user.FirstName.String + " " + user.LastName.String,
			"phone_number": user.Phone.String,
			"email":        user.Email.String,
			"merchant_id":  c.merchant.ID,
		},
	}); err != nil {
		return err
	}

	pID := uuid.New()
	c.paymentID = pID
	c.payment.Customer.ID = cID

	wallet, err := c.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), c.merchant.ID)
	if err != nil {
		return err
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     pID,
			"amount":                 c.payment.Amount,
			"currency_id":            c.payment.CurrencyID,
			"branch_id":              c.payment.BranchID,
			"customer_id":            cID,
			"merchant_id":            c.merchant.ID,
			"status":                 constant.StatusSucceeded,
			"bill_ref_no":            c.payment.BillRefNO,
			"description":            c.payment.Description,
			"return_url":             c.payment.ReturnURL,
			"callback_url":           c.payment.CallBackURL,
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
func (c *cancelBillShareTest) iAmAuthenticatedAsUser(userID string) error {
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

// Bill share creation steps
func (c *cancelBillShareTest) iHaveCreatedABillShareWithTheFollowingDetails(shareDetails *godog.Table) error {
	body, err := c.apiTest.ReadRow(shareDetails, nil, true)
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
		participants, err = c.parseEqualParticipants(participantsStr)
		if err != nil {
			return err
		}
	case "CUSTOM":
		// Parse custom participants if needed
		return fmt.Errorf("custom share type not implemented in this test")
	}

	// Create the request body
	requestBody := map[string]interface{}{
		"share_type":        shareType,
		"participants":      participants,
		"payment_intent_id": c.paymentID,
	}

	// Add optional fields if they exist
	if note != "" {
		requestBody["note"] = note
	}

	js, err := json.Marshal(requestBody)
	if err != nil {
		panic(err) // this is intentional - since we don't expect a marshalling error
	}

	c.apiTest.Body = string(js)
	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = "/api/v2/bill-shares"
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.accessToken)
	c.apiTest.SendRequest()

	// Extract bill share ID from response
	if err := c.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	var billShare dto.BillShare
	if err := c.apiTest.UnmarshalResponseBodyPath("data", &billShare); err != nil {
		return err
	}

	c.billShareID = billShare.ID
	c.lastResponse = &billShare

	return nil
}

// Helper function for parsing EQUAL participants
func (c *cancelBillShareTest) parseEqualParticipants(
	participantsStr string,
) ([]dto.CreateBillShareParticipant, error) {
	participants := []dto.CreateBillShareParticipant{}
	if participantsStr == "" {
		return participants, nil
	}

	participantIDs := strings.Split(participantsStr, ",")
	for _, participantID := range participantIDs {
		participantID = strings.TrimSpace(participantID)

		userData, exists := c.users[participantID]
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

// Bill share status update steps
func (c *cancelBillShareTest) theBillShareStatusHasBeenUpdatedTo(status string) error {
	// Update the bill share status directly in the database
	_, err := c.PersistDB.UpdateBillShare(context.Background(), db.UpdateBillShareParams{
		ID: c.billShareID,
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

// Cancel bill share steps
func (c *cancelBillShareTest) iCancelTheBillShareWithTheFollowingDetails(cancelDetails *godog.Table) error {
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
	if !ok && cancelData["reason"] != nil {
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

	c.apiTest.Body = string(js)
	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = fmt.Sprintf("/api/v2/bill-shares/%s/cancel", c.billShareID.String())
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.accessToken)
	c.apiTest.SendRequest()

	return nil
}

func (c *cancelBillShareTest) iCancelTheBillShareWithNoReason() error {
	// Create empty request body
	requestBody := map[string]interface{}{}

	js, err := json.Marshal(requestBody)
	if err != nil {
		panic(err)
	}

	c.apiTest.Body = string(js)
	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = fmt.Sprintf("/api/v2/bill-shares/%s/cancel", c.billShareID.String())
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.accessToken)
	c.apiTest.SendRequest()

	return nil
}

// Validation steps
func (c *cancelBillShareTest) theBillShareShouldBeCancelledSuccessfully() error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	var billShare dto.BillShare
	if err := c.apiTest.UnmarshalResponseBodyPath("data", &billShare); err != nil {
		return err
	}

	c.lastResponse = &billShare

	return nil
}

func (c *cancelBillShareTest) theBillShareShouldHaveStatus(expectedStatus string) error {
	if c.lastResponse == nil {
		return fmt.Errorf("no bill share response available")
	}

	if string(c.lastResponse.Status) != expectedStatus {
		return fmt.Errorf("expected status %s, got %s", expectedStatus, c.lastResponse.Status)
	}

	return nil
}

func (c *cancelBillShareTest) theBillShareDescriptionShouldContain(expectedText string) error {
	if c.lastResponse == nil {
		return fmt.Errorf("no bill share response available")
	}

	if !strings.Contains(c.lastResponse.Note, expectedText) {
		return fmt.Errorf("expected note to contain '%s', got '%s'", expectedText, c.lastResponse.Note)
	}

	return nil
}

// Error validation steps
func (c *cancelBillShareTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return c.apiTest.AssertStatusCode(expectedCode)
}

func (c *cancelBillShareTest) iShouldGetErrorMessage(expectedMessage string) error {
	return c.apiTest.AssertStringValueOnPathInResponse("error.message", expectedMessage)
}

func (c *cancelBillShareTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		c.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, c.iAmRegisteredOnTheSystem)
	ctx.Step(`^merchants are available:$`, c.merchantsAreAvailable)
	ctx.Step(`^payment intents are created:$`, c.paymentIntentsAreCreated)

	// Authentication steps
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, c.iAmAuthenticatedAsUser)

	// Bill share creation steps
	ctx.Step(
		`^I have created a bill share with the following details:$`,
		c.iHaveCreatedABillShareWithTheFollowingDetails,
	)

	// Bill share status update steps
	ctx.Step(`^the bill share status has been updated to "([^"]*)"$`, c.theBillShareStatusHasBeenUpdatedTo)

	// Cancel bill share steps
	ctx.Step(`^I cancel the bill share with the following details:$`, c.iCancelTheBillShareWithTheFollowingDetails)
	ctx.Step(`^I cancel the bill share with no reason$`, c.iCancelTheBillShareWithNoReason)

	// Validation steps
	ctx.Step(`^the bill share should be cancelled successfully$`, c.theBillShareShouldBeCancelledSuccessfully)
	ctx.Step(`^the bill share should have status "([^"]*)"$`, c.theBillShareShouldHaveStatus)
	ctx.Step(`^the bill share note should contain "([^"]*)"$`, c.theBillShareDescriptionShouldContain)

	// Error validation steps
	ctx.Step(`^the request should fail with status code (\d+)$`, c.theRequestShouldFailWithStatusCode)
	ctx.Step(`^I should get error message "([^"]*)"$`, c.iShouldGetErrorMessage)

	ctx.After(
		func(
			ctx context.Context,
			_ *godog.Scenario,
			_ error,
		) (context.Context, error) {
			err := c.PersistDB.TruncateTable(context.Background(), c.Logger,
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
				c.Logger.Error(ctx, "error while truncating tables")
				return ctx, err
			}

			// Reset test state
			c.users = make(map[string]map[string]interface{})
			c.currentUser = ""
			c.accessToken = ""
			c.lastResponse = nil
			c.mockUsers = make([]sso.MockTable, 0)
			c.mockSSO = nil
			c.billShareID = uuid.Nil

			return ctx, nil
		})
}
