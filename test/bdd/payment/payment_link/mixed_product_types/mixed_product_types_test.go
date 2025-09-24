package mixedproducttypes

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"testing"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type mixedProductTypesTest struct {
	test.Instance
	apiTest     src.ApiTest
	pgxSeeder   seed.DB
	paymentLink dto.CreatePaymentLinkInput
	merchant    dto.Merchant
	currency    dto.Currency
	branch      dto.Branch
	wallet      dto.Wallet
	user        map[string]any
	acc         string
	products    []dto.Product
	prices      []dto.Price
}

func TestMixedProductTypes(t *testing.T) {
	m := &mixedProductTypesTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../../")
	m.Instance = instance
	m.Logger.Named("mixed-product-types-test")
	m.pgxSeeder = &test.PgxSeeder{
		DB: m.Conn,
	}
	m.apiTest.InitializeServer(m.Server)
	m.apiTest.RunTest(t, "payment links with mixed product types",
		&src.TestOptions{
			Paths: []string{
				"feature/mixed_product_types.feature",
			},
		},
		m.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (m *mixedProductTypesTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := m.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &m.merchant)
	if err != nil {
		m.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))

		return err
	}

	m.merchant.ID = uuid.New()
	if err := m.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           m.merchant,
	}); err != nil {
		return err
	}

	// Create wallet
	wallet, err := m.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  m.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	})
	if err != nil {
		return err
	}

	m.wallet.ID = wallet.ID

	// Test currency data
	m.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	err = m.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           m.currency,
	})
	if err != nil {
		m.Logger.Error(context.Background(),
			"error unable to seed test currency", zap.Error(err))

		return err
	}

	if err := m.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.merchant.ID.String(),
		DomainID:   m.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}

	// Seed test branch data
	m.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         m.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}

	err = m.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           m.branch,
	})
	if err != nil {
		m.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))

		return err
	}

	return nil
}

func (m *mixedProductTypesTest) thereAreProductsWithDifferentTypes(productsTable *godog.Table) error {
	body, err := m.apiTest.ReadRows(productsTable, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &m.products)
	if err != nil {
		return err
	}

	// Create products with different types
	for i, product := range m.products {
		productID := uuid.New()
		m.products[i].ID = productID
		m.products[i].MerchantID = m.merchant.ID
		m.products[i].BranchID = m.branch.ID

		// For recurring products, amount should be 0 as it comes from prices
		if constant.ProductType(product.ProductType) == constant.ProductTypeRecurring {
			m.products[i].Amount = decimal.NewFromInt(0)
		}

		err = m.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "products",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":          productID,
				"name":        product.Name,
				"status":      product.Status,
				"description": product.Description,
				"amount":      m.products[i].Amount,
				"type":        product.ProductType,
				"merchant_id": m.merchant.ID,
				"branch_id":   m.branch.ID,
			},
		})
		if err != nil {
			m.Logger.Error(context.Background(),
				"error unable to seed test product", zap.Error(err))

			return err
		}
	}

	return nil
}

func (m *mixedProductTypesTest) theRecurringProductsHavePrices(pricesTable *godog.Table) error {
	body, err := m.apiTest.ReadRows(pricesTable, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
		{
			Column: "frequency_interval",
			Kind:   src.Number,
		},
		{
			Column: "recurring_cycle",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	var pricesData []map[string]any
	if err := json.Unmarshal([]byte(body), &pricesData); err != nil {
		return err
	}

	// Create prices for recurring products
	for _, priceData := range pricesData {
		productName := fmt.Sprintf("%v", priceData["product_name"])

		// Find the product by name
		var productID uuid.UUID

		for _, product := range m.products {
			if product.Name == productName {
				productID = product.ID
				break
			}
		}

		if productID == uuid.Nil {
			return fmt.Errorf("product not found: %s", productName)
		}

		amount, err := decimal.NewFromString(fmt.Sprintf("%v", priceData["amount"]))
		if err != nil {
			return fmt.Errorf("invalid amount: %w", err)
		}

		frequencyInterval, err := strconv.ParseInt(fmt.Sprintf("%v", priceData["frequency_interval"]), 10, 32)
		if err != nil {
			return fmt.Errorf("invalid frequency_interval: %w", err)
		}

		recurringCycle, err := strconv.ParseInt(fmt.Sprintf("%v", priceData["recurring_cycle"]), 10, 32)
		if err != nil {
			return fmt.Errorf("invalid recurring_cycle: %w", err)
		}

		// Parse expiration date
		expirationStr := fmt.Sprintf("%v", priceData["expiration"])

		expiration, err := time.Parse("2006-01-02", expirationStr)
		if err != nil {
			return fmt.Errorf("invalid expiration date: %w", err)
		}

		priceID := uuid.New()
		price := dto.Price{
			ID:                productID,
			Name:              fmt.Sprintf("%v", priceData["name"]),
			ProductID:         productID,
			CurrencyID:        m.currency.ID,
			Description:       fmt.Sprintf("%v", priceData["description"]),
			Amount:            amount,
			Expiration:        expiration,
			Frequency:         constant.Frequency(fmt.Sprintf("%v", priceData["frequency"])),
			FrequencyInterval: frequencyInterval,
			RecurringCycle:    recurringCycle,
			Status:            constant.StatusActive,
		}

		m.prices = append(m.prices, price)

		err = m.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                 priceID,
				"name":               price.Name,
				"product_id":         productID,
				"currency_id":        m.currency.ID,
				"description":        price.Description,
				"amount":             amount,
				"expiration":         expiration,
				"frequency":          price.Frequency,
				"frequency_interval": frequencyInterval,
				"recurring_cycle":    recurringCycle,
				"status":             price.Status,
			},
		})
		if err != nil {
			m.Logger.Error(context.Background(),
				"error unable to seed test price", zap.Error(err))

			return err
		}
	}

	return nil
}

