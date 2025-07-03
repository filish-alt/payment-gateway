package customerincomingmetrics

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
	"go.uber.org/zap"
)

type customerMetricsTest struct {
	test.Instance
	apiTest        src.ApiTest
	pgxSeeder      seed.DB
	merchant       dto.Merchant
	merchantKey    map[string]any
	acc            string
	user           map[string]any
	currentWindow  timeWindow
	previousWindow timeWindow
}

type timeWindow struct {
	start time.Time
	end   time.Time
}

func TestCustomerIncomingMetrics(t *testing.T) {
	c := &customerMetricsTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}
	instance, cleanDB := test.Initiate("../../../../")
	c.Instance = instance
	c.Logger = c.Logger.Named("customer-incoming-metrics-test")
	c.pgxSeeder = &test.PgxSeeder{DB: c.Conn}
	c.apiTest.InitializeServer(c.Server)

	c.apiTest.RunTest(t, "customer incoming metrics",
		&src.TestOptions{
			Paths: []string{"features/customer_incoming_metrics.feature"},
		},
		c.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Logf("error cleaning db: %v", err)
				}
			})
		})
}

func (c *customerMetricsTest) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := c.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}
	if err := json.Unmarshal([]byte(body), &m); err != nil {
		return err
	}

	m.ID = uuid.New()
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           m,
	}); err != nil {
		return err
	}
	// seed merchant_key
	webHookSecret := c.Platform.Token.GenerateRandomKey()

	c.merchantKey = map[string]any{
		"id":             uuid.New(),
		"token_id":       uuid.New(),
		"webhook_secret": webHookSecret,
		"merchant_id":    m.ID,
		"status":         constant.StatusActive,
	}
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           c.merchantKey,
	}); err != nil {
		return err
	}

	c.merchant = m

	return c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	})
}

func (c *customerMetricsTest) iAmLoggedInAsAMerchantUser() error {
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

func (c *customerMetricsTest) iHaveThePermission(perm string) error {
	ssoID, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso_id error")
	}

	_, err := c.AssignRole(ssoID, c.merchant.ID.String(), "mod",
		[]permission.Permissions{permission.Permissions(perm)},
	)

	return err
}

func (c *customerMetricsTest) iHaveCustomersCreatedInTheCurrentXDayWindow(count, days int) error {
	now := time.Now().UTC()
	c.currentWindow = timeWindow{
		start: now.Add(-time.Duration(days) * 24 * time.Hour).UTC(),
		end:   now,
	}

	return c.createCustomers(count, c.currentWindow.start, c.currentWindow.end)
}

func (c *customerMetricsTest) iHaveCustomersCreatedInThePreviousXDayWindow(count, days int) error {
	c.previousWindow = timeWindow{
		start: c.currentWindow.start.Add(-time.Duration(days) * 24 * time.Hour).UTC(),
		end:   c.currentWindow.start,
	}

	return c.createCustomers(count, c.previousWindow.start, c.previousWindow.end)
}

func (c *customerMetricsTest) createCustomers(count int, start, end time.Time) error {
	for i := 0; i < count; i++ {
		// Use crypto/rand for secure random number generation
		var buf [8]byte
		if _, err := rand.Read(buf[:]); err != nil {
			return fmt.Errorf("failed to generate random number: %w", err)
		}

		randNum := binary.BigEndian.Uint64(buf[:]) % 1_000_000_000
		phone := fmt.Sprintf("251%09d", randNum)

		cust := map[string]interface{}{
			"id":           uuid.New(),
			"merchant_id":  c.merchant.ID,
			"full_name":    fmt.Sprintf("Customer %d", i),
			"phone_number": phone,
			"email":        fmt.Sprintf("customer%d@example.com", i),
			"created_at":   randomTimeBetween(start, end),
		}
		if err := c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "customers",
			PrimaryKeyName: "id",
			Data:           cust,
		}); err != nil {
			return err
		}
	}

	return nil
}

