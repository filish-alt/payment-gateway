package initpayment

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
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
	"go.uber.org/zap"
)

type initPaymentTest struct {
	test.Instance
	apiTest     src.ApiTest
	pgxSeeder   seed.DB
	payment     dto.InitPaymentIntent
	merchant    dto.Merchant
	merchantKey map[string]any
	token       string
	branch      dto.Branch
	currency    dto.Currency
	user        map[string]any
	acc         string
}

func TestInitPayment(t *testing.T) {
	p := &initPaymentTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("init-payment-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "init payment",
		&src.TestOptions{
			Paths: []string{
				"feature/init_payment.feature",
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

func (p *initPaymentTest) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := p.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}
	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}
	m.ID = uuid.New()

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           m,
	})
	if err != nil {
		return err
	}
	p.merchant = m

	token, tokenID, err := p.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}
	webHookSecret := p.Platform.Token.GenerateRandomKey()

	p.merchantKey = map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webHookSecret,
		"merchant_id":    m.ID,
		"status":         constant.StatusActive,
	}
	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           p.merchantKey,
	})
	if err != nil {
		p.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	p.token = token

	// seed branch and currency
	//seed test branch data
	p.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         p.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           p.branch,
	})
	if err != nil {
		p.Instance.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}
	//test currency data
	p.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           p.currency,
	})
	if err != nil {
		p.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	return p.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   p.State.AuthDomains.Merchant.ID,
	})
}

func (p *initPaymentTest) iFillOutTheFollowingPaymentAndCustomerDetails(priceDetail *godog.Table) error {
	body, err := p.apiTest.ReadRow(priceDetail, []src.Type{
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

	err = json.Unmarshal([]byte(body), &p.payment)
	if err != nil {
		return err
	}

	p.payment.BranchID = p.branch.ID
	p.payment.CurrencyID = p.currency.ID
	p.payment.ThirdPartyPaymentID = uuid.NewString()
	//marshal payment and pass to api test body
	data, err := json.Marshal(p.payment)
	if err != nil {
		p.Instance.Logger.Error(context.Background(),
			"error unable to marshal payment", zap.Error(err))
		return err
	}
	p.apiTest.Body = string(data)

	return nil
}

func (p *initPaymentTest) iSendRequestToInitializeANewPayment() error {
	p.apiTest.URL = "/v2/merchants/" + p.merchant.ID.String() + "/payment-intents"
	p.apiTest.SetHeader("Content-Type", "application/json")
	p.apiTest.SetHeader("Authorization", "Bearer "+p.acc)
	p.apiTest.SendRequest()
	return nil
}

func (p *initPaymentTest) iSendRequestToInitializePayment() error {
	p.apiTest.URL = "/v2/payment-intents"
	p.apiTest.SetHeader("Content-Type", "application/json")
	p.apiTest.SetHeader("Authorization", "Bearer "+p.token)

	p.apiTest.SendRequest()
	return nil
}

func (p *initPaymentTest) paymentShouldBeInitializedSuccessfully() error {
	return p.apiTest.AssertStatusCode(http.StatusCreated)
}

func (p *initPaymentTest) paymentShouldBeFailedToInitialize() error {
	return p.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (p *initPaymentTest) theErrorMessageShouldBe(errMsg string) error {
	return p.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errMsg)
}
func (p *initPaymentTest) iAmLoggedInAsAMerchantUser() error {
	err := p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           p.user,
	})
	if err != nil {
		return err
	}
	user, ok := p.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	p.acc, err = sso.GetAccessTokenFor(user, &p.Platform.SSO)
	return err
}

func (p *initPaymentTest) iHaveThePermission(perm string) error {
	user, ok := p.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := p.merchant.ID.String()
	_, err := p.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}

func (p *initPaymentTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		p.apiTest.Method = http.MethodPost
		p.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^A merchant is registered in the system$`, p.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I Fill out the following payment and customer details$`, p.iFillOutTheFollowingPaymentAndCustomerDetails)
	ctx.Step(`^I send a request to initialize a new payment$`, p.iSendRequestToInitializeANewPayment)
	ctx.Step(`^I send request to initialize payment$`, p.iSendRequestToInitializePayment)
	ctx.Step(`^Payment should be initialized successfully$`, p.paymentShouldBeInitializedSuccessfully)
	ctx.Step(`^Payment should be failed to initialize$`, p.paymentShouldBeFailedToInitialize)
	ctx.Step(`^The error message should be "([^"]*)"$`, p.theErrorMessageShouldBe)
	ctx.Step(`^I am logged in as a merchant user$`, p.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, p.iHaveThePermission)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := p.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           p.user,
		}); err != nil {
			return ctx, err
		}

		err := p.Instance.PersistDB.TruncateTable(context.Background(), p.Instance.Logger,
			[]string{"payment_intents", "currencies", "branches", "merchant_keys", "customers", "merchants"})
		if err != nil {
			p.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
