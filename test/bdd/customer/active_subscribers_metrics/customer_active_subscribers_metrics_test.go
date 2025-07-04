package customeractivesubscribersmetrics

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
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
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

type activeSubsTest struct {
	test.Instance
	apiTest        src.ApiTest
	pgxSeeder      seed.DB
	merchant       dto.Merchant
	user           map[string]any
	acc            string
	currentWindow  timeWindow
	previousWindow timeWindow
	// branch         dto.Branch
	// product        dto.Product
	prices []dto.Price
	// currencyID     uuid.UUID
	paymentMethodID uuid.UUID
}

type timeWindow struct{ start, end time.Time }

func TestActiveSubscribersMetrics(t *testing.T) {
	c := &activeSubsTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}
	instance, cleanDB := test.Initiate("../../../../")
	c.Instance = instance
	c.Logger = c.Logger.Named("active-subscribers-metrics-test")
	c.pgxSeeder = &test.PgxSeeder{DB: c.Conn}
	c.apiTest.InitializeServer(c.Server)

	c.apiTest.RunTest(t, "active subscribers metrics",
		&src.TestOptions{Paths: []string{"features/active_subscribers_metrics.feature"}},
		c.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (c *activeSubsTest) aMerchantIsRegisteredInTheSystem(tbl *godog.Table) error {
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

	// Create default payment method
	paymentMethodID := uuid.New()

	paymentMethod := map[string]any{
		"id":                         paymentMethodID,
		"label":                      "Default Payment Method",
		"name":                       "default",
		"logo":                       "default.png",
		"status":                     constant.StatusActive,
		"web_support":                constant.StatusBoolYes,
		"bill_support":               constant.StatusBoolYes,
		"recurring_support":          constant.StatusBoolYes,
		"payout_support":             constant.StatusBoolYes,
		"require_payment_initiation": constant.StatusBoolYes,
	}
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data:           paymentMethod,
	}); err != nil {
		return err
	}

	c.paymentMethodID = paymentMethodID

	// Create tenant in OPA
	return c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	})
}

func (c *activeSubsTest) iAmLoggedInAsAMerchantUser() error {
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

func (c *activeSubsTest) iHaveThePermission(perm string) error {
	ssoID, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso_id error")
	}

	_, err := c.AssignRole(ssoID, c.merchant.ID.String(), "mod",
		[]permission.Permissions{permission.Permissions(perm)},
	)

	return err
}

func (c *activeSubsTest) iHaveActiveSubscribersInTheCurrentXDayWindow(count, days int) error {
	now := time.Now().UTC()
	c.currentWindow = timeWindow{now.Add(-time.Duration(days) * 24 * time.Hour), now}

	return c.createActiveSubscribers(count, c.currentWindow.start, c.currentWindow.end)
}

func (c *activeSubsTest) iHaveActiveSubscribersInThePreviousXDayWindow(count, days int) error {
	c.previousWindow = timeWindow{
		start: c.currentWindow.start.Add(-time.Duration(days) * 24 * time.Hour),
		end:   c.currentWindow.start,
	}

	return c.createActiveSubscribers(count, c.previousWindow.start, c.previousWindow.end)
}

func (c *activeSubsTest) createActiveSubscribers(count int, start, end time.Time) error {
	// Create default price if none exists
	if len(c.prices) == 0 {
		if err := c.createDefaultPrice(); err != nil {
			return err
		}
	}

	for i := 0; i < count; i++ {
		// 1) Create active customer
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

		// 2) Use a price from available prices
		priceIdx := i % len(c.prices)
		price := c.prices[priceIdx]

		// 3) Create active subscription
		subID := uuid.New()
		if err := c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_subscriptions",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                   subID,
				"customer_id":          custID,
				"price_id":             price.ID,
				"status":               constant.StatusActive,
				"cancel_at_period_end": "NO",
				"current_period_start": start,
				"current_period_end":   end,
				"third_party_id":       uuid.NewString(),
				"call_back_url":        c.merchant.CallbackURL,
				"return_url":           c.merchant.ReturnURL,
				"created_at":           randomTimeBetween(start, end),
			},
		}); err != nil {
			return err
		}

		// 4) Create active payment method
		pmID := uuid.New()
		if err := c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_subscription_payment_methods",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                   pmID,
				"user_subscription_id": subID,
				"payment_method_id":    c.paymentMethodID, // Use stored ID
				"status":               constant.StatusActive,
			},
		}); err != nil {
			return err
		}

		// 5) Create active mandate
		mandateID := uuid.New()
		if err := c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_mandate",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                          mandateID,
				"payment_method_id":           pmID,
				"status":                      constant.StatusActive,
				"payment_provider_mandate_id": uuid.NewString(),
				"created_at":                  time.Now(),
				"updated_at":                  time.Now(),
			},
		}); err != nil {
			return err
		}
	}

	return nil
}

