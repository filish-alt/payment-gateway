package ephemeral_qr

import (
	"context"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type createEphemeralQRTest struct {
	test.Instance
	apiTest         src.ApiTest
	pgxSeeder       seed.DB
	merchant        dto.Merchant
	wallet          dto.Wallet
	paymentMethods  []dto.PaymentMethod
	currency        dto.Currency
	branch          dto.Branch
	user            map[string]any
	acc             string
	paymentIntent   dto.PaymentIntent
	createRequest   dto.CreateEphemeralQRRequest
	paymentRequest  dto.EphemeralQRPaymentRequest
	qrCodeID        string
	generatedQRCode dto.EphemeralQRCode
}

func TestEphemeralQR(t *testing.T) {
	e := &createEphemeralQRTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	e.Instance = instance
	e.Logger.Named("create-ephemeral-qr-test")
	e.pgxSeeder = &test.PgxSeeder{
		DB: e.Conn,
	}
	e.apiTest.InitializeServer(e.Server)
	e.apiTest.RunTest(t, "create ephemeral qr test",
		&src.TestOptions{
			Paths: []string{
				"feature/create.feature",
			},
		},
		e.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (e *createEphemeralQRTest) InitializeScenario(ctx *godog.ScenarioContext) {
	// Setup steps
	ctx.Step(`^there is an active merchant with wallet and payment methods$`,
		e.thereIsAnActiveMerchantWithWalletAndPaymentMethods)
	ctx.Step(`^there is currency "([^"]*)" configured$`, e.thereIsCurrencyConfigured)
	ctx.Step(`^I am logged in as a merchant user$`, e.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, e.iHaveThePermission)

	// Generation steps
	ctx.Step(`^the merchant requests to generate an ephemeral QR code with fixed amount "([^"]*)"$`,
		e.theMerchantRequestsToGenerateAnEphemeralQRCodeWithFixedAmount)
	ctx.Step(`^the merchant requests to generate a dynamic ephemeral QR code$`,
		e.theMerchantRequestsToGenerateADynamicEphemeralQRCode)
	ctx.Step(`^the merchant requests to generate an ephemeral QR code with description "([^"]*)"$`,
		e.theMerchantRequestsToGenerateAnEphemeralQRCodeWithDescription)
	ctx.Step(`^the merchant requests to generate an ephemeral QR code with invalid amount$`,
		e.theMerchantRequestsToGenerateAnEphemeralQRCodeWithInvalidAmount)

	// Assertion steps
	ctx.Step(`^a temporary QR code should be generated successfully$`, e.aTemporaryQRCodeShouldBeGeneratedSuccessfully)
	ctx.Step(`^the QR code should contain the merchant information$`, e.theQRCodeShouldContainTheMerchantInformation)
	ctx.Step(`^the QR code should be marked as fixed amount$`, e.theQRCodeShouldBeMarkedAsFixedAmount)
	ctx.Step(`^the QR code should be marked as dynamic amount$`, e.theQRCodeShouldBeMarkedAsDynamicAmount)
	ctx.Step(`^the QR code should contain base64 image data$`, e.theQRCodeShouldContainBase64ImageData)
	ctx.Step(`^a payment intent should be created successfully$`, e.aPaymentIntentShouldBeCreatedSuccessfully)
	ctx.Step(`^the QR code should be marked as used$`, e.theQRCodeShouldBeMarkedAsUsed)
	ctx.Step(`^the request should fail with error "([^"]*)"$`, e.theRequestShouldFailWithError)
	ctx.Step(`^the request should fail with field error "([^"]*)"$`, e.theRequestShouldFailWithFieldError)
	ctx.Step(`^the response should contain status code (\d+)$`, e.theResponseShouldContainStatusCode)

	// Cleanup
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := e.PersistDB.TruncateTable(context.Background(), e.Logger,
			[]string{
				"payment_intents", "customers", "wallets", "merchants", "accounts",
				"payment_methods", "currencies", "configs", "merchant_payment_keys",
				"users", "branches",
			})
		if err != nil {
			e.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		// Reset test data
		e.createRequest = dto.CreateEphemeralQRRequest{}
		e.paymentRequest = dto.EphemeralQRPaymentRequest{}
		e.qrCodeID = ""
		e.generatedQRCode = dto.EphemeralQRCode{}

		return ctx, nil
	})
}

func (e *createEphemeralQRTest) thereIsAnActiveMerchantWithWalletAndPaymentMethods() error {
	// Create merchant
	e.merchant = dto.Merchant{
		ID:              uuid.New(),
		Name:            "Test Merchant",
		MerchantName:    "test-merchant",
		Email:           "test@merchant.com",
		PhoneNumber:     "+251911123456",
		Status:          constant.StatusActive,
		CallbackURL:     "https://test.com/callback",
		ReturnURL:       "https://test.com/return",
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
		Address:         "Bole, Addis Ababa, Ethiopia",
		LicenseDocument: "testmerchant.jpg",
		LicenseNumber:   "123456789",
		TINNumber:       "123456789",
		Secret:          "test12",
		Logo:            "test.merchant.jpg",
		Recurring:       "twofcapital.com",
		Detail:          "this is test merchant info",
	}

	if err := e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           e.merchant,
	}); err != nil {
		return err
	}

	// Create accounting account for the wallet
	account, err := e.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      e.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: e.merchant.ID.String(),
			Name:          "Main wallet",
			Balance:       decimal.Zero,
		})
	if err != nil {
		return err
	}
	// Create wallet
	e.wallet = dto.Wallet{
		ID:         uuid.New(),
		MerchantID: e.merchant.ID,
		Name:       "Primary Wallet",
		Type:       constant.WalletTypeMain,
		Status:     constant.StatusActive,
		CreatedAt:  time.Now(),
		UpdatedAt:  time.Now(),
		WalletID:   account.Data.ID,
	}

	if err := e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "wallets",
		PrimaryKeyName: "id",
		Data:           e.wallet,
	}); err != nil {
		return err
	}

	// Create payment methods
	paymentMethod1 := dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "Telebirr",
		Name:                     constant.Telebirr,
		Status:                   constant.StatusActive,
		WebSupport:               constant.StatusBoolYes,
		BillSupport:              constant.StatusBoolNO,
		RecurringSupport:         constant.StatusBoolYes,
		RequirePaymentInitiation: constant.StatusBoolYes,
		PayoutSupport:            constant.StatusBoolYes,
		RequireAccount:           constant.StatusBoolNO,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}

	paymentMethod2 := dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "CBE Mobile",
		Name:                     constant.CBEMobile,
		Status:                   constant.StatusActive,
		WebSupport:               constant.StatusBoolYes,
		BillSupport:              constant.StatusBoolNO,
		RecurringSupport:         constant.StatusBoolYes,
		RequirePaymentInitiation: constant.StatusBoolYes,
		PayoutSupport:            constant.StatusBoolYes,
		RequireAccount:           constant.StatusBoolNO,
		CreatedAt:                time.Now(),
		UpdatedAt:                time.Now(),
	}

	e.paymentMethods = []dto.PaymentMethod{paymentMethod1, paymentMethod2}

	for _, pm := range e.paymentMethods {
		if err := e.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_methods",
			PrimaryKeyName: "id",
			Data:           pm,
		}); err != nil {
			return err
		}
	}

	// Create OPA tenant for the merchant
	if err := e.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: e.merchant.ID.String(),
		DomainID:   e.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}

	// Create branch for the merchant
	e.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         e.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}

	err = e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           e.branch,
	})
	if err != nil {
		e.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))

		return err
	}

	return nil
}