func randomTimeBetween(start, end time.Time) time.Time {
	if !end.After(start) {
		return start
	}

	// Use crypto/rand for secure random number generation
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return start
	}

	// Convert to float in [0,1)
	randFloat := float64(binary.BigEndian.Uint64(buf[:])) / float64(math.MaxUint64)
	delta := end.Sub(start)

	return start.Add(time.Duration(float64(delta) * randFloat))
}

func (c *customerMetricsTest) iRequestIncomingCustomerMetricsForMerchant(merchantID string) error {
	if merchantID == "merchant_id" {
		merchantID = c.merchant.ID.String()
	}

	interval := int(c.currentWindow.end.Sub(c.currentWindow.start).Hours() / 24)
	params := url.Values{}
	params.Set("interval", fmt.Sprint(interval))
	params.Set("curr_window_start", c.currentWindow.start.Format(time.RFC3339))
	params.Set("curr_window_end", c.currentWindow.end.Format(time.RFC3339))
	params.Set("prev_window_start", c.previousWindow.start.Format(time.RFC3339))
	params.Set("prev_window_end", c.previousWindow.end.Format(time.RFC3339))

	c.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/customers/incoming-metrics?%s", merchantID, params.Encode())
	c.apiTest.Method = http.MethodGet
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *customerMetricsTest) iRequestIncomingCustomerMetricsForMerchantWithInvalidInterval(
	merchantID string, invalidInterval int,
) error {
	if merchantID == "merchant_id" {
		merchantID = c.merchant.ID.String()
	}

	params := url.Values{}
	params.Set("interval", fmt.Sprint(invalidInterval))
	params.Set("curr_window_start", c.currentWindow.start.Format(time.RFC3339))
	params.Set("curr_window_end", c.currentWindow.end.Format(time.RFC3339))
	params.Set("prev_window_start", c.previousWindow.start.Format(time.RFC3339))
	params.Set("prev_window_end", c.previousWindow.end.Format(time.RFC3339))

	c.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/customers/incoming-metrics?%s", merchantID, params.Encode())
	c.apiTest.Method = http.MethodGet
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *customerMetricsTest) iRequestIncomingCustomerMetricsForMerchantWithoutTheParameter(
	merchantID, param string) error {
	if merchantID == "merchant_id" {
		merchantID = c.merchant.ID.String()
	}

	params := url.Values{}
	params.Set("interval", fmt.Sprint(int(c.currentWindow.end.Sub(c.currentWindow.start).Hours()/24)))
	params.Set("curr_window_start", c.currentWindow.start.Format(time.RFC3339))
	params.Set("curr_window_end", c.currentWindow.end.Format(time.RFC3339))
	params.Set("prev_window_start", c.previousWindow.start.Format(time.RFC3339))
	params.Set("prev_window_end", c.previousWindow.end.Format(time.RFC3339))
	params.Del(param)

	c.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/customers/incoming-metrics?%s", merchantID, params.Encode())
	c.apiTest.Method = http.MethodGet
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *customerMetricsTest) iRequestIncomingCustomerMetricsForMerchantWithArbitraryParameters(
	merchantID string, paramsTable *godog.Table) error {
	if merchantID == "merchant_id" {
		merchantID = c.merchant.ID.String()
	}

	params := url.Values{}
	params.Set("interval", fmt.Sprint(int(c.currentWindow.end.Sub(c.currentWindow.start).Hours()/24)))
	params.Set("curr_window_start", c.currentWindow.start.Format(time.RFC3339))
	params.Set("curr_window_end", c.currentWindow.end.Format(time.RFC3339))
	params.Set("prev_window_start", c.previousWindow.start.Format(time.RFC3339))
	params.Set("prev_window_end", c.previousWindow.end.Format(time.RFC3339))

	for i, row := range paramsTable.Rows {
		if i == 0 { // Skip header
			continue
		}

		param := row.Cells[0].Value
		value := row.Cells[1].Value
		params.Set(param, value)
	}

	c.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/customers/incoming-metrics?%s", merchantID, params.Encode())
	c.apiTest.Method = http.MethodGet
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *customerMetricsTest) theResponseShouldContain(data *godog.Table) error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	var wrapper struct {
		OK   bool                           `json:"ok"`
		Data dto.GetIncomingCustomerMetrics `json:"data"`
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &wrapper); err != nil {
		return err
	}

	row := data.Rows[1]

	var exp struct {
		Curr, Prev, Diff int
		Pct              float64
	}

	// Check Sscanf errors
	if _, err := fmt.Sscanf(row.Cells[0].Value, "%d", &exp.Curr); err != nil {
		return fmt.Errorf("failed to parse count_current: %w", err)
	}

	if _, err := fmt.Sscanf(row.Cells[1].Value, "%d", &exp.Prev); err != nil {
		return fmt.Errorf("failed to parse count_previous: %w", err)
	}

	if _, err := fmt.Sscanf(row.Cells[2].Value, "%d", &exp.Diff); err != nil {
		return fmt.Errorf("failed to parse diff: %w", err)
	}

	if _, err := fmt.Sscanf(row.Cells[3].Value, "%f", &exp.Pct); err != nil {
		return fmt.Errorf("failed to parse pct_diff: %w", err)
	}

	act := wrapper.Data
	if int(act.CountCurrent) != exp.Curr ||
		int(act.CountPrevious) != exp.Prev ||
		int(act.Diff) != exp.Diff ||
		fmt.Sprintf("%.2f", act.PctDiff) != fmt.Sprintf("%.2f", exp.Pct) {
		return fmt.Errorf("got %+v, want Curr=%d Prev=%d Diff=%d Pct=%.2f",
			act, exp.Curr, exp.Prev, exp.Diff, exp.Pct)
	}

	return nil
}