func (c *activeSubsTest) createDefaultPrice() error {
	// Create default branch
	branchID := uuid.New()

	branch := map[string]any{
		"id":                   branchID,
		"merchant_id":          c.merchant.ID,
		"merchant_branch_code": "HQ0123",
		"name":                 "HQ",
		"email":                "hq@example.com",
		"phone":                "0988888888",
		"address":              "123 Main St",
		"website":              "www.example.com",
		"is_default":           constant.StatusBoolYes,
		"status":               constant.StatusActive,
	}
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           branch,
	}); err != nil {
		return err
	}

	// Create default product
	productID := uuid.New()

	product := map[string]any{
		"id":          productID,
		"name":        "Default Product",
		"branch_id":   branchID,
		"merchant_id": c.merchant.ID,
		"description": "Default product for testing",
		"status":      constant.StatusActive,
	}
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data:           product,
	}); err != nil {
		return err
	}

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

	// Create default price
	priceID := uuid.New()

	price := dto.Price{
		ID:             priceID,
		Name:           "Default Price",
		Description:    "Default price for testing",
		Amount:         decimal.NewFromInt(100),
		ProductID:      productID,
		CurrencyID:     currencyID,
		Expiration:     time.Now().AddDate(1, 0, 0),
		Frequency:      "MONTH",
		RecurringCycle: 1,
		Status:         constant.StatusActive,
	}
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "prices",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                       price.ID,
			"name":                     price.Name,
			"product_id":               price.ProductID,
			"currency_id":              price.CurrencyID,
			"description":              price.Description,
			"amount":                   price.Amount,
			"expiration":               price.Expiration,
			"frequency":                price.Frequency,
			"recurring_cycle":          price.RecurringCycle,
			"frequency_interval":       1,
			"grace_period":             "1 day 2 hour",
			"immediate_cancel_require": "YES",
			"status":                   price.Status,
		},
	}); err != nil {
		return err
	}

	// Add to prices
	c.prices = append(c.prices, price)

	return nil
}

func randomTimeBetween(start, end time.Time) time.Time {
	buf := [8]byte{}
	if _, err := rand.Read(buf[:]); err != nil {
		// Handle error by returning a deterministic time
		return start.Add(end.Sub(start) / 2)
	}

	r := float64(binary.BigEndian.Uint64(buf[:])) / float64(math.MaxUint64)

	return start.Add(time.Duration(r * float64(end.Sub(start))))
}

func (c *activeSubsTest) iRequestActiveSubscribersMetricsForMerchant(mer string) error {
	if mer == "merchant_id" {
		mer = c.merchant.ID.String()
	}

	q := c.buildParams()
	c.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/customers/active-subscribers-metrics?%s", mer, q.Encode())
	c.apiTest.Method = http.MethodGet
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *activeSubsTest) buildParams() url.Values {
	intv := int(c.currentWindow.end.Sub(c.currentWindow.start).Hours() / 24)

	return url.Values{
		"interval":          {fmt.Sprint(intv)},
		"curr_window_start": {c.currentWindow.start.Format(time.RFC3339)},
		"curr_window_end":   {c.currentWindow.end.Format(time.RFC3339)},
		"prev_window_start": {c.previousWindow.start.Format(time.RFC3339)},
		"prev_window_end":   {c.previousWindow.end.Format(time.RFC3339)},
	}
}

func (c *activeSubsTest) theResponseShouldContain(tbl *godog.Table) error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	var wrap struct {
		OK   bool
		Data dto.GetActiveSubscribersMetricsResponse
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &wrap); err != nil {
		return err
	}

	row := tbl.Rows[1]

	var exp struct {
		C, P, D int
		Pct     float64
	}

	// Check for parsing errors
	if _, err := fmt.Sscanf(row.Cells[0].Value, "%d", &exp.C); err != nil {
		return fmt.Errorf("failed to parse count_current: %w", err)
	}

	if _, err := fmt.Sscanf(row.Cells[1].Value, "%d", &exp.P); err != nil {
		return fmt.Errorf("failed to parse count_previous: %w", err)
	}

	if _, err := fmt.Sscanf(row.Cells[2].Value, "%d", &exp.D); err != nil {
		return fmt.Errorf("failed to parse diff: %w", err)
	}

	if _, err := fmt.Sscanf(row.Cells[3].Value, "%f", &exp.Pct); err != nil {
		return fmt.Errorf("failed to parse pct_diff: %w", err)
	}

	act := wrap.Data
	actualPct := math.Round(act.PctDiff*100) / 100
	expectedPct := math.Round(exp.Pct*100) / 100

	if int(act.CountCurrent) != exp.C ||
		int(act.CountPrevious) != exp.P ||
		int(act.Diff) != exp.D ||
		actualPct != expectedPct {
		return fmt.Errorf("got count_current=%d, count_previous=%d, diff=%d, pct_diff=%.2f; want %d, %d, %d, %.2f",
			act.CountCurrent, act.CountPrevious, act.Diff, actualPct,
			exp.C, exp.P, exp.D, expectedPct)
	}

	return nil
}