func (m *mixedProductTypesTest) iFillOutProductBasedPaymentLinkDetails(paymentLinkTable *godog.Table) error {
	body, err := m.apiTest.ReadRows(paymentLinkTable, nil, true)
	if err != nil {
		return err
	}

	var rows []map[string]any
	if err := json.Unmarshal([]byte(body), &rows); err != nil {
		return err
	}

	items := make([]dto.PaymentLinkItemInput, 0, len(rows))

	for _, row := range rows {
		m.paymentLink.Title = fmt.Sprintf("%v", row["title"])

		// Handle expires_at
		expiresAtStr := fmt.Sprintf("%v", row["expires_at"])
		if expiresAtStr != "" && expiresAtStr != "<nil>" {
			t, err := time.Parse(time.RFC3339, expiresAtStr)
			if err != nil {
				return fmt.Errorf("invalid expires_at: %w", err)
			}

			m.paymentLink.ExpiresAt = &t
		}

		// Handle total_amount
		if totalAmountStr := fmt.Sprintf("%v", row["total_amount"]); totalAmountStr != "" && totalAmountStr != "<nil>" {
			dec, err := decimal.NewFromString(totalAmountStr)
			if err != nil {
				return fmt.Errorf("invalid total_amount: %w", err)
			}

			m.paymentLink.TotalAmount = dec
		}

		productName := fmt.Sprintf("%v", row["product_name"])
		if productName == "" || productName == "<nil>" {
			continue
		}

		var matchedProductID uuid.UUID

		for _, product := range m.products {
			if product.Name == productName {
				matchedProductID = product.ID
				break
			}
		}

		if matchedProductID == uuid.Nil {
			return fmt.Errorf("no matching product found for %q", productName)
		}

		quantity, err := strconv.ParseInt(fmt.Sprintf("%v", row["quantity"]), 10, 32)
		if err != nil {
			return fmt.Errorf("invalid quantity: %w", err)
		}

		minQuantity, err := strconv.ParseInt(fmt.Sprintf("%v", row["min_quantity"]), 10, 64)
		if err != nil {
			return fmt.Errorf("invalid min_quantity: %w", err)
		}

		maxQuantity, err := strconv.ParseInt(fmt.Sprintf("%v", row["max_quantity"]), 10, 64)
		if err != nil {
			return fmt.Errorf("invalid max_quantity: %w", err)
		}

		customerCanAdjust, err := strconv.ParseBool(fmt.Sprintf("%v", row["customer_can_adjust"]))
		if err != nil {
			return fmt.Errorf("invalid customer_can_adjust: %w", err)
		}

		items = append(items, dto.PaymentLinkItemInput{
			ID:                uuid.New(),
			ProductID:         matchedProductID,
			Quantity:          quantity,
			CustomerCanAdjust: customerCanAdjust,
			MinQuantity:       minQuantity,
			MaxQuantity:       maxQuantity,
		})
	}

	m.paymentLink.Items = items
	m.paymentLink.CurrencyID = m.currency.ID
	m.paymentLink.WalletID = m.wallet.ID

	reqBody, err := json.Marshal(m.paymentLink)
	if err != nil {
		return err
	}

	m.apiTest.Body = string(reqBody)

	return nil
}

