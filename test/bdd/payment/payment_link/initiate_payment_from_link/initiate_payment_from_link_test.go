package initiatepaymentfromlink

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"

	"github.com/shopspring/decimal"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"

	"go.uber.org/zap"
)

type initiatePaymentFromLinkTest struct {
	test.Instance
	apiTest         src.ApiTest
	pgxSeeder       seed.DB
	merchant        dto.Merchant
	currency        dto.Currency
	branch          dto.Branch
	user            map[string]any
	paymentLink     dto.CreatePaymentLink
	paymentLinkID   uuid.UUID
	customerDetails dto.PaymentLinkCheckout
}

func TestInitiatePaymentFromLink(t *testing.T) {
	i := &initiatePaymentFromLinkTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../../")
	i.Instance = instance
	i.Logger.Named("initiate-payment-from-link-test")
	i.pgxSeeder = &test.PgxSeeder{
		DB: i.Conn,
	}
	i.apiTest.InitializeServer(i.Server)
	i.apiTest.RunTest(t, "initiate payment from link",
		&src.TestOptions{
			Paths: []string{
				"feature/initiate_payment_from_link.feature",
			},
		},
		i.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (i *initiatePaymentFromLinkTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := i.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &i.merchant)
	if err != nil {
		i.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))

		return err
	}

	i.merchant.ID = uuid.New()
	if err := i.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           i.merchant,
	}); err != nil {
		return err
	}

	if _, err := i.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  i.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	// Test currency data
	i.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	err = i.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           i.currency,
	})
	if err != nil {
		i.Logger.Error(context.Background(),
			"error unable to seed test currency", zap.Error(err))

		return err
	}

	if err := i.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: i.merchant.ID.String(),
		DomainID:   i.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}

	// Seed test branch data
	i.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         i.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}

	err = i.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           i.branch,
	})
	if err != nil {
		i.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))

		return err
	}

	return nil
}

func (i *initiatePaymentFromLinkTest) aPaymentLinkExistsWithoutPreBoundCustomer(paymentLinkTable *godog.Table) error {
	body, err := i.apiTest.ReadRow(paymentLinkTable, []src.Type{
		{
			Column: "total_amount",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	pl := dto.CreatePaymentLink{}

	err = json.Unmarshal([]byte(body), &pl)
	if err != nil {
		return err
	}

	plID := uuid.New()

	wallet, err := i.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), i.merchant.ID)
	if err != nil {
		return err
	}

	status, err := i.apiTest.ReadCellString(paymentLinkTable, "status")
	if err != nil {
		return err
	}

	details := map[string]interface{}{
		"id":               plID,
		"merchant_id":      i.merchant.ID,
		"title":            pl.Title,
		"description":      pl.Description,
		"total_amount":     pl.TotalAmount,
		"currency_id":      i.currency.ID,
		"is_product_based": constant.StatusBoolNO,
		"link_url":         pl.LinkURL,
		"code":             pl.Code,
		"wallet_id":        wallet.ID,
		"status":           status,
		"max_usage":        pl.MaxUsage,
	}

	if _, err := i.apiTest.ReadCellString(paymentLinkTable, "expires_at"); err == nil {
		details["expires_at"] = pl.ExpiresAt
	}

	if len(pl.Items) > 0 {
		details["is_product_based"] = constant.StatusBoolYes
	}

	err = i.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_links",
		PrimaryKeyName: "id",
		Data:           details,
	})
	if err != nil {
		return err
	}

	productID := uuid.New()

	// Insert product
	if err := i.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          productID,
			"name":        "Test Product",
			"status":      "ACTIVE",
			"description": "new product",
			"amount":      800,
			"type":        constant.PaymentTypeOneTime,
			"merchant_id": i.merchant.ID,
		},
	}); err != nil {
		return err
	}

	for _, item := range pl.Items {
		err = i.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_link_products",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"payment_link_id":         plID,
				"product_id":              item.ProductID,
				"merchant_quantity":       item.Quantity,
				"allow_customer_quantity": item.CustomerCanAdjust,
				"min_quantity":            item.MinQuantity,
				"max_quantity":            item.MaxQuantity,
			},
		})
		if err != nil {
			return err
		}
	}

	i.paymentLink = pl

	i.paymentLinkID = plID

	return err
}

