package gettransactionsummary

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

type getTransactionSummary struct {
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

func TestGetTransactionSummary(t *testing.T) {
	p := &getTransactionSummary{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("get-transaction-summary-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "get-transaction-summary",
		&src.TestOptions{
			Paths: []string{
				"feature/get-transaction-summary.feature",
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
func (g *getTransactionSummary) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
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
func (g *getTransactionSummary) theMerchantHasPaymentWithTheFollowingDetails(payment *godog.Table) error {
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
	for inx, p := range g.payment {
		cID := uuid.New()

		p.CallBackURL = g.merchant.CallbackURL

		g.payment[inx] = p
		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "customers",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":           cID,
				"full_name":    p.Customer.FullName,
				"phone_number": p.Customer.PhoneNumber,
				"email":        p.Customer.Email,
				"merchant_id":  g.merchant.ID,
			},
		})
		if err != nil {
			return err
		}
		pID := uuid.New()

		wallet, err := g.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), g.merchant.ID)
		if err != nil {
			return err
		}
		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                     pID,
				"amount":                 p.Amount,
				"status":                 p.Status,
				"created_at":             p.CreatedAt,
				"merchant_id":            g.merchant.ID,
				"customer_id":            cID,
				"currency_id":            g.currency.ID,
				"branch_id":              g.branch.ID,
				"callback_url":           g.merchant.CallbackURL,
				"return_url":             p.ReturnURL,
				"third_party_payment_id": uuid.NewString(),
				"payment_type":           p.PaymentType,
				"wallet_id":              wallet.ID,
			},
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (g *getTransactionSummary) iAmLoggedInAsAMerchantUser() error {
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

func (g *getTransactionSummary) iHaveThePermission(perm string) error {
	ssoID, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso_id error")
	}

	_, err := g.AssignRole(ssoID, g.merchant.ID.String(), "mod",
		[]permission.Permissions{permission.Permissions(perm)},
	)

	return err
}
func (g *getTransactionSummary) theMerchantSendsGetTransactionSummaryComparisonRequestWithData(
	reqData *godog.Table) error {
	body, err := g.apiTest.ReadRows(reqData, nil, true)
	if err != nil {
		return err
	}

	var rows []map[string]any
	err = json.Unmarshal([]byte(body), &rows)
	if err != nil {
		return err
	}

	if len(rows) == 0 {
		return fmt.Errorf("no data in request rows")
	}

	params := rows[0]
	url := fmt.Sprintf("/api/v2/merchants/%v/transactions/summary", g.merchant.ID)

	paramMap := map[string]string{
		"start_time_1": "start_date1",
		"end_time_1":   "end_date1",
		"start_time_2": "start_date2",
		"end_time_2":   "end_date2",
		"compared_by":  "compared_by",
		"status":       "status",
		"payment_type": "payment_type",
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

	return nil
}

func (g *getTransactionSummary) theResponseShouldContainTransactionSummariesForBothPeriods() error {
	if g.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status 200 but got %d", g.apiTest.Response.Code)
	}
	var resp struct {
		Data struct {
			Period1 []dto.TransactionSummaryRow `json:"period1"`
			Period2 []dto.TransactionSummaryRow `json:"period2"`
		} `json:"data"`
	}
	err := json.Unmarshal(g.apiTest.ResponseBody, &resp)
	if err != nil {
		return fmt.Errorf("failed to parse response: %w", err)
	}
   fmt.Println("🔴 Server response body:")
   fmt.Println(string(g.apiTest.ResponseBody))
	if len(resp.Data.Period1) == 0 && len(resp.Data.Period2) == 0 {
		return fmt.Errorf("both period summaries are empty")
	}

	return nil
}

func (g *getTransactionSummary) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant has been registered in the system:$`,
		g.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^the merchant has payment with the following details:$`,
		g.theMerchantHasPaymentWithTheFollowingDetails)
	ctx.Step(`^I am logged in as a merchant user`, g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, g.iHaveThePermission)
	ctx.Step(`^the merchant sends GET transaction summary comparison request with:$`,
		g.theMerchantSendsGetTransactionSummaryComparisonRequestWithData)
	ctx.Step(`^the response should contain transaction summaries for both periods`,
		g.theResponseShouldContainTransactionSummariesForBothPeriods)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := g.PersistDB.TruncateTable(context.Background(), g.Logger,
			[]string{
				"users",
				"payment_intents",
				"currencies",
				"branches",
				"merchant_keys",
				"merchants",
				"wallets"})
		if err != nil {
			g.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
