package list_payment_intents_with_details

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

type listPaymentIntentsWithDetailsTest struct {
	test.Instance
	apiTest               src.ApiTest
	pgxSeeder             seed.DB
	users                 map[string]map[string]interface{}
	currency              dto.Currency
	paymentMethods        map[string]dto.PaymentMethod
	currentUser           string
	accessToken           string
	lastResponse          []dto.PaymentIntentWithDetails
	createdPaymentIntents []dto.PaymentIntentWithDetails
	mockSSO               platform.SSO
	mockUsers             []sso.MockTable
	privateKey            *rsa.PrivateKey
	queryParams           map[string]interface{}
	merchant              dto.Merchant
	branch                dto.Branch
}

func TestListPaymentIntentsWithDetails(t *testing.T) {
	p := &listPaymentIntentsWithDetailsTest{
		users:                 make(map[string]map[string]interface{}),
		paymentMethods:        make(map[string]dto.PaymentMethod),
		mockUsers:             make([]sso.MockTable, 0),
		createdPaymentIntents: make([]dto.PaymentIntentWithDetails, 0),
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("list-payment-intents-with-details-test")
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
	p.apiTest.RunTest(t, "list-payment-intents-with-details-test",
		&src.TestOptions{
			Paths: []string{
				"feature/list_payment_intents_with_details.feature",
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
func (b *listPaymentIntentsWithDetailsTest) iAmRegisteredOnTheSystem(users *godog.Table) error {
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

	return nil
}

func (b *listPaymentIntentsWithDetailsTest) merchantsAreAvailable(merchant *godog.Table) error {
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

	if err := b.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: b.merchant.ID.String(),
		DomainID:   b.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}

	// Seed test branch data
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

func (b *listPaymentIntentsWithDetailsTest) paymentMethodsAreAvailable(paymentMethods *godog.Table) error {
	body, err := b.apiTest.ReadRows(paymentMethods, nil, true)
	if err != nil {
		return err
	}

	var paymentMethodRows []map[string]interface{}

	err = json.Unmarshal([]byte(body), &paymentMethodRows)
	if err != nil {
		return err
	}

	for _, pmRow := range paymentMethodRows {
		name, ok := pmRow["name"].(string)
		if !ok {
			return fmt.Errorf("name is required for payment method")
		}

		label, ok := pmRow["label"].(string)
		if !ok {
			return fmt.Errorf("label is required for payment method %s", name)
		}

		logo, ok := pmRow["logo"].(string)
		if !ok {
			return fmt.Errorf("logo is required for payment method %s", name)
		}

		status, ok := pmRow["status"].(string)
		if !ok {
			return fmt.Errorf("status is required for payment method %s", name)
		}

		webSupport, ok := pmRow["web_support"].(string)
		if !ok {
			return fmt.Errorf("web_support is required for payment method %s", name)
		}

		pmID := uuid.New()
		paymentMethod := dto.PaymentMethod{
			ID:                       pmID,
			Name:                     constant.PaymentProvider(name),
			Label:                    label,
			Logo:                     logo,
			Status:                   constant.Status(status),
			WebSupport:               constant.StatusBool(webSupport),
			BillSupport:              constant.StatusBoolNO,
			RecurringSupport:         constant.StatusBoolYes,
			RequirePaymentInitiation: constant.StatusBoolYes,
			PayoutSupport:            constant.StatusBoolYes,
			RequireAccount:           constant.StatusBoolNO,
			CreatedAt:                time.Now(),
			UpdatedAt:                time.Now(),
		}

		err = b.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_methods",
			PrimaryKeyName: "id",
			Data:           paymentMethod,
		})
		if err != nil {
			return err
		}

		b.paymentMethods[name] = paymentMethod
	}

	return nil
}

func (b *listPaymentIntentsWithDetailsTest) currenciesAreAvailable(currencies *godog.Table) error {
	body, err := b.apiTest.ReadRows(currencies, nil, true)
	if err != nil {
		return err
	}

	var currencyRows []map[string]interface{}

	err = json.Unmarshal([]byte(body), &currencyRows)
	if err != nil {
		return err
	}

	for _, currencyRow := range currencyRows {
		name, ok := currencyRow["name"].(string)
		if !ok {
			return fmt.Errorf("name is required for currency")
		}

		code, ok := currencyRow["code"].(string)
		if !ok {
			return fmt.Errorf("code is required for currency")
		}

		status, ok := currencyRow["status"].(string)
		if !ok {
			return fmt.Errorf("status is required for currency")
		}

		currencyID := uuid.New()
		currency := dto.Currency{
			ID:     currencyID,
			Name:   name,
			Code:   code,
			Status: constant.Status(status),
		}

		err = b.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "currencies",
			PrimaryKeyName: "id",
			Data:           currency,
		})
		if err != nil {
			return err
		}

		// Store the first currency as default
		if b.currency.ID == uuid.Nil {
			b.currency = currency
		}
	}

	return nil
}

// Authentication steps
func (b *listPaymentIntentsWithDetailsTest) iAmAuthenticatedAsUser(userID string) error {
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

// Payment intent creation steps
func (b *listPaymentIntentsWithDetailsTest) iHaveTheFollowingPaymentIntentsWithDetails(
	paymentIntents *godog.Table) error {
	paymentIntentRows, err := b.apiTest.ReadRows(paymentIntents, nil, true)
	if err != nil {
		return err
	}

	var paymentIntentData []map[string]interface{}

	err = json.Unmarshal([]byte(paymentIntentRows), &paymentIntentData)
	if err != nil {
		return err
	}

	b.createdPaymentIntents = make([]dto.PaymentIntentWithDetails, 0)

	for i, piRow := range paymentIntentData {
		paymentType, ok := piRow["payment_type"].(string)
		if !ok {
			paymentType = string(constant.PaymentTypeOneTime)
		}

		amountStr, ok := piRow["amount"].(string)
		if !ok {
			amountStr = "100.00"
		}

		amount, err := decimal.NewFromString(amountStr)
		if err != nil {
			return fmt.Errorf("invalid amount: %v", err)
		}

		status, ok := piRow["status"].(string)
		if !ok {
			status = string(constant.StatusSucceeded)
		}

		description, ok := piRow["description"].(string)
		if !ok {
			description = fmt.Sprintf("Test payment %d", i+1)
		}

		paymentMethodName, ok := piRow["payment_method"].(string)
		if !ok {
			paymentMethodName = "TELEBIRR"
		}

		paymentMethod, exists := b.paymentMethods[paymentMethodName]
		if !exists {
			return fmt.Errorf("payment method %s not found", paymentMethodName)
		}

		payerUserID, ok := piRow["payer_user"].(string)
		if !ok {
			payerUserID = ""
		}

		var payerSSO string

		if payerUserID != "" {
			payerSSO, ok = b.users[payerUserID]["sso_id"].(string)
			if !ok {
				return fmt.Errorf("invalid sso_id for payer user %s", payerUserID)
			}
		}

		participantUserID, ok := piRow["participant_user"].(string)
		if !ok {
			participantUserID = ""
		}

		var participantSSO string

		if participantUserID != "" {
			participantData, exists := b.users[participantUserID]
			if !exists {
				return fmt.Errorf("participant user %s not found", participantUserID)
			}

			participantSSO, ok = participantData["sso_id"].(string)
			if !ok {
				return fmt.Errorf("invalid sso_id for participant user %s", participantUserID)
			}
		}

		// Create customer if needed (for non-P2P/TOPUP payments)
		var customerID uuid.UUID

		if constant.PaymentType(paymentType) == constant.PaymentTypeOneTime {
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

			customerID = customer.ID
			payerSSO = ""
		}

		// Create related entities based on data
		var (
			billShare *dto.BillShare
		)

		wallet, err := b.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), b.merchant.ID)
		if err != nil {
			return err
		}

		p, err := b.Persistence.PaymentIntent.CreatePaymentIntent(context.Background(), dto.CreatePaymentIntent{
			Amount:              decimal.NewFromInt(30),
			CurrencyID:          b.currency.ID,
			Description:         description,
			Status:              constant.Status(status),
			PaymentType:         constant.PaymentType(paymentType),
			BranchID:            b.branch.ID,
			CustomerID:          customerID,
			MerchantID:          b.merchant.ID,
			BillRefNO:           uuid.NewString(),
			SplitBill:           constant.StatusBoolNO,
			ConfigVersion:       1,
			ThirdPartyPaymentID: uuid.NewString(),
			CallBackURL:         b.merchant.CallbackURL,
			ReturnURL:           "http://test.com",
			Extra:               nil,
			WalletID:            wallet.ID,
			PayerUserID:         payerSSO,
			ParticipantUserID:   participantSSO,
		})
		if err != nil {
			return err
		}

		if _, err := b.PersistDB.UpdatePaymentIntent(context.Background(), db.UpdatePaymentIntentParams{
			ID:              p.ID,
			PaymentMethodID: sql.UUIDOrNull(paymentMethod.ID),
			Extra:           sql.MapJSONOrNull(nil),
		}); err != nil {
			return err
		}

		// Create bill share if specified

		if billShareNote, ok := piRow["bill_share_note"].(string); ok && billShareNote != "" {
			billShareID := uuid.New()

			err = b.pgxSeeder.Feed(test.PgxSeederTable{
				TableName:      "bill_shares",
				PrimaryKeyName: "id",
				Data: map[string]interface{}{
					"id":                billShareID,
					"payer_id":          payerSSO,
					"note":              billShareNote,
					"payment_intent_id": p.ID,
					"share_type":        "EQUAL",
					"status":            constant.StatusActive,
					"created_at":        time.Now().Add(-time.Duration(i) * time.Hour),
					"updated_at":        time.Now().Add(-time.Duration(i) * time.Hour),
				},
			})
			if err != nil {
				return err
			}

			billShare = &dto.BillShare{
				ID:              billShareID,
				PayerID:         payerSSO,
				Note:            billShareNote,
				PaymentIntentID: p.ID,
			}
		}

		// Store created payment intent info
		paymentIntent := dto.PaymentIntentWithDetails{
			PaymentIntent: dto.PaymentIntent{
				ID:                p.ID,
				PaymentType:       constant.PaymentType(paymentType),
				Amount:            amount,
				Status:            constant.Status(status),
				Description:       description,
				PayerUserID:       payerSSO,
				ParticipantUserID: participantSSO,
				CreatedAt:         time.Now().Add(-time.Duration(i) * time.Hour),
				UpdatedAt:         time.Now().Add(-time.Duration(i) * time.Hour),
			},
			PaymentMethod: &paymentMethod,
			BillShare:     billShare,
		}

		b.createdPaymentIntents = append(b.createdPaymentIntents, paymentIntent)
	}

	return nil
}