func (i *initiatePaymentFromLinkTest) aPaymentLinkExistsWithPreBoundCustomer(paymentLinkTable *godog.Table) error {
	body, err := i.apiTest.ReadRow(paymentLinkTable, []src.Type{
		{
			Column: "total_amount",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	pl := dto.CreatePaymentLink{}

	err = json.Unmarshal([]byte(body), &pl)
	if err != nil {
		return err
	}

	plID := uuid.New()

	wallet, err := i.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), i.merchant.ID)
	if err != nil {
		return err
	}

	status, err := i.apiTest.ReadCellString(paymentLinkTable, "status")
	if err != nil {
		return err
	}

	details := map[string]interface{}{
		"id":               plID,
		"merchant_id":      i.merchant.ID,
		"title":            pl.Title,
		"description":      pl.Description,
		"total_amount":     pl.TotalAmount,
		"currency_id":      i.currency.ID,
		"is_product_based": constant.StatusBoolNO,
		"link_url":         pl.LinkURL,
		"code":             pl.Code,
		"wallet_id":        wallet.ID,
		"status":           status,
		"max_usage":        pl.MaxUsage,
	}

	if _, err := i.apiTest.ReadCellString(paymentLinkTable, "expires_at"); err == nil {
		details["expires_at"] = pl.ExpiresAt
	}

	if len(pl.Items) > 0 {
		details["is_product_based"] = constant.StatusBoolYes
	}

	err = i.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_links",
		PrimaryKeyName: "id",
		Data:           details,
	})
	if err != nil {
		return err
	}

	productID := uuid.New()

	// Insert product
	if err := i.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          productID,
			"name":        "Test Product",
			"status":      "ACTIVE",
			"description": "new product",
			"amount":      800,
			"type":        constant.PaymentTypeOneTime,
			"merchant_id": i.merchant.ID,
		},
	}); err != nil {
		return err
	}

	for _, item := range pl.Items {
		err = i.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_link_products",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"payment_link_id":         plID,
				"product_id":              item.ProductID,
				"merchant_quantity":       item.Quantity,
				"allow_customer_quantity": item.CustomerCanAdjust,
				"min_quantity":            item.MinQuantity,
				"max_quantity":            item.MaxQuantity,
			},
		})
		if err != nil {
			return err
		}
	}

	i.paymentLink = pl
	i.paymentLinkID = plID

	return err
}

func (i *initiatePaymentFromLinkTest) iProvideCustomerDetailsAndInitiatePayment(customerTable *godog.Table) error {
	body, err := i.apiTest.ReadRow(customerTable, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &i.customerDetails)
	if err != nil {
		return err
	}

	reqBody, err := json.Marshal(i.customerDetails)
	if err != nil {
		return err
	}

	i.apiTest.Body = string(reqBody)
	i.apiTest.URL = "/api/v2/checkout/payment-links/" + i.paymentLink.Code + "/initiate"
	i.apiTest.Method = http.MethodPost
	i.apiTest.SetHeader("Content-Type", "application/json")
	i.apiTest.SendRequest()

	return nil
}

func (i *initiatePaymentFromLinkTest) iInitiatePaymentWithoutProvidingCustomerDetails() error {
	i.apiTest.URL = "/api/v2/checkout/payment-links/" + i.paymentLink.Code + "/initiate"
	i.apiTest.Method = http.MethodPost
	i.apiTest.SetHeader("Content-Type", "application/json")
	i.apiTest.SendRequest()

	return nil
}
func (i *initiatePaymentFromLinkTest) iInitiatePaymentWithIncompleteCustomerDetails(customerTable *godog.Table) error {
	body, err := i.apiTest.ReadRow(customerTable, nil, true)
	if err != nil {
		return err
	}

	var customerData map[string]interface{}

	err = json.Unmarshal([]byte(body), &customerData)
	if err != nil {
		return err
	}

	reqBody, err := json.Marshal(customerData)
	if err != nil {
		return err
	}

	i.apiTest.Body = string(reqBody)
	i.apiTest.URL = "/api/v2/checkout/payment-links/" + i.paymentLink.Code + "/initiate"
	i.apiTest.Method = http.MethodPost
	i.apiTest.SetHeader("Content-Type", "application/json")
	i.apiTest.SendRequest()

	return nil
}

