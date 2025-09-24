package pay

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

type payEphemeralQRTest struct {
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
	scanResponse    dto.EphemeralQRScanResponse
	generatedQRCode dto.EphemeralQRCode
}

func TestPayEphemeralQR(t *testing.T) {
	e := &payEphemeralQRTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	e.Instance = instance
	e.Logger.Named("pay-ephemeral-qr-test")
	e.pgxSeeder = &test.PgxSeeder{
		DB: e.Conn,
	}
	e.apiTest.InitializeServer(e.Server)
	e.apiTest.RunTest(t, "pay ephemeral qr test",
		&src.TestOptions{
			Paths: []string{
				"feature/pay.feature",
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

func (e *payEphemeralQRTest) InitializeScenario(ctx *godog.ScenarioContext) {
	// Setup steps
	ctx.Step(`^there is an active merchant with wallet and payment methods$`,
		e.thereIsAnActiveMerchantWithWalletAndPaymentMethods)
	ctx.Step(`^there is currency "([^"]*)" configured$`, e.thereIsCurrencyConfigured)
	ctx.Step(`^I am logged in as a merchant user$`, e.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, e.iHaveThePermission)

	ctx.Step(`^a customer scans the ephemeral QR code$`, e.aCustomerScansTheEphemeralQRCode)

	// Generation steps
	ctx.Step(`^the merchant requests to generate an ephemeral QR code with fixed amount "([^"]*)"$`,
		e.theMerchantRequestsToGenerateAnEphemeralQRCodeWithFixedAmount)
	ctx.Step(`^the merchant requests to generate a dynamic ephemeral QR code$`,
		e.theMerchantRequestsToGenerateADynamicEphemeralQRCode)
	ctx.Step(`^the customer should receive QR code details$`, e.theCustomerShouldReceiveQRCodeDetails)

	// Payment steps
	ctx.Step(`^the customer initiates payment with phone "([^"]*)" and name "([^"]*)"$`,
		e.theCustomerInitiatesPaymentWithPhoneAndName)
	ctx.Step(`^the customer initiates payment with phone "([^"]*)" and amount "([^"]*)"$`,
		e.theCustomerInitiatesPaymentWithPhoneAndAmount)
	ctx.Step(`^the customer tries to pay with invalid phone number$`, e.theCustomerTriesToPayWithInvalidPhoneNumber)
	ctx.Step(`^the customer tries to pay for an already used QR code$`, e.theCustomerTriesToPayForAnAlreadyUsedQRCode)

	// Assertion steps
	ctx.Step(`^a temporary QR code should be generated successfully$`, e.aTemporaryQRCodeShouldBeGeneratedSuccessfully)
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

func (e *payEphemeralQRTest) thereIsAnActiveMerchantWithWalletAndPaymentMethods() error {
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

	err = e.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "configs",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"max_payout":  decimal.NewFromFloat(1000),
			"min_payout":  decimal.NewFromFloat(10),
			"tax":         decimal.NewFromFloat(15),
			"vat":         decimal.NewFromFloat(1),
			"service_fee": decimal.NewFromFloat(1),
			"status":      "ACTIVE",
		},
	})
	if err != nil {
		return err
	}

	return nil
}

func (e *payEphemeralQRTest) thereIsCurrencyConfigured(currencyCode string) error {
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

func (e *payEphemeralQRTest) iAmLoggedInAsAMerchantUser() error {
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

func (e *payEphemeralQRTest) iHaveThePermission(perm string) error {
	user, ok := e.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := e.merchant.ID.String()
	_, err := e.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (e *payEphemeralQRTest) theMerchantRequestsToGenerateAnEphemeralQRCodeWithFixedAmount(amount string) error {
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

func (e *payEphemeralQRTest) theMerchantRequestsToGenerateADynamicEphemeralQRCode() error {
	e.createRequest = dto.CreateEphemeralQRRequest{
		WalletID:    e.wallet.ID,
		Description: "Dynamic payment",
		Size:        256,
	}

	return e.sendGenerateEphemeralQRRequest()
}

func (e *payEphemeralQRTest) sendGenerateEphemeralQRRequest() error {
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

func (e *payEphemeralQRTest) theCustomerInitiatesPaymentWithPhoneAndName(phone, fullName string) error {
	e.paymentRequest = dto.EphemeralQRPaymentRequest{
		QRCodeID:    e.qrCodeID,
		PhoneNumber: phone,
		FullName:    fullName,
		Email:       "customer@test.com",
	}

	// For fixed amount QR codes, don't include amount
	if !e.generatedQRCode.IsFixedAmount() {
		e.paymentRequest.Amount = decimal.NewFromInt(50)
	}

	return e.sendPaymentRequest()
}

func (e *payEphemeralQRTest) theCustomerInitiatesPaymentWithPhoneAndAmount(phone, amount string) error {
	amt, err := decimal.NewFromString(amount)
	if err != nil {
		return err
	}

	e.paymentRequest = dto.EphemeralQRPaymentRequest{
		QRCodeID:    e.qrCodeID,
		PhoneNumber: phone,
		FullName:    "Test Customer",
		Amount:      amt,
	}

	return e.sendPaymentRequest()
}

func (e *payEphemeralQRTest) theCustomerTriesToPayWithInvalidPhoneNumber() error {
	e.paymentRequest = dto.EphemeralQRPaymentRequest{
		QRCodeID:    e.qrCodeID,
		PhoneNumber: "invalid-phone",
		FullName:    "Test Customer",
	}

	return e.sendPaymentRequest()
}

func (e *payEphemeralQRTest) theCustomerTriesToPayForAnAlreadyUsedQRCode() error {
	// First, make a successful payment
	e.paymentRequest = dto.EphemeralQRPaymentRequest{
		QRCodeID:    e.qrCodeID,
		PhoneNumber: "+251911123456",
		FullName:    "Test Customer",
	}

	if !e.generatedQRCode.IsFixedAmount() {
		e.paymentRequest.Amount = decimal.NewFromInt(100)
	}

	// Then try to pay again with the same QR code
	return e.sendPaymentRequest()
}

func (e *payEphemeralQRTest) sendPaymentRequest() error {
	e.apiTest.URL = "/api/v2/checkout/ephemeral-qr/pay"
	e.apiTest.Method = http.MethodPost
	e.apiTest.SetHeader("Content-Type", "application/json")
	e.apiTest.SetBodyMap(map[string]interface{}{
		"qr_code_id":        e.paymentRequest.QRCodeID,
		"phone_number":      e.paymentRequest.PhoneNumber,
		"full_name":         e.paymentRequest.FullName,
		"email":             e.paymentRequest.Email,
		"amount":            e.paymentRequest.Amount,
		"payment_method_id": e.paymentRequest.PaymentMethodID,
	})
	e.apiTest.SendRequest()

	return nil
}

func (e *payEphemeralQRTest) aTemporaryQRCodeShouldBeGeneratedSuccessfully() error {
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

func (e *payEphemeralQRTest) theCustomerShouldReceiveQRCodeDetails() error {
	if err := e.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	if err := e.apiTest.UnmarshalResponseBodyPath("data", &e.scanResponse); err != nil {
		return err
	}

	if e.scanResponse.QRCode.ID != e.qrCodeID {
		return fmt.Errorf("scan response should contain correct QR code ID")
	}

	if e.scanResponse.Merchant.ID != e.merchant.ID {
		return fmt.Errorf("scan response should contain correct merchant information")
	}

	return nil
}

func (e *payEphemeralQRTest) aCustomerScansTheEphemeralQRCode() error {
	e.apiTest.URL = fmt.Sprintf("/api/v2/checkout/ephemeral-qr/%s", e.qrCodeID)
	e.apiTest.Method = http.MethodGet
	e.apiTest.SetHeader("Content-Type", "application/json")
	e.apiTest.SendRequest()

	return nil
}

func (e *payEphemeralQRTest) aPaymentIntentShouldBeCreatedSuccessfully() error {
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

func (e *payEphemeralQRTest) theQRCodeShouldBeMarkedAsUsed() error {
	// Try to scan the QR code again - it should fail or show as used
	e.apiTest.URL = fmt.Sprintf("/api/v2/checkout/ephemeral-qr/%s", e.qrCodeID)
	e.apiTest.Method = http.MethodGet
	e.apiTest.SetHeader("Content-Type", "application/json")
	e.apiTest.SendRequest()

	// Should return error indicating QR code is already used or not found
	return e.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (e *payEphemeralQRTest) theRequestShouldFailWithFieldError(expectedError string) error {
	return e.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedError)
}

func (e *payEphemeralQRTest) theRequestShouldFailWithError(expectedError string) error {
	return e.apiTest.AssertStringValueOnPathInResponse("error.message", expectedError)
}

func (e *payEphemeralQRTest) theResponseShouldContainStatusCode(expectedStatus int) error {
	return e.apiTest.AssertStatusCode(expectedStatus)
}
