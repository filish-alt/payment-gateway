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
	"sort"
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

func (c *topSpendingTest) iHaveCustomersWithPaymentHistoryInTheSystem(count int) error {
	return c.createCustomers(count, "", time.Now().AddDate(0, -6, 0), time.Now())
}

func (c *topSpendingTest) iHaveCustomersWithPaymentTypeInTheSystem(count int, paymentType string) error {
	return c.createCustomers(count, paymentType, time.Now().AddDate(0, -6, 0), time.Now())
}

func (c *topSpendingTest) createCustomers(count int, paymentType string, start, end time.Time) error {
	for i := 0; i < count; i++ {
		// Create customer
		var buf [8]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return fmt.Errorf("failed to generate random number: %w", err)
		}

		randNum := binary.BigEndian.Uint64(buf[:]) % 1_000_000_000
		phone := fmt.Sprintf("251%09d", randNum)
		custID := uuid.New()

		if err := c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "customers",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":           custID,
				"merchant_id":  c.merchant.ID,
				"full_name":    fmt.Sprintf("Cust %d", i),
				"phone_number": phone,
				"email":        fmt.Sprintf("cust%d@example.com", i),
				"created_at":   randomTimeBetween(start, end),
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

			// If payment type not specified, alternate between ONETIME and RECURRING
			pt := paymentType
			if pt == "" {
				if i%2 == 0 {
					pt = "ONETIME"
				} else {
					pt = "RECURRING"
				}
			}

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
					"created_at":             randomTimeBetween(start, end),
				},
			}); err != nil {
				return err
			}
		}
	}
	return nil
}

func randomTimeBetween(start, end time.Time) time.Time {
	buf := [8]byte{}
	if _, err := rand.Read(buf[:]); err != nil {
		return start.Add(end.Sub(start) / 2)
	}

	r := float64(binary.BigEndian.Uint64(buf[:])) / float64(math.MaxUint64)
	return start.Add(time.Duration(r * float64(end.Sub(start))))
}

func (c *topSpendingTest) iRequestTopSpendingCustomersForMerchant(merchant string) error {
	return c.iRequestTopSpendingCustomersForMerchantWithParameters(merchant, nil)
}

func (c *topSpendingTest) iRequestTopSpendingCustomersForMerchantWithParameters(
	merchant string, tbl *godog.Table) error {
	if merchant == "merchant_id" {
		merchant = c.merchant.ID.String()
	}

	params := url.Values{}
	var filters []map[string]string

	if tbl != nil {
		// Collect filter parameters into a structured format
		filterMap := make(map[int]map[string]string)

		for _, row := range tbl.Rows[1:] {
			param := row.Cells[0].Value
			value := row.Cells[1].Value

			// Check if it's a filter parameter
			if strings.HasPrefix(param, "filter[") {
				parts := strings.Split(param, "[")
				if len(parts) < 3 {
					return fmt.Errorf("invalid filter parameter format: %s", param)
				}

				// Extract index
				idxStr := strings.TrimSuffix(parts[1], "]")
				idx, err := strconv.Atoi(idxStr)
				if err != nil {
					return fmt.Errorf("invalid filter index: %s", idxStr)
				}

				// Extract field name
				field := strings.TrimSuffix(parts[2], "]")

				// Initialize filter map for this index if needed
				if filterMap[idx] == nil {
					filterMap[idx] = make(map[string]string)
				}

				// Convert to snake_case to match validation expectations
				snakeField := field // strcase.ToSnake(field)

				// Store value
				filterMap[idx][snakeField] = value
			} else {
				// Regular parameter
				params.Set(param, value)
			}
		}

		// Convert to sorted slice of filters
		indices := make([]int, 0, len(filterMap))
		for idx := range filterMap {
			indices = append(indices, idx)
		}
		sort.Ints(indices)

		for _, idx := range indices {
			filters = append(filters, filterMap[idx])
		}
	}

	// Add filters as JSON-encoded parameter if any exist
	if len(filters) > 0 {
		filterJSON, err := json.Marshal(filters)
		if err != nil {
			return fmt.Errorf("failed to marshal filters: %w", err)
		}
		params.Set("filter", string(filterJSON))
	}

	// Build URL with parameters
	url := fmt.Sprintf("/v2/merchants/%s/customers/top-spenders", merchant)
	if paramStr := params.Encode(); paramStr != "" {
		url += "?" + paramStr
	}

	c.apiTest.URL = url
	c.apiTest.Method = http.MethodGet
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()
	return nil
}

func (c *topSpendingTest) theResponseShouldContainCustomers(count int) error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	var wrap struct {
		OK   bool
		Data []dto.GetTopSpendingCustomersRow
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &wrap); err != nil {
		return err
	}

	if len(wrap.Data) != count {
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

	if wrap.MetaData.FilterParams.Page != page {
		return fmt.Errorf("expected page %d, got %d", page, wrap.MetaData.FilterParams.Page)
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
		return fmt.Errorf("failed to parse error response: %v", err)
	}

	if errResp.Error.Message != expectedMsg {
		return fmt.Errorf("expected message '%s', got '%s'", expectedMsg, errResp.Error.Message)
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
	ctx.Step(`^I have (\d+) customers with payment history in the system$`, c.iHaveCustomersWithPaymentHistoryInTheSystem)
	ctx.Step(`^I have (\d+) customers with payment type "([^"]*)" in the system$`, c.iHaveCustomersWithPaymentTypeInTheSystem)
	ctx.Step(`^I request top spending customers for merchant "([^"]*)"$`, c.iRequestTopSpendingCustomersForMerchant)
	ctx.Step(`^I request top spending customers for merchant "([^"]*)" with parameters:$`, c.iRequestTopSpendingCustomersForMerchantWithParameters)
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