func (i *initiatePaymentFromLinkTest) thePaymentShouldBeInitiatedSuccessfully() error {
	return i.apiTest.AssertStatusCode(http.StatusOK)
}

func (i *initiatePaymentFromLinkTest) aPaymentIntentShouldBeCreated() error {
	return i.apiTest.AssertColumnExists("data.id")
}

func (i *initiatePaymentFromLinkTest) thePaymentLinkShouldBeUpdatedWithThePaymentIntentID() error {
	return i.apiTest.AssertColumnExists("data.payment_intent_id")
}

func (i *initiatePaymentFromLinkTest) thePaymentInitiationShouldFail() error {
	return i.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (i *initiatePaymentFromLinkTest) aPaymentLinkExistsWithMaxUsageLimit(paymentLinkTable *godog.Table) error {
	body, err := i.apiTest.ReadRow(paymentLinkTable, []src.Type{
		{
			Column: "total_amount",
			Kind:   src.Number,
		},
		{
			Column: "max_usage",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	pl := dto.CreatePaymentLink{}

	err = json.Unmarshal([]byte(body), &pl)
	if err != nil {
		return err
	}

	plID := uuid.New()

	wallet, err := i.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), i.merchant.ID)
	if err != nil {
		return err
	}

	pl.MerchantID = i.merchant.ID
	pl.WalletID = wallet.ID
	pl.CurrencyID = i.currency.ID

	status, err := i.apiTest.ReadCellString(paymentLinkTable, "status")
	if err != nil {
		return err
	}

	details := map[string]interface{}{
		"id":               plID,
		"merchant_id":      pl.MerchantID,
		"title":            pl.Title,
		"description":      pl.Description,
		"total_amount":     pl.TotalAmount,
		"currency_id":      pl.CurrencyID,
		"is_product_based": constant.StatusBoolNO,
		"link_url":         pl.LinkURL,
		"code":             pl.Code,
		"wallet_id":        pl.WalletID,
		"status":           status,
		"max_usage":        pl.MaxUsage,
	}

	if _, err := i.apiTest.ReadCellString(paymentLinkTable, "expires_at"); err == nil {
		details["expires_at"] = pl.ExpiresAt
	}

	if len(pl.Items) > 0 {
		details["is_product_based"] = constant.StatusBoolYes
	}

	err = i.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_links",
		PrimaryKeyName: "id",
		Data:           details,
	})
	if err != nil {
		return err
	}

	i.paymentLink = pl
	i.paymentLinkID = plID

	return nil
}

func (i *initiatePaymentFromLinkTest) thePaymentLinkHasAlreadyReachedItsMaximumUsage() error {
	// Create customers and successful payment intents to simulate max usage reached
	for j := 0; j < int(i.paymentLink.MaxUsage); j++ {
		// Create a customer
		customerID := uuid.New()

		err := i.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "customers",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":           customerID,
				"full_name":    fmt.Sprintf("Test Customer %d", j+1),
				"phone_number": fmt.Sprintf("+25191234567%d", j),
				"email":        fmt.Sprintf("test%d@example.com", j+1),
				"merchant_id":  i.merchant.ID,
				"status":       "ACTIVE",
			},
		})
		if err != nil {
			return err
		}

		// Create a successful payment intent linked to this payment link
		paymentIntentID := uuid.New()

		err = i.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                     paymentIntentID,
				"third_party_payment_id": fmt.Sprintf("TXN_%d", j+1),
				"payment_type":           "ONETIME",
				"amount":                 i.paymentLink.TotalAmount,
				"status":                 "SUCCEEDED",
				"currency_id":            i.currency.ID,
				"callback_url":           "https://example.com/callback",
				"return_url":             "https://example.com/return",
				"merchant_id":            i.merchant.ID,
				"description":            "Test payment",
				"bill_ref_no":            fmt.Sprintf("BILL_%d", j+1),
				"split_bill":             "NO",
				"customer_id":            customerID,
				"payment_link_id":        i.paymentLinkID,
				"channel":                "LINK",
			},
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (i *initiatePaymentFromLinkTest) theRequestShouldFailWithStatusCode(expectedCode int) error {
	return i.apiTest.AssertStatusCode(expectedCode)
}

