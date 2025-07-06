package updateqrcode

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"strings"
	"testing"
	"time"

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
)

type updateQrCodeTest struct {
	test.Instance
	apiTest     src.ApiTest
	dropDb      func() error
	pgxSeeder   seed.DB
	wallet      map[string]string
	token       string
	merchant    dto.Merchant
	merchantKey seed.Seed
	user        map[string]any
	acc         string
	qrCode      *dto.QrCode
	qrCodeID    uuid.UUID
	invalidQrID uuid.UUID
}

func TestUpdateQRCode(t *testing.T) {
	q := &updateQrCodeTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	q.Instance, q.dropDb = test.Initiate("../../../../")
	q.pgxSeeder = &test.PgxSeeder{
		DB: q.Conn,
	}
	q.apiTest.InitializeServer(q.Server)
	q.apiTest.RunTest(t, "update qr code test", &src.TestOptions{
		Paths: []string{
			"feature/update-qr-code.feature",
		},
	}, q.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := q.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (c *updateQrCodeTest) aMerchantIsRegisteredInTheSystem(req *godog.Table) error {
	body, err := c.apiTest.ReadRow(req, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	merchant := seed.Seed{
		Name: "merchant",
		DB:   c.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := merchant.Feed(); err != nil {
		return err
	}

	pgxData, ok := merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	c.merchant, ok = pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	// Create main wallet for merchant
	merchantAccount, err := c.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      c.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: m.ID.String(),
			Name:          c.merchant.Name,
			Balance:       decimal.NewFromFloat(10000.00),
		})
	if err != nil {
		return err
	}

	if _, err := c.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    merchantAccount.Data.ID,
		MerchantID:  m.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	token, tokenID, err := c.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	c.merchantKey = seed.Seed{
		Name: "merchant_keys",
		DB:   c.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchant_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":             uuid.New(),
				"token_id":       tokenID,
				"webhook_secret": c.Platform.Token.GenerateRandomKey(),
				"merchant_id":    m.ID,
				"status":         constant.StatusActive,
			},
		},
	}

	if err = c.merchantKey.Feed(); err != nil {
		return err
	}

	c.token = token

	return c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	})
}

func (c *updateQrCodeTest) theMerchantHasAnExistingWallet(req *godog.Table) error {
	var err error

	c.wallet, err = c.apiTest.ReadRowToMapString(req)
	if err != nil {
		return err
	}

	// Create accounting account for the wallet
	account, err := c.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      c.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: c.merchant.ID.String(),
			Name:          c.wallet["name"],
			Balance:       decimal.NewFromFloat(1000.00),
		})
	if err != nil {
		return err
	}

	c.wallet["merchant_id"] = c.merchant.ID.String()
	c.wallet["wallet_id"] = account.Data.ID
	c.wallet["id"] = "cef6dd6d-9a45-4f76-b43c-db73561e6a14"

	wallet := seed.Seed{
		Name: "wallet",
		DB:   c.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "wallets",
			PrimaryKeyName: "id",
			Data:           c.wallet,
		},
	}

	if err := wallet.Feed(); err != nil {
		return err
	}

	return nil
}

