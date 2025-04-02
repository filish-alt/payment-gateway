package getpaymentdetail_test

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

type getPaymentDetail struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	merchant  dto.Merchant
	payment   dto.InitPaymentIntent
	currency  dto.Currency
	branch    dto.Branch
	user      map[string]any
	acc       string
	paymentID uuid.UUID
}

func TestGetPaymentDetail(t *testing.T) {
	p := &getPaymentDetail{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("get-payment-detail-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "get-payment-detail detail",
		&src.TestOptions{
			Paths: []string{
				"feature/get-payment-detail.feature",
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
func (g *getPaymentDetail) iHaveThePermission(perm string) error {
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := g.merchant.ID.String()
	_, err := g.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}
func (g *getPaymentDetail) iAmLoggedInAsAMerchantUser() error {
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
func (g *getPaymentDetail) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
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
		g.Instance.Logger.Error(context.Background(),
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

func (g *getPaymentDetail) theMerchantCreatesPaymentWithTheFollowingDetails(payment *godog.Table) error {
	body, err := g.apiTest.ReadRow(payment, []src.Type{
		{
			Column: "amount",
			Kind:   src.Any,
		},
		{
			Column: "currency",
			Kind:   src.Any,
		},
		{
			Column: "split_bill",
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
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &g.payment)
	if err != nil {
		return err
	}

	g.payment.BranchID = g.branch.ID
	g.payment.CurrencyID = g.currency.ID
	cID := uuid.New()

	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":           cID,
			"full_name":    g.payment.Customer.FullName,
			"phone_number": g.payment.Customer.PhoneNumber,
			"email":        g.payment.Customer.Email,
			"merchant_id":  g.merchant.ID,
		},
	})
	if err != nil {
		return err
	}

	pID := uuid.New()
	g.paymentID = pID
	g.payment.Customer.ID = cID
	wallet, err := g.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), g.merchant.ID)
	if err != nil {
		return err
	}
	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     pID,
			"amount":                 g.payment.Amount,
			"currency_id":            g.payment.CurrencyID,
			"branch_id":              g.payment.BranchID,
			"customer_id":            cID,
			"merchant_id":            g.merchant.ID,
			"split_bill":             g.payment.SplitBill,
			"status":                 constant.StatusPending,
			"bill_ref_no":            g.payment.BillRefNO,
			"description":            g.payment.Description,
			"return_url":             g.payment.ReturnURL,
			"callback_url":           g.payment.CallBackURL,
			"payment_type":           constant.PaymentTypeOneTime,
			"third_party_payment_id": uuid.NewString(),
			"wallet_id":              wallet.ID,
		},
	})
	if err != nil {
		return err
	}

	return nil
}
func (g *getPaymentDetail) theMerchantSendsGetPaymentDetailsRequest() error {
	g.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/payment-intents/%v",
		g.merchant.ID, g.paymentID)
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SendRequest()
	return nil
}
func (g *getPaymentDetail) theMerchantSendsGetPaymentDetailsRequestWithUnknownID() error {
	g.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/payment-intents/%v",
		g.merchant.ID, uuid.New())
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SendRequest()
	return nil
}
func (g *getPaymentDetail) theMerchantShouldSeeThePaymentDetailsSuccessfully() error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	if err := g.apiTest.AssertStringValueOnPathInResponse("data.payment_intent.id",
		g.paymentID.String()); err != nil {
		return err
	}
	if err := g.apiTest.AssertStringValueOnPathInResponse("data.payment_intent.merchant_id",
		g.merchant.ID.String()); err != nil {
		return err
	}
	if err := g.apiTest.AssertStringValueOnPathInResponse("data.payment_intent.currency_id",
		g.payment.CurrencyID.String()); err != nil {
		return err
	}
	if err := g.apiTest.AssertStringValueOnPathInResponse("data.payment_intent.customer.id",
		g.payment.Customer.ID.String()); err != nil {
		return err
	}
	if err := g.apiTest.AssertStringValueOnPathInResponse("data.payment_intent.amount",
		g.payment.Amount.String()); err != nil {
		return err
	}
	return g.apiTest.AssertStringValueOnPathInResponse("data.payment_intent.return_url",
		g.payment.ReturnURL)
}

func (g *getPaymentDetail) theSystemShouldRespondResponseWithStatusNotFound() error {
	return g.apiTest.AssertStatusCode(http.StatusNotFound)
}

func (g *getPaymentDetail) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^I am logged in as a merchant user$`, g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, g.iHaveThePermission)
	ctx.Step(`^the merchant sends get payment details request with unknown id$`,
		g.theMerchantSendsGetPaymentDetailsRequestWithUnknownID)
	ctx.Step(`^a merchant has been registered in the system:$`,
		g.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^the merchant creates payment with the following details:$`,
		g.theMerchantCreatesPaymentWithTheFollowingDetails)
	ctx.Step(`^the merchant sends get payment details request$`,
		g.theMerchantSendsGetPaymentDetailsRequest)
	ctx.Step(`^the merchant should see the payment details successfully$`,
		g.theMerchantShouldSeeThePaymentDetailsSuccessfully)
	ctx.Step(`^the system should respond response with status not found$`,
		g.theSystemShouldRespondResponseWithStatusNotFound)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := g.Instance.PersistDB.TruncateTable(context.Background(), g.Instance.Logger,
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
			g.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
