package topcustomers

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"strconv"
	"strings"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type topSpendingTest struct {
	test.Instance
	apiTest    src.ApiTest
	pgxSeeder  seed.DB
	merchant   dto.Merchant
	user       map[string]any
	acc        string
	customers  []dto.Customer
	currencyID uuid.UUID
}

func TestTopSpendingCustomers(t *testing.T) {
	c := &topSpendingTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}
	instance, cleanDB := test.Initiate("../../../../")
	c.Instance = instance
	c.Logger = c.Logger.Named("top-spending-customers-test")
	c.pgxSeeder = &test.PgxSeeder{DB: c.Conn}
	c.apiTest.InitializeServer(c.Server)

	c.apiTest.RunTest(t, "top spending customers",
		&src.TestOptions{Paths: []string{"features/top_spending_customers.feature"}},
		c.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (c *topSpendingTest) aMerchantIsRegisteredInTheSystem(tbl *godog.Table) error {
	body, err := c.apiTest.ReadRow(tbl, nil, true)
	if err != nil {
		return err
	}

	var m dto.Merchant
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		return err
	}

	m.ID = uuid.New()
	m.Status = constant.StatusActive

	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           m,
	}); err != nil {
		return err
	}

	// Create active merchant key
	mk := map[string]any{
		"id":             uuid.New(),
		"token_id":       uuid.New(),
		"webhook_secret": c.Platform.Token.GenerateRandomKey(),
		"merchant_id":    m.ID,
		"status":         constant.StatusActive,
	}
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           mk,
	}); err != nil {
		return err
	}

	c.merchant = m

	// Create default currency
	currencyID := uuid.New()

	currency := map[string]any{
		"id":     currencyID,
		"name":   "ETB",
		"code":   "ETB",
		"status": constant.StatusActive,
	}
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           currency,
	}); err != nil {
		return err
	}

	c.currencyID = currencyID
	c.Logger.Info(context.Background(), "Created currency", zap.String("id", currencyID.String()), zap.String("code", "ETB"))

	// Create tenant in OPA
	return c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	})
}

func (c *topSpendingTest) iAmLoggedInAsAMerchantUser() error {
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           c.user,
	}); err != nil {
		return err
	}

	ssoID, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso_id error")
	}

	token, err := sso.GetAccessTokenFor(ssoID, &c.Platform.SSO)
	if err != nil {
		return err
	}

	c.acc = token

	return nil
}

func (c *topSpendingTest) iHaveThePermission(perm string) error {
	ssoID, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso_id error")
	}

	_, err := c.AssignRole(ssoID, c.merchant.ID.String(), "mod",
		[]permission.Permissions{permission.Permissions(perm)},
	)

	return err
}

func (c *topSpendingTest) iCreateCustomersInTheTimeWindowTo(startStr, endStr string, tbl *godog.Table) error {
	start, err := time.Parse(time.RFC3339, startStr)
	if err != nil {
		return fmt.Errorf("invalid start time: %w", err)
	}

	end, err := time.Parse(time.RFC3339, endStr)
	if err != nil {
		return fmt.Errorf("invalid end time: %w", err)
	}

	c.Logger.Info(context.Background(), "Creating customers in time window",
		zap.String("start", start.Format(time.RFC3339)),
		zap.String("end", end.Format(time.RFC3339)))

	for _, row := range tbl.Rows[1:] {
		count, err := strconv.Atoi(row.Cells[0].Value)
		if err != nil {
			return fmt.Errorf("invalid count: %w", err)
		}

		paymentType := row.Cells[1].Value

		c.Logger.Info(context.Background(), "Creating customer group",
			zap.Int("count", count),
			zap.String("payment_type", paymentType))

		if err := c.createCustomers(count, paymentType, start, end); err != nil {
			return err
		}
	}

	return nil
}