func (c *updateQrCodeTest) aValidQRCodeExistsForTheWallet(req *godog.Table) error {
	// Read QR code details from table
	qrData, err := c.apiTest.ReadRowToMapString(req)
	if err != nil {
		return err
	}

	// Generate QR code ID
	c.qrCodeID = uuid.New()

	// Parse amount
	amount, err := decimal.NewFromString(qrData["amount"])
	if err != nil {
		return fmt.Errorf("invalid amount: %v", err)
	}

	// Parse QR code type
	qrType := constant.QrCodeType(qrData["type"])

	// Create QR code data
	qrCodeData := map[string]any{
		"id":          c.qrCodeID,
		"wallet_id":   c.wallet["id"],
		"amount":      amount,
		"type":        qrType,
		"status":      constant.StatusActive,
		"name":        qrData["name"],
		"description": qrData["description"],
		"created_at":  time.Now(),
		"updated_at":  time.Now(),
	}

	// Add expires_at if provided
	if expiresAt, exists := qrData["expires_at"]; exists && expiresAt != "" {
		expTime, err := time.Parse(time.RFC3339, expiresAt)
		if err != nil {
			return fmt.Errorf("invalid expires_at format: %v", err)
		}

		qrCodeData["expires_at"] = expTime
	}

	// Insert QR code into database
	qrCodeSeed := seed.Seed{
		Name: "qr_code",
		DB:   c.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "qr_codes",
			PrimaryKeyName: "id",
			Data:           qrCodeData,
		},
	}

	if err := qrCodeSeed.Feed(); err != nil {
		return err
	}

	// Store the QR code for reference
	c.qrCode = &dto.QrCode{
		ID:          c.qrCodeID,
		Amount:      amount,
		Type:        qrType,
		Status:      constant.StatusActive,
		Name:        qrData["name"],
		Description: qrData["description"],
	}

	return nil
}

func (c *updateQrCodeTest) iAmLoggedInAsAMerchantUserWithPermissions(perm string) error {
	err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           c.user,
	})
	if err != nil {
		return err
	}

	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	c.acc, err = sso.GetAccessTokenFor(user, &c.Platform.SSO)
	if err != nil {
		return err
	}

	return c.iHaveTheUpdateQRCodePermission(perm)
}

func (c *updateQrCodeTest) iHaveTheUpdateQRCodePermission(perm string) error {
	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := c.merchant.ID.String()
	_, err := c.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (c *updateQrCodeTest) anInvalidQRCodeIDExists() error {
	c.invalidQrID = uuid.New() // Generate a random UUID that doesn't exist in DB
	return nil
}

func (c *updateQrCodeTest) iUpdateTheQRCodeWithDetails(updateDetails *godog.Table) error {
	body, err := c.apiTest.ReadRow(updateDetails, nil, true)
	if err != nil {
		return err
	}

	c.apiTest.Body = body

	return nil
}

func (c *updateQrCodeTest) sendUpdateRequest() error {
	qrID := c.qrCodeID.String()
	if c.invalidQrID != uuid.Nil {
		qrID = c.invalidQrID.String()
	}

	c.apiTest.Method = http.MethodPut
	c.apiTest.URL = "/api/v2/merchants/" + c.merchant.ID.String() + "/qr-codes/" + qrID
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SendRequest()

	return nil
}

func (c *updateQrCodeTest) theQRCodeShouldBeUpdatedSuccessfully() error {
	if err := c.sendUpdateRequest(); err != nil {
		return err
	}

	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	var response dto.QrCode
	if err := c.apiTest.UnmarshalResponseBodyPath("data", &response); err != nil {
		return err
	}

	if response.ID != c.qrCodeID {
		return fmt.Errorf("QR code ID mismatch")
	}

	// Update our local reference
	c.qrCode = &response

	return nil
}

func (c *updateQrCodeTest) theQRCodeAmountShouldBe(expectedAmount string) error {
	expected, err := decimal.NewFromString(expectedAmount)
	if err != nil {
		return fmt.Errorf("invalid expected amount: %v", err)
	}

	if !c.qrCode.Amount.Equal(expected) {
		return fmt.Errorf("expected amount %s, got %s", expectedAmount, c.qrCode.Amount.String())
	}

	return nil
}

func (c *updateQrCodeTest) theQRCodeStatusShouldBe(expectedStatus string) error {
	if string(c.qrCode.Status) != expectedStatus {
		return fmt.Errorf("expected status %s, got %s", expectedStatus, string(c.qrCode.Status))
	}

	return nil
}

func (c *updateQrCodeTest) theQRCodeNameShouldBe(expectedName string) error {
	if c.qrCode.Name != expectedName {
		return fmt.Errorf("expected name %s, got %s", expectedName, c.qrCode.Name)
	}

	return nil
}

func (c *updateQrCodeTest) theQRCodeDescriptionShouldBe(expectedDescription string) error {
	if c.qrCode.Description != expectedDescription {
		return fmt.Errorf("expected description %s, got %s", expectedDescription, c.qrCode.Description)
	}

	return nil
}

func (c *updateQrCodeTest) theQRCodeExpirationShouldBe(expectedExpiration string) error {
	expected, err := time.Parse(time.RFC3339, expectedExpiration)
	if err != nil {
		return fmt.Errorf("invalid expected expiration format: %v", err)
	}

	if !c.qrCode.ExpiresAt.Equal(expected) {
		return fmt.Errorf("expected expiration %s, got %s", expectedExpiration, c.qrCode.ExpiresAt.Format(time.RFC3339))
	}

	return nil
}

func (c *updateQrCodeTest) theRequestShouldFailWithError(errorMsg string) error {
	if err := c.sendUpdateRequest(); err != nil {
		return err
	}

	if err := c.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return c.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errorMsg)
}