func (c *activeSubsTest) iRequestActiveSubscribersMetricsForMerchantWithoutTheParameter(merchant, param string) error {
	if merchant == "merchant_id" {
		merchant = c.merchant.ID.String()
	}

	q := c.buildParams()
	q.Del(param)
	c.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/customers/active-subscribers-metrics?%s", merchant, q.Encode())
	c.apiTest.Method = http.MethodGet
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *activeSubsTest) iRequestActiveSubscribersMetricsForMerchantWithArbitraryParameters(
	merchant string, tbl *godog.Table) error {
	// Start with default valid parameters
	params := c.buildParams()

	// Override with arbitrary parameters from table
	for _, row := range tbl.Rows[1:] {
		param := row.Cells[0].Value
		value := row.Cells[1].Value
		params.Set(param, value)
	}

	if merchant == "merchant_id" {
		merchant = c.merchant.ID.String()
	}

	c.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/customers/active-subscribers-metrics?%s", merchant, params.Encode())
	c.apiTest.Method = http.MethodGet
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *activeSubsTest) theSystemShouldDisplayError(expectedMsg string) error {
	if c.apiTest.Response.Code < 400 {
		return fmt.Errorf("expected error status, got %d", c.apiTest.Response.Code)
	}

	// Parse error response structure
	var errResp struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &errResp); err != nil {
		return fmt.Errorf("failed to parse error response: %v", err)
	}

	// Check if the message exactly matches the expected text
	if errResp.Error.Message == expectedMsg {
		return nil
	}

	return fmt.Errorf("expected message to be '%s', got '%s'",
		expectedMsg, errResp.Error.Message)
}

func (c *activeSubsTest) theSystemShouldRespondWithStatus(status int) error {
	if c.apiTest.Response.Code != status {
		return fmt.Errorf("expected status %d but got %d", status, c.apiTest.Response.Code)
	}

	return nil
}

func (c *activeSubsTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		// Reset state before each scenario
		c.apiTest.ResetResponse()
		c.apiTest.SetHeader("Content-Type", "application/json")
		c.prices = []dto.Price{} // Reset prices

		return ctx, nil
	})

	ctx.Step(`^A merchant is registered in the system$`, c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, c.iHaveThePermission)
	ctx.Step(`^I have (\d+) active subscribers in the current (\d+)-day window$`,
		c.iHaveActiveSubscribersInTheCurrentXDayWindow)
	ctx.Step(`^I have (\d+) active subscribers in the previous (\d+)-day window$`,
		c.iHaveActiveSubscribersInThePreviousXDayWindow)
	ctx.Step(`^I request active subscribers metrics for merchant "([^"]*)"$`,
		c.iRequestActiveSubscribersMetricsForMerchant)
	ctx.Step(`^the response should contain:$`, c.theResponseShouldContain)

	ctx.Step(`^I request active subscribers metrics for merchant "([^"]*)" without the "([^"]*)" parameter$`,
		c.iRequestActiveSubscribersMetricsForMerchantWithoutTheParameter)
	ctx.Step(`^I request active subscribers metrics for merchant "([^"]*)" with arbitrary parameters:$`,
		c.iRequestActiveSubscribersMetricsForMerchantWithArbitraryParameters)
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
		// Clean up test data after each scenario
		tables := []string{
			"user_mandate",
			"user_subscription_payment_methods",
			"payment_methods",
			"user_subscriptions",
			"prices",
			"products",
			"branches",
			"customers",
			"merchant_keys",
			"merchants",
			"currencies",
		}
		if cleanErr := c.PersistDB.TruncateTable(ctx, c.Logger, tables); cleanErr != nil {
			c.Logger.Error(ctx, "failed to clean tables", zap.Error(cleanErr))
		}

		return ctx, nil
	})
}
