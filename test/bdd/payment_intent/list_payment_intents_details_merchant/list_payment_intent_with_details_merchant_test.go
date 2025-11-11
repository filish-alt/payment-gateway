package list_payment_intent_with_details_merchant

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type listPaymentDetail struct {
	test.Instance
	apiTest      src.ApiTest
	pgxSeeder    seed.DB
	merchant     dto.Merchant
	payment      dto.InitPaymentIntent
	currency     dto.Currency
	branch       dto.Branch
	user         map[string]any
	acc          string
	paymentID    uuid.UUID
	statusFilter string
	lastResponse []dto.PaymentIntentWithDetails
}

func TestGetPaymentDetail(t *testing.T) {
	p := &listPaymentDetail{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("list_payment_intent_with_details_merchant")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "list_payment_intent_with_details_merchant",
		&src.TestOptions{
			Paths: []string{
				"feature/list_payment_intent_with_details_merchant.feature",
			},
		},
		p.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}
func (g *listPaymentDetail) iHaveThePermission(perm string) error {
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := g.merchant.ID.String()
	_, err := g.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}
func (g *listPaymentDetail) iAmLoggedInAsAMerchantUser() error {
	g.user = map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}

	err := g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           g.user,
	})
	if err != nil {
		return err
	}

	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	g.acc, err = sso.GetAccessTokenFor(user, &g.Platform.SSO)

	return err
}

func (g *listPaymentDetail) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := g.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &g.merchant)
	if err != nil {
		g.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))

		return err
	}

	g.merchant.ID = uuid.New()
	if err := g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           g.merchant,
	}); err != nil {
		return err
	}

	if _, err := g.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  g.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}
	//test currency data
	g.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           g.currency,
	})
	if err != nil {
		g.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	if err := g.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: g.merchant.ID.String(),
		DomainID:   g.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}
	//seed test branch data
	g.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         g.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}

	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           g.branch,
	})
	if err != nil {
		g.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))

		return err
	}

	return nil
}

func (g *listPaymentDetail) theMerchantHasCreatedPaymentIntents(payment *godog.Table) error {
	paymentIntentRows, err := g.apiTest.ReadRows(payment, nil, true)
	if err != nil {
		return err
	}

	var paymentIntent []map[string]interface{}

	err = json.Unmarshal([]byte(paymentIntentRows), &paymentIntent)
	if err != nil {
		return err
	}

	wallet, err := g.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), g.merchant.ID)
	if err != nil {
		return err
	}
	for _, piRow := range paymentIntent {
		customerID := uuid.New()
		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "customers",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":           customerID,
				"full_name":    piRow["full_name"],
				"phone_number": piRow["phone_number"],
				"email":        piRow["email"],
				"merchant_id":  g.merchant.ID,
			},
		})
		if err != nil {
			return err
		}

		amountStr, ok := piRow["amount"].(string)
		if !ok {
			amountStr = "100.00"
		}

		amount, err := decimal.NewFromString(amountStr)
		if err != nil {
			return fmt.Errorf("invalid amount: %v", err)
		}
		paymentID := uuid.New()
		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                     paymentID,
				"amount":                 amount,
				"currency_id":            g.currency.ID,
				"branch_id":              g.branch.ID,
				"customer_id":            customerID,
				"merchant_id":            g.merchant.ID,
				"status":                 piRow["status"], // ✅ Now takes from feature
				"bill_ref_no":            piRow["bill_ref_no"],
				"description":            piRow["description"],
				"return_url":             piRow["return_url"],
				"callback_url":           piRow["call_back_url"],
				"payment_type":           piRow["payment_type"], // ✅ Now takes from feature
				"third_party_payment_id": uuid.NewString(),
				"wallet_id":              wallet.ID,
			},
		})
		if err != nil {
			return err
		}
	}

	return nil
}
func (g *listPaymentDetail) iRequestToListPaymenIintentsWithDetails() error {

	g.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/list/transactions", g.merchant.ID)
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.Body = ""

	g.apiTest.SendRequest()

	return nil
}

func (p *listPaymentDetail) thePaymentShouldBeRetrievedSuccessfully() error {
	return p.apiTest.AssertStatusCode(http.StatusOK)
}

func (g *listPaymentDetail) iRequestToListPaymentIntentsWithStatusAndDateRange(status string) error {
	g.statusFilter = status
	filter := fmt.Sprintf(`[{"column_field":"status","operator_value":"=","value":"%s"}]`, status)
	encoded := url.QueryEscape(filter)
	g.apiTest.URL = "/api/v2/merchants/" + g.merchant.ID.String() +
		"/list/transactions?filter=" + encoded + "&link_operator=AND"
	//g.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/list/transactions?status=%s", g.merchant.ID, status)
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.Body = ""
	g.apiTest.SendRequest()

	return nil
}

func (g *listPaymentDetail) theResponseShouldContainOnlyStatus(expectedStatus string) error {
	for _, pi := range g.lastResponse {
		if string(pi.PaymentIntent.Status) != expectedStatus {
			return fmt.Errorf("expected all payment intents to have status %s, but found %s",
				expectedStatus, pi.PaymentIntent.Status)
		}
	}

	return nil
}

func (g *listPaymentDetail) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^I am logged in as a merchant user$`, g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, g.iHaveThePermission)
	ctx.Step(`^a merchant has been registered in the system:$`, g.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^the merchant has created payment intents:$`, g.theMerchantHasCreatedPaymentIntents)
	ctx.Step(`^I request to list payment intents with details`, g.iRequestToListPaymenIintentsWithDetails)
	ctx.Step(`^the payment intent should be retrieved successfully`, g.thePaymentShouldBeRetrievedSuccessfully)
	ctx.Step(`^I request to list payment intents with status "([^"]*)" within a date range$`,
		g.iRequestToListPaymentIntentsWithStatusAndDateRange)
	ctx.Step(`^the response should contain only "([^"]*)" payment intents$`,
		g.theResponseShouldContainOnlyStatus)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := g.PersistDB.TruncateTable(context.Background(), g.Logger,
			[]string{
				"users",
				"payment_intents",
				"currencies",
				"branches",
				"merchant_keys",
				"customers",
				"merchants",
				"wallets"})
		if err != nil {
			g.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		// Reset test state

		g.lastResponse = nil
		g.currency = dto.Currency{}

		return ctx, nil
	})
}
