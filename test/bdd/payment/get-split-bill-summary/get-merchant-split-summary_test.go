package getmerchantsplitsummary

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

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
	"go.uber.org/zap"
)

type getSplitBillSummary struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	merchant  dto.Merchant
	payment   []dto.PaymentIntent
	currency  dto.Currency
	branch    dto.Branch
	user      map[string]any
	acc       string
}

func TestGetSplitSummary(t *testing.T) {
	p := &getSplitBillSummary{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("get-merchant-split summary-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "get-merchant-split-summary",
		&src.TestOptions{
			Paths: []string{
				"feature/get-merchant-split-summary.feature",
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
func (g *getSplitBillSummary) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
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
		g.Instance.Logger.Named("Get Transaction Test").Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}

	return nil

}
func (g *getSplitBillSummary) theMerchantHasPaymentWithTheFollowingDetails(payment *godog.Table) error {
	body, err := g.apiTest.ReadRows(payment, []src.Type{
		{
			Column: "amount",
			Kind:   src.Any,
		},
		{
			Column: "currency",
			Kind:   src.Any,
		},
		{
			Column: "status",
			Kind:   src.Any,
		},
		{
			Column: "created_at",
			Kind:   src.Any,
		},
		{
			WithName: "customer",
			Columns: []string{
				"full_name",
				"phone_number",
				"email"},
			Kind: src.Object,
		},
		{
			WithName: "currency",
			Columns: []string{
				"Name",
				"Code",
				"Status"},
			Kind: src.Object,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &g.payment)
	if err != nil {
		return err
	}
	for idx, p := range g.payment {
		customerID := uuid.New()
		paymentIntentID := uuid.New()
		splitRuleID := uuid.New()
		partnerMerchantID := uuid.New()
		subMerchantID := uuid.New()
		tinNumber := fmt.Sprintf("TIN-%d", idx+1)

		err := g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "customers",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":           customerID,
				"full_name":    p.Customer.FullName,
				"phone_number": p.Customer.PhoneNumber,
				"email":        p.Customer.Email,
				"merchant_id":  g.merchant.ID,
			},
		})
		if err != nil {
			return err
		}

		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":            subMerchantID,
				"name":          p.Customer.FullName,
				"email":         p.Customer.Email,
				"phone_number":  p.Customer.PhoneNumber,
				"merchant_name": "SubMerchant",
				"status":        "ACTIVE",
				"address":       "1234 aa",
				"tin_number":    tinNumber,
				"secret":        "merchantsecret2",
			},
		})

		if err != nil {
			return err
		}

		// Create partner_merchant link
		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "partner_merchants",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                     partnerMerchantID,
				"third_party_id":         uuid.NewString(),
				"partner_id":             subMerchantID,
				"parent_id":              g.merchant.ID,
				"status":                 "ACTIVE",
				"amount":                 30,
				"amount_type":            "PERCENT",
				"payment_delay_interval": 0,
				"is_approved":            "YES",
			},
		})
		if err != nil {
			return err
		}

		wallet, err := g.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), g.merchant.ID)
		if err != nil {
			return err
		}

		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                     paymentIntentID,
				"amount":                 p.Amount,
				"status":                 p.Status,
				"created_at":             p.CreatedAt,
				"merchant_id":            g.merchant.ID,
				"customer_id":            customerID,
				"currency_id":            g.currency.ID,
				"branch_id":              g.branch.ID,
				"callback_url":           g.merchant.CallbackURL,
				"return_url":             p.ReturnURL,
				"split_bill":             "YES",
				"payment_type":           p.PaymentType,
				"wallet_id":              wallet.ID,
				"third_party_payment_id": uuid.NewString(),
			},
		})
		if err != nil {
			return err
		}
		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "split_payment_rules",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                splitRuleID,
				"payment_intent_id": paymentIntentID,
				"merchant_id":       subMerchantID,
				"split_ratio":       0.3,
				"split_type":        "PERCENT",
			},
		})
		if err != nil {
			return err

		}

	}

	return nil
}

func (g *getSplitBillSummary) iAmLoggedInAsAMerchantUser() error {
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

	token, err := sso.GetAccessTokenFor(user, &g.Platform.SSO)

	if err != nil {
		return err
	}

	g.acc = token

	return nil
}

func (g *getSplitBillSummary) iHaveThePermission(perm string) error {
	ssoID, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso_id error")
	}

	_, err := g.AssignRole(ssoID, g.merchant.ID.String(), "mod",
		[]permission.Permissions{permission.Permissions(perm)},
	)

	return err
}
func (g *getSplitBillSummary) theMerchantSendsGetTheSplitDashboardSummaryRequestWith(
	reqData *godog.Table) error {

	body, err := g.apiTest.ReadRows(reqData, nil, true)
	if err != nil {
		return err
	}

	//var rows []dto.SplitDashboardQuery
	var rows []map[string]any
	err = json.Unmarshal([]byte(body), &rows)
	if err != nil {
		return err
	}

	if len(rows) == 0 {
		return fmt.Errorf("no data in request rows")
	}

	params := rows[0]

	url := fmt.Sprintf("/api/v2/merchants/%v/split-bill/summary", g.merchant.ID)

	paramMap := map[string]string{
		"period_type":         "period",
		"current_start_date":  "current_start",
		"current_end_date":    "current_end",
		"previous_start_date": "previous_start",
		"previous_end_date":   "previous_end",
	}

	for key, value := range params {
		mappedKey, ok := paramMap[key]
		if !ok {
			return fmt.Errorf("unexpected query param: %v", key)
		}
		valueStr := fmt.Sprintf("%v", value)
		g.apiTest.SetQueryParam(mappedKey, valueStr)
	}

	g.apiTest.URL = url
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SendRequest()
	g.apiTest.SendRequest()

	fmt.Println("Response Body:", string(g.apiTest.ResponseBody))

	return nil
}

func (g *getSplitBillSummary) theResponseStatusShouldBe200() error {
	return g.apiTest.AssertStatusCode(http.StatusOK)
}
func (g *getSplitBillSummary) theResponseStatusShouldBe400() error {
	return g.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (g *getSplitBillSummary) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant has been registered in the system:$`,
		g.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^the merchant has payment with the following details:$`,
		g.theMerchantHasPaymentWithTheFollowingDetails)
	ctx.Step(`^I am logged in as a merchant user`, g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, g.iHaveThePermission)
	ctx.Step(`^the merchant sends GET the split dashboard summary request with:$`,
		g.theMerchantSendsGetTheSplitDashboardSummaryRequestWith)
	ctx.Step(`^the response status should be 200`,
		g.theResponseStatusShouldBe200)
	ctx.Step(`^the response status should be 400`,
		g.theResponseStatusShouldBe400)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := g.PersistDB.TruncateTable(context.Background(), g.Logger,
			[]string{
				"users",
				"payment_intents",
				"currencies",
				"branches",
				"merchant_keys",
				"merchants",
				"partner_merchants",
				"split_payment_rules",
				"wallets"})
		if err != nil {
			g.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