// Request steps
func (b *listPaymentIntentsWithDetailsTest) iRequestToListMyPaymentIntentsWithDetails() error {
	url := "/api/v2/users/transactions"

	b.apiTest.Method = http.MethodGet
	b.apiTest.URL = url
	b.apiTest.SetHeader("Content-Type", "application/json")
	b.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	b.apiTest.SetHeader("Authorization", "Bearer "+b.accessToken)
	b.apiTest.Body = ""

	b.apiTest.SendRequest()

	return nil
}

func (b *listPaymentIntentsWithDetailsTest) iRequestToListMyPaymentIntentsWithDetailsWithQuery(
	query *godog.Table) error {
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

	if searchStr, ok := b.queryParams["search"]; ok {
		if queryString != "" {
			queryString += "&"
		}

		queryString += fmt.Sprintf("search=%s", searchStr)
	}

	linkOperator := "AND"

	if linkOp, ok := b.queryParams["link_operator"]; ok {
		if linkOpStr, ok := linkOp.(string); ok {
			linkOperator = linkOpStr
		}
	}

	queryString += "&link_operator=" + linkOperator

	url := "/api/v2/users/transactions"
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
func (b *listPaymentIntentsWithDetailsTest) theRequestShouldSucceedWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *listPaymentIntentsWithDetailsTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return b.apiTest.AssertStatusCode(expectedCode)
}