func (c *updateQrCodeTest) theRequestShouldSucceed() error {
	return c.theQRCodeShouldBeUpdatedSuccessfully()
}

func (c *updateQrCodeTest) theRequestShouldFailWith(errorMsg string) error {
	return c.theRequestShouldFailWithError(errorMsg)
}

func (c *updateQrCodeTest) theRequestShould(result string) error {
	if strings.HasPrefix(result, "fail with") {
		// Extract error message from "fail with 'error message' error"
		parts := strings.SplitN(result, "\"", 3)
		if len(parts) >= 2 {
			return c.theRequestShouldFailWithError(parts[1])
		}

		return fmt.Errorf("invalid error format: %s", result)
	} else if result == "succeed" {
		return c.theRequestShouldSucceed()
	}

	return fmt.Errorf("unknown result type: %s", result)
}

func (c *updateQrCodeTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			c.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := c.PersistDB.TruncateTable(ctx, c.Logger, []string{
			"users",
			"qr_code_payment_channels",
			"qr_codes",
			"wallets",
			"merchants",
		}); err != nil {
			return ctx, err
		}

		// Reset test state
		c.qrCode = nil
		c.qrCodeID = uuid.Nil
		c.invalidQrID = uuid.Nil

		return ctx, nil
	})

	// Setup steps
	ctx.Step(`^A merchant is registered in the system$`, c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^the merchant has an existing wallet$`, c.theMerchantHasAnExistingWallet)
	ctx.Step(`^a valid QR code exists for the wallet$`, c.aValidQRCodeExistsForTheWallet)
	ctx.Step(`^I am logged in as a merchant user with "([^"]*)" permissions$`,
		c.iAmLoggedInAsAMerchantUserWithPermissions)
	ctx.Step(`^an invalid QR code ID exists$`, c.anInvalidQRCodeIDExists)

	// Update QR Code steps
	ctx.Step(`^I update the QR code with details$`, c.iUpdateTheQRCodeWithDetails)
	ctx.Step(`^the QR code should be updated successfully$`, c.theQRCodeShouldBeUpdatedSuccessfully)

	// Assertion steps
	ctx.Step(`^the QR code amount should be "([^"]*)"$`, c.theQRCodeAmountShouldBe)
	ctx.Step(`^the QR code status should be "([^"]*)"$`, c.theQRCodeStatusShouldBe)
	ctx.Step(`^the QR code name should be "([^"]*)"$`, c.theQRCodeNameShouldBe)
	ctx.Step(`^the QR code description should be "([^"]*)"$`, c.theQRCodeDescriptionShouldBe)
	ctx.Step(`^the QR code expiration should be "([^"]*)"$`, c.theQRCodeExpirationShouldBe)

	// Error handling steps
	ctx.Step(`^the request should fail with "([^"]*)" error$`, c.theRequestShouldFailWithError)
	ctx.Step(`^the request should succeed$`, c.theRequestShouldSucceed)
	ctx.Step(`^the request should fail with "([^"]*)" error$`, c.theRequestShouldFailWith)
	ctx.Step(`^the request should (.+)$`, c.theRequestShould)
}