func (c *topSpendingTest) createCustomers(count int, paymentType string, start, end time.Time) error {
	// Convert to UTC
	start = start.UTC()
	end = end.UTC()
	for i := 0; i < count; i++ {
		// Create customer
		var buf [8]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return fmt.Errorf("failed to generate random number: %w", err)
		}

		randNum := binary.BigEndian.Uint64(buf[:]) % 1_000_000_000
		phone := fmt.Sprintf("251%09d", randNum)
		custID := uuid.New()

		custCreatedAt := randomTimeBetween(start, end).UTC()
		if err := c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "customers",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":           custID,
				"merchant_id":  c.merchant.ID,
				"full_name":    fmt.Sprintf("Cust %d", i),
				"phone_number": phone,
				"email":        fmt.Sprintf("cust%d@example.com", i),
				"created_at":   custCreatedAt,
				"status":       constant.StatusActive,
			},
		}); err != nil {
			return err
		}

		customer := dto.Customer{
			ID:          custID,
			MerchantID:  c.merchant.ID,
			FullName:    fmt.Sprintf("Cust %d", i),
			PhoneNumber: phone,
			Email:       fmt.Sprintf("cust%d@example.com", i),
			Status:      constant.StatusActive,
		}
		c.customers = append(c.customers, customer)

		// Create payment intents
		numPayments := 1 + i%5 // 1-5 payments per customer
		totalAmount := decimal.Zero

		for j := 0; j < numPayments; j++ {
			amount := decimal.NewFromFloat(100.0 + float64(i)*10 + float64(j)*5)
			totalAmount = totalAmount.Add(amount)

			pt := paymentType
			if pt == "" {
				if i%2 == 0 {
					pt = "ONETIME"
				} else {
					pt = "RECURRING"
				}
			}

			// Ensure payment intent is created within the time window
			createdAt := randomTimeBetween(start, end.Add(-time.Second)).UTC()

			if err := c.pgxSeeder.Feed(test.PgxSeederTable{
				TableName:      "payment_intents",
				PrimaryKeyName: "id",
				Data: map[string]any{
					"id":                     uuid.New(),
					"third_party_payment_id": uuid.New().String(),
					"payment_type":           pt,
					"amount":                 amount,
					"currency_id":            c.currencyID,
					"callback_url":           c.merchant.CallbackURL,
					"return_url":             c.merchant.ReturnURL,
					"status":                 "SUCCEEDED",
					"customer_id":            custID,
					"merchant_id":            c.merchant.ID,
					"created_at":             createdAt,
				},
			}); err != nil {
				return err
			}
			c.Logger.Debug(context.Background(), "Created payment intent",
				zap.String("customer_id", custID.String()),
				zap.String("payment_type", pt),
				zap.Float64("amount", amount.InexactFloat64()),
				zap.String("created_at", createdAt.Format(time.RFC3339)))
		}
	}

	return nil
}

func randomTimeBetween(start, end time.Time) time.Time {
	if start.After(end) {
		return start.UTC()
	}

	diff := end.Sub(start)
	if diff == 0 {
		return start.UTC()
	}

	// Generate random nanosecond offset
	buf := [8]byte{}
	if _, err := rand.Read(buf[:]); err != nil {
		return start.UTC().Add(diff / 2)
	}

	r := float64(binary.BigEndian.Uint64(buf[:])) / float64(math.MaxUint64)
	return start.UTC().Add(time.Duration(r * float64(diff)))
}

func (c *topSpendingTest) iRequestTopSpendingCustomersForMerchantWithTimeWindowTo(merchant, startStr, endStr string) error {
	return c.iRequestTopSpendingCustomersForMerchantWithParameters(merchant, startStr, endStr, nil)
}

func (c *topSpendingTest) iRequestTopSpendingCustomersForMerchantWithParameters(
	merchant, startStr, endStr string, tbl *godog.Table) error {
	if merchant == "merchant_id" {
		merchant = c.merchant.ID.String()
	}

	params := url.Values{}

	// Set time window parameters if provided
	if startStr != "" && endStr != "" {
		startTime, err := time.Parse(time.RFC3339, startStr)
		if err != nil {
			return fmt.Errorf("invalid start time: %w", err)
		}

		endTime, err := time.Parse(time.RFC3339, endStr)
		if err != nil {
			return fmt.Errorf("invalid end time: %w", err)
		}

		// Add 1 second to make end time inclusive
		endTime = endTime.Add(time.Second)

		params.Set("start_time", startTime.UTC().Format(time.RFC3339))
		params.Set("end_time", endTime.UTC().Format(time.RFC3339))
	}

	// Add other parameters from table
	if tbl != nil {
		for _, row := range tbl.Rows[1:] {
			param := row.Cells[0].Value
			value := row.Cells[1].Value
			params.Set(param, value)
		}
	}

	// Build URL with parameters
	url := fmt.Sprintf("/v2/merchants/%s/customers/top-spenders", merchant)
	if paramStr := params.Encode(); paramStr != "" {
		url += "?" + paramStr
	}

	c.Logger.Info(context.Background(), "Sending request", zap.String("url", url))
	c.apiTest.URL = url
	c.apiTest.Method = http.MethodGet
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *topSpendingTest) theResponseShouldContainCustomers(count int) error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		c.Logger.Error(context.Background(), "Unexpected status code",
			zap.Int("expected", http.StatusOK),
			zap.Int("actual", c.apiTest.Response.Code),
			zap.String("response", string(c.apiTest.ResponseBody)))
		return err
	}

	var wrap struct {
		OK   bool
		Data []dto.GetTopSpendingCustomersRow
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &wrap); err != nil {
		c.Logger.Error(context.Background(), "Failed to parse response", zap.Error(err))
		return err
	}

	if len(wrap.Data) != count {
		c.Logger.Error(context.Background(), "Unexpected customer count",
			zap.Int("expected", count),
			zap.Int("actual", len(wrap.Data)),
			zap.String("response", string(c.apiTest.ResponseBody)))
		return fmt.Errorf("expected %d customers, got %d", count, len(wrap.Data))
	}

	return nil
}

