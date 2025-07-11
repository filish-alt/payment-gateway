package customerpaymenttypesummary

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"net/url"
	"testing"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type paymentSummaryTest struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	merchant      dto.Merchant
	user          map[string]any
	acc           string
	currentWindow timeWindow
	currencyID    uuid.UUID
}

type timeWindow struct{ start, end time.Time }

func TestPaymentTypeSummary(t *testing.T) {
	c := &paymentSummaryTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}
	inst, clean := test.Initiate("../../../../")
	c.Instance = inst
	c.Logger = c.Logger.Named("payment-type-summary-test")
	c.pgxSeeder = &test.PgxSeeder{DB: c.Conn}
	c.apiTest.InitializeServer(c.Server)

	c.apiTest.RunTest(t, "payment type summary",
		&src.TestOptions{Paths: []string{"features/payment_type_summary.feature"}},
		c.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := clean(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (c *paymentSummaryTest) aMerchantIsRegisteredInTheSystem(tbl *godog.Table) error {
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

	c.merchant = m

	// Seed ETB currency
	currencyID := uuid.New()
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":     currencyID,
			"name":   "ETB",
			"code":   "ETB",
			"status": constant.StatusActive,
		},
	}); err != nil {
		return err
	}

	c.currencyID = currencyID

	// Seed supported payment methods
	methods := []struct{ code, label string }{
		{string(constant.Telebirr), "Telebirr"},
		{string(constant.EnatBank), "Enat Bank"},
		{string(constant.Zemen), "Zemen"},
		{string(constant.MPesa), "Mpesa"},
		{string(constant.AmharaBank), "Amhara Bank"},
		{string(constant.EtSwitch), "ET Switch"},
		{string(constant.Airtime), "Airtime"},
		{string(constant.CBEMobile), "CBE Mobile"},
	}
	for _, mtd := range methods {
		if err := c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_methods",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                         uuid.New(),
				"name":                       mtd.code,
				"label":                      mtd.label,
				"logo":                       fmt.Sprintf("%s.png", mtd.code),
				"status":                     constant.StatusActive,
				"web_support":                constant.StatusBoolYes,
				"bill_support":               constant.StatusBoolYes,
				"recurring_support":          constant.StatusBoolYes,
				"payout_support":             constant.StatusBoolYes,
				"require_payment_initiation": constant.StatusBoolYes,
			},
		}); err != nil {
			return err
		}
	}

	// Create OPA tenant
	return c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	})
}

func (c *paymentSummaryTest) iAmLoggedInAsAMerchantUser() error {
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

	tok, err := sso.GetAccessTokenFor(ssoID, &c.Platform.SSO)
	if err != nil {
		return err
	}

	c.acc = tok

	return nil
}

func (c *paymentSummaryTest) iHaveThePermission(perm string) error {
	ssoID, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso_id error")
	}

	_, err := c.AssignRole(ssoID, c.merchant.ID.String(), "mod",
		[]permission.Permissions{permission.Permissions(perm)})

	return err
}

func (c *paymentSummaryTest) iHaveTheFollowingSuccessfulPaymentsInTheCurrentWindow(tbl *godog.Table) error {
	now := time.Now().UTC()
	c.currentWindow = timeWindow{now.AddDate(0, -1, 0), now}

	for i := 1; i < len(tbl.Rows); i++ {
		row := tbl.Rows[i]

		amt, err := decimal.NewFromString(row.Cells[2].Value)
		if err != nil {
			return fmt.Errorf("failed to parse amount: %w", err)
		}

		phone := fmt.Sprintf("251%09d", i+100000000)

		if err := c.createSuccessfulPayment(row.Cells[0].Value, row.Cells[1].Value, amt, phone); err != nil {
			return err
		}
	}

	return nil
}

func (c *paymentSummaryTest) createSuccessfulPayment(
	paymentType, methodName string, amount decimal.Decimal, phone string) error {
	// Customer
	custID := uuid.New()
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":           custID,
			"merchant_id":  c.merchant.ID,
			"full_name":    "Test Customer",
			"phone_number": phone,
			"email":        fmt.Sprintf("customer+%s@example.com", phone),
			"status":       constant.StatusActive,
		},
	}); err != nil {
		return err
	}

	// PaymentIntent
	piID := uuid.New()
	created := randomTimeBetween(c.currentWindow.start, c.currentWindow.end)

	pi := map[string]any{
		"id":                     piID,
		"third_party_payment_id": uuid.NewString(),
		"payment_type":           paymentType,
		"amount":                 amount,
		"currency_id":            c.currencyID,
		"callback_url":           c.merchant.CallbackURL,
		"return_url":             c.merchant.ReturnURL,
		"status":                 "SUCCEEDED",
		"split_bill":             "NO",
		"customer_id":            custID,
		"merchant_id":            c.merchant.ID,
		"created_at":             created,
	}
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data:           pi,
	}); err != nil {
		return err
	}

	// Transaction
	var pmID uuid.UUID
	if err := c.Conn.QueryRow(context.Background(),
		"SELECT id FROM payment_methods WHERE name = $1", methodName,
	).Scan(&pmID); err != nil {
		return err
	}

	txn := map[string]any{
		"id":                uuid.New(),
		"provider_trans_id": uuid.NewString(),
		"payment_id":        piID,
		"customer_id":       custID,
		"payment_method":    pmID,
		"trans_time":        time.Now().Format(time.RFC3339),
		"status":            "SUCCEEDED",
		"amount":            amount,
		"created_at":        created,
	}

	return c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "transactions",
		PrimaryKeyName: "id",
		Data:           txn,
	})
}

