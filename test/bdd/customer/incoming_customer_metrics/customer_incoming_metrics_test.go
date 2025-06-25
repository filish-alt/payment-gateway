package customerincomingmetrics

import (
	"context"
	"encoding/json"
	"fmt"
	"math/rand/v2"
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
	token          string
	branch         dto.Branch
	currency       dto.Currency
	user           map[string]any
	acc            string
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
					t.Error(err)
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

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           m,
	})
	if err != nil {
		return err
	}

	c.merchant = m

	token, tokenID, err := c.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	webHookSecret := c.Platform.Token.GenerateRandomKey()

	c.merchantKey = map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webHookSecret,
		"merchant_id":    m.ID,
		"status":         constant.StatusActive,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           c.merchantKey,
	})

	if err != nil {
		c.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	c.token = token

	// seed branch and currency
	//seed test branch data
	c.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         c.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           c.branch,
	})

	if err != nil {
		c.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}
	//test currency data
	c.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           c.currency,
	})

	if err != nil {
		c.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	return c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	})
}

func (c *customerMetricsTest) iAmLoggedInAsAMerchantUser() error {
	err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           c.user,
	})
	if err != nil {
		return err
	}

	userSSO, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id")
	}

	c.acc, err = sso.GetAccessTokenFor(userSSO, &c.Platform.SSO)
	return err
}

func (c *customerMetricsTest) iHaveThePermission(perm string) error {
	userSSO, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid sso_id")
	}

	_, err := c.AssignRole(userSSO, c.merchant.ID.String(), "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}

func (c *customerMetricsTest) iHaveCustomersCreatedInTheCurrentTimeWindow(count int) error {
	now := time.Now().UTC()
	c.currentWindow = timeWindow{
		start: now.Add(-24 * time.Hour).UTC(),
		end:   now.UTC(),
	}
	return c.createCustomers(count, c.currentWindow.start, c.currentWindow.end)
}

func (c *customerMetricsTest) iHaveCustomersCreatedInThePreviousTimeWindow(count int) error {
	c.previousWindow = timeWindow{
		start: c.currentWindow.start.Add(-24 * time.Hour).UTC(),
		end:   c.currentWindow.start.UTC(),
	}
	return c.createCustomers(count, c.previousWindow.start, c.previousWindow.end)
}

func (c *customerMetricsTest) createCustomers(count int, start, end time.Time) error {
	for i := 0; i < count; i++ {
		// Generate random 9-digit number (251 + 9 digits = 12 digits total)
		phoneNumber := fmt.Sprintf("251%09d", rand.IntN(1_000_000_000))

		cust := map[string]interface{}{
			"id":           uuid.New(),
			"merchant_id":  c.merchant.ID,
			"full_name":    fmt.Sprintf("Customer %d", i),
			"phone_number": phoneNumber,
			"email":        fmt.Sprintf("customer%d@example.com", i),
			"created_at":   randomTimeBetween(start, end),
		}
		err := c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "customers",
			PrimaryKeyName: "id",
			Data:           cust,
		})
		if err != nil {
			return fmt.Errorf("failed to create customer with phone %s: %w", phoneNumber, err)
		}
	}
	return nil
}

func randomTimeBetween(start, end time.Time) time.Time {
	if end.Before(start) {
		return start
	}
	duration := end.Sub(start)
	if duration <= 0 {
		return start
	}
	randomDuration := time.Duration(float64(duration) * rand.Float64())
	return start.Add(randomDuration)
}

func (c *customerMetricsTest) iRequestIncomingCustomerMetricsForMerchantWithTimeLabel(merchantID, timeLabel string) error {
	effectiveID := merchantID
	if merchantID == "merchant_id" {
		effectiveID = c.merchant.ID.String()
	}

	// Properly encode the timeLabel parameter
	c.apiTest.URL = fmt.Sprintf(
		"/v2/merchants/%s/customers/incoming-metrics?time_label=%s",
		effectiveID,
		url.QueryEscape(timeLabel),
	)
	c.apiTest.Method = http.MethodGet
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()
	return nil
}

