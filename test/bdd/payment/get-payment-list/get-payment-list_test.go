package getpaymentlist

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

type getPaymentList struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	merchant  dto.Merchant
	payment   []dto.InitPaymentIntent
	currency  dto.Currency
	customer  dto.Customer
	branch    dto.Branch
	user      map[string]any
	acc       string
}

func TestGetPaymentList(t *testing.T) {
	p := &getPaymentList{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("get-payment-List-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "get-payment-List detail",
		&src.TestOptions{
			Paths: []string{
				"feature/gete-payment-list.feature",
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
func (g *getPaymentList) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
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
	//seed test currency data
	g.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  g.merchant.ID,
		FullName:    "abebe kebede",
		PhoneNumber: "0999999999",
		Email:       "abebe@gmail.com",
		Status:      constant.StatusActive,
	}
	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &g.customer,
	})

	if err != nil {
		g.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))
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

func (g *getPaymentList) iAmLoggedInAsAMerchantUser() error {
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

func (g *getPaymentList) iHaveThePermission(perm string) error {
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := g.merchant.ID.String()
	_, err := g.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}
	return nil
}

func (g *getPaymentList) theMerchantCreatesPaymentWithTheFollowingDetails(payment *godog.Table) error {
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
	for inx, payment := range g.payment {
		g.payment[inx].BranchID = g.branch.ID
		g.payment[inx].CurrencyID = g.currency.ID
		cID := uuid.New()

		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "customers",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":           cID,
				"full_name":    payment.Customer.FullName,
				"phone_number": payment.Customer.PhoneNumber,
				"email":        payment.Customer.Email,
				"merchant_id":  g.merchant.ID,
			},
		})
		if err != nil {
			return err
		}
		pID := uuid.New()
		g.payment[inx].Customer.ID = cID
		wallet, err := g.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), g.merchant.ID)
		if err != nil {
			return err
		}
		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                     pID,
				"amount":                 payment.Amount,
				"currency_id":            g.currency.ID,
				"branch_id":              g.branch.ID,
				"customer_id":            cID,
				"merchant_id":            g.merchant.ID,
				"split_bill":             payment.SplitBill,
				"status":                 constant.StatusPending,
				"bill_ref_no":            payment.BillRefNO,
				"description":            payment.Description,
				"return_url":             payment.ReturnURL,
				"callback_url":           payment.CallBackURL,
				"payment_type":           constant.PaymentTypeOneTime,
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

func (g *getPaymentList) theMerchantSendsGetPaymentListRequest() error {
	g.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/payment-intents",
		g.merchant.ID)
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SendRequest()
	return nil
}

func (g *getPaymentList) theMerchantShouldSeeThePaymentListSuccessfully() error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	resp := []dto.PaymentIntent{}
	if err := g.apiTest.UnmarshalResponseBodyPath("data", &resp); err != nil {
		return err
	}
	if len(g.payment) != len(resp) {
		return fmt.Errorf("length of created payment must be equal to the length of the response")
	}
	if resp[0].Merchant.ID == uuid.Nil || resp[0].Currency.ID == uuid.Nil {
		return fmt.Errorf("merchant and currency must be fetched")
	}
	return nil
}

func (g *getPaymentList) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant has been registered in the system:$`,
		g.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`,
		g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`,
		g.iHaveThePermission)
	ctx.Step(`^the merchant creates payment with the following details:$`,
		g.theMerchantCreatesPaymentWithTheFollowingDetails)
	ctx.Step(`^the merchant sends get payment list request$`,
		g.theMerchantSendsGetPaymentListRequest)
	ctx.Step(`^the merchant should see the payment list successfully$`,
		g.theMerchantShouldSeeThePaymentListSuccessfully)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := g.Instance.PersistDB.TruncateTable(context.Background(), g.Instance.Logger,
			[]string{"users",
				"payment_intents",
				"currencies",
				"branches",
				"merchant_keys",
				"customers",
				"merchants",
				"wallets",
			})
		if err != nil {
			g.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		g.payment = nil
		return ctx, nil
	})
}