func (i *initiatePaymentFromLinkTest) theRequestShouldSucceedWithStatusCode(expectedCode int) error {
	return i.apiTest.AssertStatusCode(expectedCode)
}

func (i *initiatePaymentFromLinkTest) iShouldGetErrorMessage(expectedMessage string) error {
	return i.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedMessage)
}

func (i *initiatePaymentFromLinkTest) thePaymentIntentShouldHaveAmount(expectedAmount string) error {
	var response dto.PaymentIntent
	if err := i.apiTest.UnmarshalResponseBodyPath("data", &response); err != nil {
		return err
	}

	amountStr, err := decimal.NewFromString(expectedAmount)
	if err != nil {
		return err
	}

	if !amountStr.Equal(response.Amount) {
		return fmt.Errorf("expected amount '%s' but got '%s'", expectedAmount, response.Amount.String())
	}

	return nil
}

func (i *initiatePaymentFromLinkTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := i.PersistDB.TruncateTable(ctx, i.Logger.Named("initiate payment from link test"), []string{
			"payment_intents",
			"customers",
			"payment_links",
			"wallets",
			"merchants",
			"currencies",
			"users",
			"branches",
		})
		if err != nil {
			return nil, err
		}

		return ctx, nil
	})

	ctx.Step(`^a merchant has been registered in the system$`, i.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^a payment link exists without pre-bound customer$`, i.aPaymentLinkExistsWithoutPreBoundCustomer)
	ctx.Step(`^a payment link exists with pre-bound customer$`, i.aPaymentLinkExistsWithPreBoundCustomer)
	ctx.Step(`^a payment link exists with max usage limit$`, i.aPaymentLinkExistsWithMaxUsageLimit)
	ctx.Step(`^the payment link has already reached its maximum usage$`, i.thePaymentLinkHasAlreadyReachedItsMaximumUsage)
	ctx.Step(`^I provide customer details and initiate payment$`, i.iProvideCustomerDetailsAndInitiatePayment)
	ctx.Step(`^I initiate payment without providing customer details$`, i.iInitiatePaymentWithoutProvidingCustomerDetails)
	ctx.Step(`^I initiate payment with incomplete customer details$`, i.iInitiatePaymentWithIncompleteCustomerDetails)
	ctx.Step(`^the payment should be initiated successfully$`, i.thePaymentShouldBeInitiatedSuccessfully)
	ctx.Step(`^a payment intent should be created$`, i.aPaymentIntentShouldBeCreated)
	ctx.Step(`^the payment link should be updated with the payment intent ID$`,
		i.thePaymentLinkShouldBeUpdatedWithThePaymentIntentID)
	ctx.Step(`^the payment initiation should fail$`, i.thePaymentInitiationShouldFail)

	ctx.Step(`^the request should succeed with status code (\d+)$`, i.theRequestShouldSucceedWithStatusCode)
	ctx.Step(`^the request should fail with status code (\d+)$`, i.theRequestShouldFailWithStatusCode)
	ctx.Step(`^I should get error message "([^"]*)"$`, i.iShouldGetErrorMessage)
	ctx.Step(`^the payment intent should have amount "([^"]*)"$`, i.thePaymentIntentShouldHaveAmount)
}