func (e *createEphemeralQRTest) thereIsCurrencyConfigured(currencyCode string) error {
	e.currency = dto.Currency{
		ID:        uuid.New(),
		Name:      "Ethiopian Birr",
		Code:      currencyCode,
		Status:    constant.StatusActive,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	return e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           e.currency,
	})
}

func (e *createEphemeralQRTest) iAmLoggedInAsAMerchantUser() error {
	err := e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           e.user,
	})
	if err != nil {
		return err
	}

	user, ok := e.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	e.acc, err = sso.GetAccessTokenFor(user, &e.Platform.SSO)

	return err
}

func (e *createEphemeralQRTest) iHaveThePermission(perm string) error {
	user, ok := e.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := e.merchant.ID.String()
	_, err := e.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (e *createEphemeralQRTest) theMerchantRequestsToGenerateAnEphemeralQRCodeWithFixedAmount(amount string) error {
	amt, err := decimal.NewFromString(amount)
	if err != nil {
		return err
	}

	e.createRequest = dto.CreateEphemeralQRRequest{
		Amount:      amt,
		WalletID:    e.wallet.ID,
		Description: "Test payment",
		Size:        256,
	}

	return e.sendGenerateEphemeralQRRequest()
}

func (e *createEphemeralQRTest) theMerchantRequestsToGenerateADynamicEphemeralQRCode() error {
	e.createRequest = dto.CreateEphemeralQRRequest{
		WalletID:    e.wallet.ID,
		Description: "Dynamic payment",
		Size:        256,
	}

	return e.sendGenerateEphemeralQRRequest()
}

func (e *createEphemeralQRTest) theMerchantRequestsToGenerateAnEphemeralQRCodeWithDescription(
	description string,
) error {
	e.createRequest = dto.CreateEphemeralQRRequest{
		Amount:      decimal.NewFromInt(100),
		WalletID:    e.wallet.ID,
		Description: description,
		Size:        256,
	}

	return e.sendGenerateEphemeralQRRequest()
}

func (e *createEphemeralQRTest) theMerchantRequestsToGenerateAnEphemeralQRCodeWithInvalidAmount() error {
	e.createRequest = dto.CreateEphemeralQRRequest{
		Amount:      decimal.NewFromInt(-100), // Invalid negative amount
		WalletID:    e.wallet.ID,
		Description: "Invalid request",
		Size:        254,
	}

	return e.sendGenerateEphemeralQRRequest()
}

func (e *createEphemeralQRTest) sendGenerateEphemeralQRRequest() error {
	e.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/ephemeral-qr", e.merchant.ID.String())
	e.apiTest.Method = http.MethodPost
	e.apiTest.SetHeader("Content-Type", "application/json")
	e.apiTest.SetHeader("Authorization", "Bearer "+e.acc)
	e.apiTest.SetBodyMap(map[string]interface{}{
		"amount":      e.createRequest.Amount,
		"wallet_id":   e.createRequest.WalletID,
		"description": e.createRequest.Description,
		"size":        e.createRequest.Size,
	})
	e.apiTest.SendRequest()

	return nil
}

func (e *createEphemeralQRTest) aTemporaryQRCodeShouldBeGeneratedSuccessfully() error {
	if err := e.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	if err := e.apiTest.UnmarshalResponseBodyPath("data", &e.generatedQRCode); err != nil {
		return err
	}

	e.qrCodeID = e.generatedQRCode.ID

	if e.generatedQRCode.ID == "" {
		return fmt.Errorf("QR code ID should not be empty")
	}

	if e.generatedQRCode.MerchantID != e.merchant.ID {
		return fmt.Errorf("QR code merchant ID should match")
	}

	return nil
}

func (e *createEphemeralQRTest) theQRCodeShouldContainTheMerchantInformation() error {
	if e.generatedQRCode.MerchantID != e.merchant.ID {
		return fmt.Errorf("QR code should contain correct merchant ID")
	}

	if e.generatedQRCode.WalletID != e.wallet.ID {
		return fmt.Errorf("QR code should contain correct wallet ID")
	}

	return nil
}

func (e *createEphemeralQRTest) theQRCodeShouldBeMarkedAsFixedAmount() error {
	if !e.generatedQRCode.IsFixedAmount() {
		return fmt.Errorf("QR code should be marked as fixed amount")
	}

	if e.generatedQRCode.Amount.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("QR code should have a positive fixed amount")
	}

	return nil
}

