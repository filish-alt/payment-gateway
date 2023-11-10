package getpaymentlist

import (
	"context"
	"database/sql"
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
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/jackc/pgtype"
	"go.uber.org/zap"
)

type getPaymentList struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	merchant  dto.Merchant
	payment   []dto.PaymentIntent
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
	return err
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
	paymentRead := []dto.PaymentIntent{}
	err = json.Unmarshal([]byte(body), &payment)
	if err != nil {
		return err
	}
	g.payment = paymentRead
	for inx, payment := range g.payment {

		p, err := g.Instance.PersistDB.Queries.CreatePaymentIntent(context.Background(), db.CreatePaymentIntentParams{
			ThirdPartyPaymentID: sql.NullString{
				String: payment.ThirdPartyPaymentID,
				Valid:  payment.ThirdPartyPaymentID != "",
			},
			UserSubscriptionMethodID: uuid.NullUUID{
				UUID:  payment.UserSubscriptionMethodID,
				Valid: payment.UserSubscriptionMethodID != uuid.Nil,
			},
			PaymentType: payment.PaymentType,
			Amount:      payment.Amount,
			StatusCode: sql.NullString{
				String: payment.StatusCode,
				Valid:  payment.StatusCode != "",
			},
			ReasonFailed: sql.NullString{
				String: payment.ReasonFailed,
				Valid:  payment.ReasonFailed != "",
			},
			CurrencyID: g.currency.ID,
			CallbackUrl: sql.NullString{
				String: payment.CallBackURL,
				Valid:  payment.CallBackURL != "",
			},
			ReturnUrl: sql.NullString{
				String: payment.ReturnURL,
				Valid:  payment.ReturnURL != "",
			},
			BranchID: uuid.NullUUID{
				UUID:  g.branch.ID,
				Valid: g.branch.ID != uuid.Nil,
			},
			Description: sql.NullString{
				String: payment.Description,
				Valid:  payment.Description != "",
			},
			Extra: pgtype.JSON{
				Bytes:  nil,
				Status: pgtype.Null,
			},
			CustomerID: g.customer.ID,
			SplitBill:  db.StatusBool(payment.SplitBill),
			BillRefNo: sql.NullString{
				String: payment.BillRefNO,
				Valid:  payment.BillRefNO != "",
			},
			MerchantID: g.merchant.ID,
		})
		if err != nil {
			return err
		}
		g.payment = append(g.payment, dto.PaymentIntent{
			ID:                       p.ID,
			ThirdPartyPaymentID:      p.ThirdPartyPaymentID.String,
			UserSubscriptionMethodID: p.UserSubscriptionMethodID.UUID,
			PaymentType:              p.PaymentType,
			Amount:                   p.Amount,
			StatusCode:               p.StatusCode.String,
			ReasonFailed:             p.ReasonFailed.String,
			CurrencyID:               p.CurrencyID,
			CallBackURL:              p.CallbackUrl.String,
			ReturnURL:                p.ReturnUrl.String,
			Customer:                 &dto.Customer{ID: p.CustomerID},
			BranchID:                 p.BranchID.UUID,
			MerchantID:               p.MerchantID,
			Description:              p.Description.String,
			Extra:                    map[string]interface{}{},
			BillRefNO:                p.BillRefNo.String,
			SplitBill:                constant.StatusBool(p.SplitBill),
			AccountingTransactionID:  p.AccountingTransactionID.UUID,
			CreatedAt:                p.CreatedAt,
			UpdatedAt:                p.UpdatedAt,
		})
		g.payment[inx].BranchID = g.branch.ID
		g.payment[inx].CurrencyID = g.currency.ID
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
	return g.apiTest.AssertStatusCode(http.StatusOK)
}

func (g *getPaymentList) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant has been registered in the system:$`, g.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, g.iHaveThePermission)
	ctx.Step(`^the merchant creates payment with the following details:$`, g.theMerchantCreatesPaymentWithTheFollowingDetails)
	ctx.Step(`^the merchant sends get payment list request$`, g.theMerchantSendsGetPaymentListRequest)
	ctx.Step(`^the merchant should see the payment list successfully$`, g.theMerchantShouldSeeThePaymentListSuccessfully)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := g.Instance.PersistDB.TruncateTable(context.Background(), g.Instance.Logger,
			[]string{"users", "payment_intents", "currencies", "branches", "merchant_keys", "customers", "merchants"})
		if err != nil {
			g.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