func randomTimeBetween(start, end time.Time) time.Time {
	var buf [8]byte
	if _, err := rand.Read(buf[:]); err != nil {
		return start.Add(end.Sub(start) / 2)
	}

	r := float64(binary.BigEndian.Uint64(buf[:])) / float64(math.MaxUint64)

	return start.Add(time.Duration(r * float64(end.Sub(start))))
}

func (c *paymentSummaryTest) iRequestPaymentTypeSummaryForMerchant(merchant string) error {
	if merchant == "merchant_id" {
		merchant = c.merchant.ID.String()
	}

	q := url.Values{
		"curr_window_start": {c.currentWindow.start.Format(time.RFC3339)},
		"curr_window_end":   {c.currentWindow.end.Format(time.RFC3339)},
	}
	c.apiTest.Method = http.MethodGet
	c.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/customers/payment-type-summary?%s", merchant, q.Encode())
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *paymentSummaryTest) iRequestPaymentTypeSummaryForMerchantWithoutTheParameter(merchant, param string) error {
	if merchant == "merchant_id" {
		merchant = c.merchant.ID.String()
	}

	q := url.Values{
		"curr_window_start": {c.currentWindow.start.Format(time.RFC3339)},
		"curr_window_end":   {c.currentWindow.end.Format(time.RFC3339)},
	}
	q.Del(param)

	c.apiTest.Method = http.MethodGet
	c.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/customers/payment-type-summary?%s", merchant, q.Encode())
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *paymentSummaryTest) iRequestPaymentTypeSummaryForMerchantWithArbitraryParameters(
	merchant string, tbl *godog.Table) error {
	q := url.Values{}
	for _, row := range tbl.Rows[1:] {
		q.Set(row.Cells[0].Value, row.Cells[1].Value)
	}

	if merchant == "merchant_id" {
		merchant = c.merchant.ID.String()
	}

	c.apiTest.Method = http.MethodGet
	c.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/customers/payment-type-summary?%s", merchant, q.Encode())
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *paymentSummaryTest) theResponseShouldContain(tbl *godog.Table) error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	var wrap struct {
		OK   bool
		Data dto.PaymentTypeSummaryByMerchantResponse
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &wrap); err != nil {
		return err
	}

	row := tbl.Rows[1]

	var expSub, expOne, expBill, expSubPct, expOnePct, expBillPct float64

	if _, err := fmt.Sscanf(row.Cells[0].Value, "%f", &expSub); err != nil {
		return fmt.Errorf("failed to parse subscription total: %w", err)
	}

	if _, err := fmt.Sscanf(row.Cells[1].Value, "%f", &expOne); err != nil {
		return fmt.Errorf("failed to parse onetime total: %w", err)
	}

	if _, err := fmt.Sscanf(row.Cells[2].Value, "%f", &expBill); err != nil {
		return fmt.Errorf("failed to parse biller total: %w", err)
	}

	if _, err := fmt.Sscanf(row.Cells[3].Value, "%f", &expSubPct); err != nil {
		return fmt.Errorf("failed to parse subscription pct: %w", err)
	}

	if _, err := fmt.Sscanf(row.Cells[4].Value, "%f", &expOnePct); err != nil {
		return fmt.Errorf("failed to parse onetime pct: %w", err)
	}

	if _, err := fmt.Sscanf(row.Cells[5].Value, "%f", &expBillPct); err != nil {
		return fmt.Errorf("failed to parse biller pct: %w", err)
	}

	sum := wrap.Data.Summary
	if !sum.SubscriptionTotal.Equal(decimal.NewFromFloat(expSub)) ||
		!sum.OnetimeTotal.Equal(decimal.NewFromFloat(expOne)) ||
		!sum.BillerTotal.Equal(decimal.NewFromFloat(expBill)) ||
		math.Round(sum.SubscriptionPct*100)/100 != expSubPct ||
		math.Round(sum.OnetimePct*100)/100 != expOnePct ||
		math.Round(sum.BillerPct*100)/100 != expBillPct {
		return fmt.Errorf("summary mismatch: got %+v", sum)
	}

	return nil
}