func (e *createEphemeralQRTest) theQRCodeShouldBeMarkedAsDynamicAmount() error {
	if e.generatedQRCode.IsFixedAmount() {
		return fmt.Errorf("QR code should be marked as dynamic amount")
	}

	return nil
}

func (e *createEphemeralQRTest) theQRCodeShouldContainBase64ImageData() error {
	if e.generatedQRCode.ImageData == "" {
		return fmt.Errorf("QR code should contain base64 image data")
	}

	return nil
}

func (e *createEphemeralQRTest) aPaymentIntentShouldBeCreatedSuccessfully() error {
	if err := e.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	if err := e.apiTest.UnmarshalResponseBodyPath("data", &e.paymentIntent); err != nil {
		return err
	}

	if e.paymentIntent.ID == uuid.Nil {
		return fmt.Errorf("payment intent should have a valid ID")
	}

	if e.paymentIntent.MerchantID != e.merchant.ID {
		return fmt.Errorf("payment intent should have correct merchant ID")
	}

	if e.paymentIntent.Status != constant.StatusPending {
		return fmt.Errorf("payment intent should have pending status")
	}

	return nil
}

func (e *createEphemeralQRTest) theQRCodeShouldBeMarkedAsUsed() error {
	// Try to scan the QR code again - it should fail or show as used
	e.apiTest.URL = fmt.Sprintf("/api/v2/checkout/ephemeral-qr/%s", e.qrCodeID)
	e.apiTest.Method = http.MethodGet
	e.apiTest.SetHeader("Content-Type", "application/json")
	e.apiTest.SendRequest()

	// Should return error indicating QR code is already used or not found
	return e.apiTest.AssertStatusCode(http.StatusNotFound)
}

func (e *createEphemeralQRTest) theRequestShouldFailWithFieldError(expectedError string) error {
	return e.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedError)
}

func (e *createEphemeralQRTest) theRequestShouldFailWithError(expectedError string) error {
	return e.apiTest.AssertStringValueOnPathInResponse("error.message", expectedError)
}

func (e *createEphemeralQRTest) theResponseShouldContainStatusCode(expectedStatus int) error {
	return e.apiTest.AssertStatusCode(expectedStatus)
}