func (c *topSpendingTest) theCustomersShouldBeOrderedByTotalSpendingDescending() error {
	var wrap struct {
		OK   bool
		Data []dto.GetTopSpendingCustomersRow
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &wrap); err != nil {
		return err
	}

	prev := decimal.NewFromInt(math.MaxInt64)
	for _, cust := range wrap.Data {
		if cust.TotalSpending.GreaterThan(prev) {
			c.Logger.Error(context.Background(), "Customers not ordered correctly",
				zap.Float64("previous", prev.InexactFloat64()),
				zap.Float64("current", cust.TotalSpending.InexactFloat64()))
			return fmt.Errorf("customers not ordered by total_spending descending")
		}

		prev = cust.TotalSpending
	}

	return nil
}

func (c *topSpendingTest) theResponseMetadataShouldHaveTotal(total int) error {
	var wrap struct {
		MetaData *response.MetaData `json:"meta_data"`
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &wrap); err != nil {
		return err
	}

	if wrap.MetaData == nil {
		return fmt.Errorf("metadata is nil")
	}

	if wrap.MetaData.Total != total {
		return fmt.Errorf("expected total %d, got %d", total, wrap.MetaData.Total)
	}

	return nil
}

func (c *topSpendingTest) theResponseMetadataShouldHaveCurrentPage(page int) error {
	var wrap struct {
		MetaData *response.MetaData `json:"meta_data"`
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &wrap); err != nil {
		return err
	}

	if wrap.MetaData == nil {
		return fmt.Errorf("metadata is nil")
	}

	if wrap.MetaData.Page != page {
		return fmt.Errorf("expected page %d, got %d", page, wrap.MetaData.Page)
	}

	return nil
}

func (c *topSpendingTest) theSystemShouldDisplayError(expectedMsg string) error {
	if c.apiTest.Response.Code < 400 {
		return fmt.Errorf("expected error status, got %d", c.apiTest.Response.Code)
	}

	var errResp struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &errResp); err != nil {
		c.Logger.Error(context.Background(), "Failed to parse error response",
			zap.Error(err),
			zap.String("body", string(c.apiTest.ResponseBody)))
		return fmt.Errorf("failed to parse error response: %v", err)
	}

	if !strings.Contains(errResp.Error.Message, expectedMsg) {
		return fmt.Errorf("expected message containing '%s', got '%s'", expectedMsg, errResp.Error.Message)
	}

	return nil
}

func (c *topSpendingTest) theSystemShouldRespondWithStatus(status int) error {
	if c.apiTest.Response.Code != status {
		return fmt.Errorf("expected status %d but got %d", status, c.apiTest.Response.Code)
	}

	return nil
}

func (c *topSpendingTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		c.apiTest.ResetResponse()
		c.apiTest.SetHeader("Content-Type", "application/json")
		c.customers = []dto.Customer{}
		return ctx, nil
	})

	ctx.Step(`^A merchant is registered in the system$`, c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, c.iHaveThePermission)
	ctx.Step(`^I create customers in the time window "([^"]*)" to "([^"]*)"$`, c.iCreateCustomersInTheTimeWindowTo)
	ctx.Step(`^I request top spending customers for merchant "([^"]*)" with time window "([^"]*)" to "([^"]*)"$`, c.iRequestTopSpendingCustomersForMerchantWithTimeWindowTo)
	ctx.Step(`^I request top spending customers for merchant "([^"]*)" with time window "([^"]*)" to "([^"]*)" and parameters:$`, c.iRequestTopSpendingCustomersForMerchantWithParameters)
	ctx.Step(`^I request top spending customers for merchant "([^"]*)" with parameters:$`, func(merchant string, tbl *godog.Table) error {
		return c.iRequestTopSpendingCustomersForMerchantWithParameters(merchant, "", "", tbl)
	})
	ctx.Step(`^the response should contain (\d+) customers$`, c.theResponseShouldContainCustomers)
	ctx.Step(`^the customers should be ordered by total_spending descending$`, c.theCustomersShouldBeOrderedByTotalSpendingDescending)
	ctx.Step(`^the response metadata should have total (\d+)$`, c.theResponseMetadataShouldHaveTotal)
	ctx.Step(`^the response metadata should have current page (\d+)$`, c.theResponseMetadataShouldHaveCurrentPage)
	ctx.Step(`^the system should display error "([^"]*)"$`, c.theSystemShouldDisplayError)
	ctx.Step(`^the system should respond with status (\d+)$`, c.theSystemShouldRespondWithStatus)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := c.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           c.user,
		}); err != nil {
			c.Logger.Error(ctx, "failed to starve users table", zap.Error(err))
		}

		tables := []string{
			"payment_intents",
			"customers",
			"merchant_keys",
			"merchants",
			"currencies",
		}
		if cleanErr := c.PersistDB.TruncateTable(ctx, c.Logger, tables); cleanErr != nil {
			c.Logger.Error(ctx, "failed to clean tables", zap.Error(cleanErr))
		}

		c.customers = []dto.Customer{}

		return ctx, nil
	})
}