func (c *customerMetricsTest) theResponseShouldContain(data *godog.Table) error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	body := c.apiTest.ResponseBody
	if len(body) == 0 {
		return fmt.Errorf("empty response body")
	}

	expected := struct {
		CountCurrent  int64   `json:"count_current"`
		CountPrevious int64   `json:"count_previous"`
		Diff          int32   `json:"diff"`
		PctDiff       float64 `json:"pct_diff"`
	}{}
	// Manually parse the godog table
	row := data.Rows[1] // Skip header row
	if len(row.Cells) != 4 {
		return fmt.Errorf("expected 4 columns in data table")
	}

	// Parse each cell value
	fmt.Sscanf(row.Cells[0].Value, "%d", &expected.CountCurrent)
	fmt.Sscanf(row.Cells[1].Value, "%d", &expected.CountPrevious)
	fmt.Sscanf(row.Cells[2].Value, "%d", &expected.Diff)
	fmt.Sscanf(row.Cells[3].Value, "%f", &expected.PctDiff)

	type responseWrapper struct {
		OK   bool                           `json:"ok"`
		Data dto.GetIncomingCustomerMetrics `json:"data"`
	}
	var wrapper responseWrapper
	body = c.apiTest.ResponseBody
	if err := json.Unmarshal(body, &wrapper); err != nil {
		return fmt.Errorf("failed to unmarshal response: %w", err)
	}
	actual := wrapper.Data

	if actual.CountCurrent != expected.CountCurrent {
		return fmt.Errorf("expected count_current %d, got %d", expected.CountCurrent, actual.CountCurrent)
	}
	if actual.CountPrevious != expected.CountPrevious {
		return fmt.Errorf("expected count_previous %d, got %d", expected.CountPrevious, actual.CountPrevious)
	}
	if actual.Diff != expected.Diff {
		return fmt.Errorf("expected diff %d, got %d", expected.Diff, actual.Diff)
	}
	if fmt.Sprintf("%.2f", actual.PctDiff) != fmt.Sprintf("%.2f", expected.PctDiff) {
		return fmt.Errorf("expected pct_diff %.2f, got %.2f", expected.PctDiff, actual.PctDiff)
	}
	return nil
}

func (c *customerMetricsTest) theSystemShouldDisplayError(expectedMsg string) error {
	// Check for non-success status code (400+)
	if c.apiTest.Response.Code < 400 {
		return fmt.Errorf("expected error status code, got %d", c.apiTest.Response.Code)
	}

	var errorResp struct {
		Error struct {
			Message string `json:"message"`
		} `json:"error"`
	}

	body := c.apiTest.ResponseBody
	if err := json.Unmarshal(body, &errorResp); err != nil {
		return fmt.Errorf("failed to unmarshal error response: %w", err)
	}

	if errorResp.Error.Message != expectedMsg {
		return fmt.Errorf("expected error '%s', got '%s'", expectedMsg, errorResp.Error.Message)
	}
	return nil
}

func (c *customerMetricsTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		c.apiTest.ResetResponse()
		c.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})

	ctx.Step(`^A merchant is registered in the system$`, c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, c.iHaveThePermission)
	ctx.Step(`^I have (\d+) customers created in the current time window$`, c.iHaveCustomersCreatedInTheCurrentTimeWindow)
	ctx.Step(`^I have (\d+) customers created in the previous time window$`, c.iHaveCustomersCreatedInThePreviousTimeWindow)
	ctx.Step(`^I request incoming customer metrics for merchant "([^"]*)" with time_label "([^"]*)"$`, c.iRequestIncomingCustomerMetricsForMerchantWithTimeLabel)
	ctx.Step(`^the response should contain:$`, c.theResponseShouldContain)
	ctx.Step(`^the system should display error "([^"]*)"$`, c.theSystemShouldDisplayError)

	ctx.After(func(ctx context.Context, sc *godog.Scenario, scenarioErr error) (context.Context, error) {
		// tables := []string{"merchant_keys", "branches", "customers", "merchants", "users"}
		// for _, table := range tables {
		// 	if cleanErr := c.pgxSeeder.Starve(test.PgxSeederTable{
		// 		TableName: table,
		// 	}); cleanErr != nil {
		// 		c.Logger.Error(ctx, "failed to clean table", zap.String("table", table), zap.Error(cleanErr))
		// 	}
		// }

		// _, truncateErr := c.Conn.Exec(ctx, `
		// 	TRUNCATE TABLE merchant_keys, branches, customers, merchants, users RESTART IDENTITY CASCADE;
		// `)
		// if truncateErr != nil {
		// 	c.Logger.Error(ctx, "failed to truncate tables", zap.Error(truncateErr))
		// }

		if err := c.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           c.user,
		}); err != nil {
			return ctx, err
		}

		err := c.PersistDB.TruncateTable(
			context.Background(),
			c.Logger,
			[]string{
				"merchant_keys",
				"branches",
				"customers",
				"merchants",
				"merchants",
			},
		)
		if err != nil {
			c.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