func (c *customerMetricsTest) theSystemShouldDisplayError(expectedMsg string) error {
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

func (c *customerMetricsTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		c.apiTest.ResetResponse()
		c.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	ctx.Step(`^A merchant is registered in the system$`, c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, c.iHaveThePermission)
	ctx.Step(`^I have (\d+) customers created in the current (\d+)-day window$`,
		c.iHaveCustomersCreatedInTheCurrentXDayWindow)
	ctx.Step(`^I have (\d+) customers created in the previous (\d+)-day window$`,
		c.iHaveCustomersCreatedInThePreviousXDayWindow)
	ctx.Step(`^I request incoming customer metrics for merchant "([^"]*)"$`,
		c.iRequestIncomingCustomerMetricsForMerchant)
	ctx.Step(`^I request incoming customer metrics for merchant "([^"]*)" with invalid interval (\d+)$`,
		c.iRequestIncomingCustomerMetricsForMerchantWithInvalidInterval)
	ctx.Step(`^I request incoming customer metrics for merchant "([^"]*)" without the "([^"]*)" parameter$`,
		c.iRequestIncomingCustomerMetricsForMerchantWithoutTheParameter)
	ctx.Step(`^I request incoming customer metrics for merchant "([^"]*)" with arbitrary parameters:$`,
		c.iRequestIncomingCustomerMetricsForMerchantWithArbitraryParameters)
	ctx.Step(`^the response should contain:$`, c.theResponseShouldContain)
	ctx.Step(`^the system should display error "([^"]*)"$`, c.theSystemShouldDisplayError)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := c.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           c.user,
		}); err != nil {
			c.Logger.Error(ctx, "failed to starve users table", zap.Error(err))
		}

		if err := c.PersistDB.TruncateTable(ctx, c.Logger, []string{
			"merchant_keys", "branches", "customers", "merchants",
		}); err != nil {
			c.Logger.Error(ctx, "failed to truncate tables", zap.Error(err))
		}

		return ctx, nil
	})
}