func (c *paymentSummaryTest) thePaymentMethodsBreakdownShouldBe(tbl *godog.Table) error {
	var wrap struct {
		OK   bool
		Data dto.PaymentTypeSummaryByMerchantResponse
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &wrap); err != nil {
		return err
	}

	expected := make(map[string]dto.PaymentMethodSummary)

	for _, row := range tbl.Rows[1:] {
		var exp dto.PaymentMethodSummary

		exp.Name = row.Cells[0].Value
		if _, err := fmt.Sscanf(row.Cells[1].Value, "%d", &exp.Count); err != nil {
			return fmt.Errorf("failed to parse count for payment method '%s': %w", exp.Name, err)
		}

		if _, err := fmt.Sscanf(row.Cells[2].Value, "%f", &exp.Pct); err != nil {
			return fmt.Errorf("failed to parse percentage for payment method '%s': %w", exp.Name, err)
		}

		expected[exp.Name] = exp
	}

	got := wrap.Data.Summary.PaymentMethods
	if len(got) != len(expected) {
		return fmt.Errorf("expected %d methods, got %d", len(expected), len(got))
	}

	for _, act := range got {
		exp, ok := expected[act.Name]
		if !ok {
			return fmt.Errorf("unexpected method %s", act.Name)
		}

		if act.Count != exp.Count || math.Round(act.Pct*100)/100 != exp.Pct {
			return fmt.Errorf("method %s mismatch: got %+v want %+v", act.Name, act, exp)
		}
	}

	return nil
}

func (c *paymentSummaryTest) thePaymentMethodsBreakdownShouldBeEmpty() error {
	var wrap struct {
		OK   bool
		Data dto.PaymentTypeSummaryByMerchantResponse
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &wrap); err != nil {
		return err
	}

	if len(wrap.Data.Summary.PaymentMethods) != 0 {
		return fmt.Errorf("expected 0 methods, got %d", len(wrap.Data.Summary.PaymentMethods))
	}

	return nil
}

func (c *paymentSummaryTest) iHaveNoPaymentsInTheCurrentWindow() error { return nil }
func (c *paymentSummaryTest) iHavePaymentsInTheSystem() error          { return nil }

func (c *paymentSummaryTest) theSystemShouldDisplayError(expectedMsg string) error {
	if c.apiTest.Response.Code < 400 {
		return fmt.Errorf("expected error, got %d", c.apiTest.Response.Code)
	}

	var resp struct {
		Error struct {
			Message string `json:"message"`
		}
	}

	if err := json.Unmarshal(c.apiTest.ResponseBody, &resp); err != nil {
		return err
	}

	if resp.Error.Message != expectedMsg {
		return fmt.Errorf("expected '%s', got '%s'", expectedMsg, resp.Error.Message)
	}

	return nil
}

func (c *paymentSummaryTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		c.apiTest.ResetResponse()
		c.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	ctx.Step(`^A merchant is registered in the system$`, c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, c.iHaveThePermission)
	ctx.Step(`^I have the following successful payments in the current window:$`,
		c.iHaveTheFollowingSuccessfulPaymentsInTheCurrentWindow)
	ctx.Step(`^I request payment type summary for merchant "([^"]*)"$`,
		c.iRequestPaymentTypeSummaryForMerchant)
	ctx.Step(`^the response should contain:$`, c.theResponseShouldContain)
	ctx.Step(`^the payment methods breakdown should be:$`, c.thePaymentMethodsBreakdownShouldBe)
	ctx.Step(`^the payment methods breakdown should be empty$`, c.thePaymentMethodsBreakdownShouldBeEmpty)
	ctx.Step(`^I have no payments in the current window$`, c.iHaveNoPaymentsInTheCurrentWindow)
	ctx.Step(`^I have payments in the system$`, c.iHavePaymentsInTheSystem)
	ctx.Step(`^I request payment type summary for merchant "([^"]*)" without the "([^"]*)" parameter$`,
		c.iRequestPaymentTypeSummaryForMerchantWithoutTheParameter)
	ctx.Step(`^I request payment type summary for merchant "([^"]*)" with arbitrary parameters:$`,
		c.iRequestPaymentTypeSummaryForMerchantWithArbitraryParameters)
	ctx.Step(`^the system should display error "([^"]*)"$`, c.theSystemShouldDisplayError)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := c.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           c.user,
		}); err != nil {
			c.Logger.Error(ctx, "failed to starve users table", zap.Error(err))
		}

		tables := []string{
			"transactions", "payment_intents", "customers", "payment_methods", "currencies", "merchants",
		}
		if cleanErr := c.PersistDB.TruncateTable(ctx, c.Logger, tables); cleanErr != nil {
			c.Logger.Error(ctx, "failed to clean tables", zap.Error(cleanErr))
		}

		return ctx, nil
	})
}