func (m *mixedProductTypesTest) iSendARequestToCreateThePaymentLink() error {
	m.apiTest.URL = "/api/v2/merchants/" + m.merchant.ID.String() + "/payment-links"
	m.apiTest.Method = http.MethodPost
	m.apiTest.SetHeader("Content-Type", "application/json")
	m.apiTest.SetHeader("Authorization", "Bearer "+m.acc)
	m.apiTest.SendRequest()

	return nil
}

func (m *mixedProductTypesTest) iSendARequestToGetThePaymentLinkByID() error {
	// First get the created payment link ID from the previous create response
	var response dto.PaymentLink
	if err := m.apiTest.UnmarshalResponseBodyPath("data", &response); err != nil {
		return err
	}

	m.apiTest.URL = "/api/v2/merchants/" + m.merchant.ID.String() + "/payment-links/id/" + response.ID.String()
	m.apiTest.Method = http.MethodGet
	m.apiTest.SetHeader("Authorization", "Bearer "+m.acc)
	m.apiTest.SendRequest()

	return nil
}

func (m *mixedProductTypesTest) thePaymentLinkShouldBeCreatedSuccessfully() error {
	return m.apiTest.AssertStatusCode(http.StatusCreated)
}

func (m *mixedProductTypesTest) thePaymentLinkShouldBeRetrievedSuccessfully() error {
	return m.apiTest.AssertStatusCode(http.StatusOK)
}

func (m *mixedProductTypesTest) theRecurringProductShouldHavePricesWithCorrectDetails() error {
	var response dto.PaymentLink
	if err := m.apiTest.UnmarshalResponseBodyPath("data", &response); err != nil {
		return err
	}

	var recurringProduct *dto.PaymentLinkProduct

	for _, product := range response.Products {
		if constant.ProductType(product.Type) == constant.ProductTypeRecurring {
			recurringProduct = &product
			break
		}
	}

	if recurringProduct == nil {
		return fmt.Errorf("no recurring product found")
	}

	if len(recurringProduct.Prices) == 0 {
		return fmt.Errorf("recurring product should have prices")
	}

	// Verify price details
	price := recurringProduct.Prices[0]
	if price.Amount.LessThanOrEqual(decimal.Zero) {
		return fmt.Errorf("price amount should be > 0")
	}

	if price.Frequency == "" {
		return fmt.Errorf("price should have frequency")
	}

	if price.FrequencyInterval <= 0 {
		return fmt.Errorf("price should have frequency_interval > 0")
	}

	return nil
}

func (m *mixedProductTypesTest) iAmLoggedInAsAMerchantUser() error {
	err := m.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           m.user,
	})
	if err != nil {
		return err
	}

	user, ok := m.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	m.acc, err = sso.GetAccessTokenFor(user, &m.Platform.SSO)

	return err
}

func (m *mixedProductTypesTest) iHaveThePermission(perm1, perm2 string) error {
	user, ok := m.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := m.merchant.ID.String()
	_, err := m.AssignRole(
		user,
		tenant,
		"mod",
		[]permission.Permissions{permission.Permissions(perm1),
			permission.Permissions(perm2),
		},
	)

	return err
}

func (m *mixedProductTypesTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := m.PersistDB.TruncateTable(ctx, m.Logger.Named("mixed product types test"), []string{
			"payment_link_products",
			"payment_links",
			"prices",
			"products",
			"wallets",
			"merchants",
			"currencies",
			"users",
			"branches",
		})
		if err != nil {
			return nil, err
		}

		// Reset test data
		m.paymentLink = dto.CreatePaymentLinkInput{}
		m.products = []dto.Product{}
		m.prices = []dto.Price{}

		return ctx, nil
	})

	// Step definitions
	ctx.Step(`^a merchant has been registered in the system$`, m.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^there are products with different types:$`, m.thereAreProductsWithDifferentTypes)
	ctx.Step(`^the recurring products have prices:$`, m.theRecurringProductsHavePrices)
	ctx.Step(`^I am logged in as a merchant user$`, m.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" And "([^"]*)" permission$`, m.iHaveThePermission)
	ctx.Step(`^I fill out product-based payment link details:$`, m.iFillOutProductBasedPaymentLinkDetails)
	ctx.Step(`^I send a request to create the payment link$`, m.iSendARequestToCreateThePaymentLink)
	ctx.Step(`^I send a request to get the payment link by ID$`, m.iSendARequestToGetThePaymentLinkByID)
	ctx.Step(`^the payment link should be created successfully$`, m.thePaymentLinkShouldBeCreatedSuccessfully)
	ctx.Step(`^the payment link should be retrieved successfully$`, m.thePaymentLinkShouldBeRetrievedSuccessfully)
	ctx.Step(`^the recurring product should have prices with correct details$`,
		m.theRecurringProductShouldHavePricesWithCorrectDetails)
}