func (b *listPaymentIntentsWithDetailsTest) iShouldGetAListOfPaymentIntentsWithDetails(expectedCount int) error {
	var paymentIntents []dto.PaymentIntentWithDetails
	if err := b.apiTest.UnmarshalResponseBodyPath("data", &paymentIntents); err != nil {
		return err
	}

	if len(paymentIntents) != expectedCount {
		return fmt.Errorf("expected %d payment intents, got %d", expectedCount, len(paymentIntents))
	}

	b.lastResponse = paymentIntents

	return nil
}

func (b *listPaymentIntentsWithDetailsTest) thePaymentIntentsShouldBeOrderedByCreationDateDescending() error {
	if len(b.lastResponse) <= 1 {
		return nil // No ordering to check for 0 or 1 item
	}

	// Check that payment intents are ordered by creation date (newest first)
	for i := 0; i < len(b.lastResponse)-1; i++ {
		if b.lastResponse[i].PaymentIntent.CreatedAt.Before(b.lastResponse[i+1].PaymentIntent.CreatedAt) {
			return fmt.Errorf("payment intents are not properly ordered by creation date descending")
		}
	}

	return nil
}

func (b *listPaymentIntentsWithDetailsTest) allPaymentIntentsShouldHavePaymentType(expectedType string) error {
	for _, pi := range b.lastResponse {
		if string(pi.PaymentIntent.PaymentType) != expectedType {
			return fmt.Errorf("expected all payment intents to have payment type %s, but found %s",
				expectedType, pi.PaymentIntent.PaymentType)
		}
	}

	return nil
}

func (b *listPaymentIntentsWithDetailsTest) allPaymentIntentsShouldHaveStatus(expectedStatus string) error {
	for _, pi := range b.lastResponse {
		if string(pi.PaymentIntent.Status) != expectedStatus {
			return fmt.Errorf("expected all payment intents to have status %s, but found %s",
				expectedStatus, pi.PaymentIntent.Status)
		}
	}

	return nil
}

func (b *listPaymentIntentsWithDetailsTest) allPaymentIntentsShouldHaveAmountGreaterThanOrEqualTo(minAmount int) error {
	for _, pi := range b.lastResponse {
		if pi.PaymentIntent.Amount.LessThan(decimal.NewFromInt(int64(minAmount))) {
			return fmt.Errorf(
				"expected all payment intents to have amount >= %d, but found %s",
				minAmount, pi.PaymentIntent.Amount.String())
		}
	}

	return nil
}

func (b *listPaymentIntentsWithDetailsTest) theResponseShouldContainPaginationMetadata() error {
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

func (b *listPaymentIntentsWithDetailsTest) theResponseShouldContainPaginationMetadataWithTotal(
	expectedTotal int) error {
	var metadata map[string]interface{}
	if err := b.apiTest.UnmarshalResponseBodyPath("meta_data", &metadata); err != nil {
		return fmt.Errorf("expected pagination metadata in response: %v", err)
	}

	total, ok := metadata["total"].(float64)
	if !ok {
		return fmt.Errorf("expected total field in metadata")
	}

	if int(total) != expectedTotal {
		return fmt.Errorf("expected total %d, got %d", expectedTotal, int(total))
	}

	return nil
}

func (b *listPaymentIntentsWithDetailsTest) eachPaymentIntentShouldIncludeComprehensiveDetails() error {
	for _, pi := range b.lastResponse {
		// Check that essential fields are present
		if pi.PaymentIntent.ID == uuid.Nil {
			return fmt.Errorf("payment intent ID is missing")
		}

		if pi.PaymentIntent.Amount.IsZero() {
			return fmt.Errorf("payment intent amount is missing")
		}

		if pi.PaymentIntent.Status == "" {
			return fmt.Errorf("payment intent status is missing")
		}

		if pi.PaymentIntent.PaymentType == "" {
			return fmt.Errorf("payment intent payment type is missing")
		}
	}

	return nil
}

func (b *listPaymentIntentsWithDetailsTest) thePaymentIntentDetailsShouldInclude(fields *godog.Table) error {
	if len(b.lastResponse) == 0 {
		return fmt.Errorf("no payment intents in response")
	}

	fieldRows, err := b.apiTest.ReadRows(fields, nil, true)
	if err != nil {
		return err
	}

	var fieldData []map[string]interface{}

	err = json.Unmarshal([]byte(fieldRows), &fieldData)
	if err != nil {
		return err
	}

	pi := b.lastResponse[0] // Check first payment intent

	for _, fieldRow := range fieldData {
		field, ok := fieldRow["field"].(string)
		if !ok {
			return fmt.Errorf("field name is required")
		}

		expectedValue, ok := fieldRow["value"].(string)
		if !ok {
			return fmt.Errorf("field value is required")
		}

		switch field {
		case "payment_method":
			if expectedValue == "not_null" && pi.PaymentMethod == nil {
				return fmt.Errorf("expected payment_method to be not null")
			}
		case "payer_user":
			if expectedValue == "not_null" && pi.PayerUser == nil {
				return fmt.Errorf("expected payer_user to be not null")
			}
		case "participant_user":
			if expectedValue == "not_null" && pi.ParticipantUser == nil {
				return fmt.Errorf("expected participant_user to be not null")
			}
		case "bill_share":
			if expectedValue == "not_null" && pi.BillShare == nil {
				return fmt.Errorf("expected bill_share to be not null")
			}

		case "merchant":
			if expectedValue == "not_null" && pi.PaymentIntent.Merchant.ID == uuid.Nil {
				return fmt.Errorf("expected merchant to be not null")
			}
		}
	}

	return nil
}

func (b *listPaymentIntentsWithDetailsTest) iShouldGetErrorMessage(expectedMessage string) error {
	return b.apiTest.AssertStringValueOnPathInResponse("error.message", expectedMessage)
}

func (b *listPaymentIntentsWithDetailsTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		b.apiTest.SetHeader("Content-Type", "application/json")
		b.queryParams = make(map[string]interface{})

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^I am registered on the system:$`, b.iAmRegisteredOnTheSystem)
	ctx.Step(`^merchants are available:$`, b.merchantsAreAvailable)
	ctx.Step(`^payment methods are available:$`, b.paymentMethodsAreAvailable)
	ctx.Step(`^currencies are available:$`, b.currenciesAreAvailable)

	// Authentication steps
	ctx.Step(`^I am authenticated as user "([^"]*)"$`, b.iAmAuthenticatedAsUser)

	// Payment intent creation steps
	ctx.Step(`^I have the following payment intents with details:$`, b.iHaveTheFollowingPaymentIntentsWithDetails)

	// Request steps
	ctx.Step(`^I request to list my payment intents with details$`, b.iRequestToListMyPaymentIntentsWithDetails)
	ctx.Step(`^I request to list my payment intents with details with query:$`,
		b.iRequestToListMyPaymentIntentsWithDetailsWithQuery)

	// Validation steps
	ctx.Step(`^the request should succeed with status code (\d+)$`, b.theRequestShouldSucceedWithStatusCode)
	ctx.Step(`^the request should fail with status code (\d+)$`, b.theRequestShouldFailWithStatusCode)
	ctx.Step(`^I should get a list of (\d+) payment intents with details$`, b.iShouldGetAListOfPaymentIntentsWithDetails)
	ctx.Step(`^the payment intents should be ordered by creation date descending$`,
		b.thePaymentIntentsShouldBeOrderedByCreationDateDescending)

	ctx.Step(`^all payment intents should have payment type "([^"]*)"$`, b.allPaymentIntentsShouldHavePaymentType)
	ctx.Step(`^all payment intents should have status "([^"]*)"$`, b.allPaymentIntentsShouldHaveStatus)
	ctx.Step(`^all payment intents should have amount greater than or equal to (\d+)$`,
		b.allPaymentIntentsShouldHaveAmountGreaterThanOrEqualTo)
	ctx.Step(`^the response should contain pagination metadata$`, b.theResponseShouldContainPaginationMetadata)
	ctx.Step(`^the response should contain pagination metadata with total (\d+)$`,
		b.theResponseShouldContainPaginationMetadataWithTotal)
	ctx.Step(`^each payment intent should include comprehensive details$`,
		b.eachPaymentIntentShouldIncludeComprehensiveDetails)
	ctx.Step(`^the payment intent details should include:$`, b.thePaymentIntentDetailsShouldInclude)
	ctx.Step(`^I should get error message "([^"]*)"$`, b.iShouldGetErrorMessage)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := b.PersistDB.TruncateTable(context.Background(), b.Logger,
			[]string{
				"bill_share_participants",
				"bill_shares",
				"payment_links",
				"payment_intents",
				"customers",
				"payment_methods",
				"wallets",
				"merchants",
				"users",
				"currencies",
				"branches",
			})
		if err != nil {
			b.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		// Reset test state
		b.users = make(map[string]map[string]interface{})
		b.paymentMethods = make(map[string]dto.PaymentMethod)
		b.currentUser = ""
		b.accessToken = ""
		b.lastResponse = nil
		b.createdPaymentIntents = nil
		b.mockUsers = make([]sso.MockTable, 0)
		b.mockSSO = nil
		b.queryParams = make(map[string]interface{})
		b.currency = dto.Currency{}

		return ctx, nil
	})
}
