package createpaymentlink

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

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

type createPaymentLinkTest struct {
	test.Instance
	apiTest     src.ApiTest
	pgxSeeder   seed.DB
	paymentLink dto.CreatePaymentLinkInput
	merchant    dto.Merchant
	currency    dto.Currency
	wallet      dto.Wallet
	user        map[string]any
	acc         string
}

func TestCreatePaymentLink(t *testing.T) {
	p := &createPaymentLinkTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../../")
	p.Instance = instance
	p.Logger.Named("create-payment-link-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "create payment link",
		&src.TestOptions{
			Paths: []string{
				"feature/create_payment_link.feature",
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

func (p *createPaymentLinkTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := p.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &p.merchant)
	if err != nil {
		p.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}

	p.merchant.ID = uuid.New()
	if err := p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           p.merchant,
	}); err != nil {
		return err
	}

	return p.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: p.merchant.ID.String(),
		DomainID:   p.State.AuthDomains.Merchant.ID,
	})
}

func (p *createPaymentLinkTest) aCurrencyExistsInTheSystem(currency *godog.Table) error {
	body, err := p.apiTest.ReadRow(currency, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &p.currency)
	if err != nil {
		return err
	}

	p.currency.ID = uuid.New()

	return p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           p.currency,
	})
}

func (p *createPaymentLinkTest) aWalletExistsForTheMerchant() error {
	p.wallet = dto.Wallet{
		ID:          uuid.New(),
		MerchantID:  p.merchant.ID,
		Type:        "PRIMARY",
		Name:        "Primary Wallet",
		Description: "Primary merchant wallet",
		Status:      constant.StatusActive,
	}

	return p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "wallets",
		PrimaryKeyName: "id",
		Data:           p.wallet,
	})
}

func (p *createPaymentLinkTest) iFillOutTheFollowingPaymentLinkDetails(paymentLink *godog.Table) error {
	body, err := p.apiTest.ReadRow(paymentLink, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
		{
			Column: "expires_at",
			Kind:   src.Any,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &p.paymentLink)
	if err != nil {
		return err
	}

	// Set required fields
	p.paymentLink.CurrencyID = p.currency.ID
	p.paymentLink.WalletID = p.wallet.ID

	// Convert amount to decimal if it's a number
	var tempStruct struct {
		Amount float64 `json:"amount"`
	}

	if err := json.Unmarshal([]byte(body), &tempStruct); err == nil {
		p.paymentLink.Amount = decimal.NewFromFloat(tempStruct.Amount)
	}

	reqBody, err := json.Marshal(p.paymentLink)
	if err != nil {
		return err
	}

	p.apiTest.Body = string(reqBody)

	return nil
}

func (p *createPaymentLinkTest) iSendARequestToCreateThePaymentLink() error {
	p.apiTest.URL = "/api/v2/merchants/" + p.merchant.ID.String() + "/payment-links"
	p.apiTest.Method = http.MethodPost
	p.apiTest.SetHeader("Content-Type", "application/json")
	p.apiTest.SetHeader("Authorization", "Bearer "+p.acc)
	p.apiTest.SendRequest()

	return nil
}

func (p *createPaymentLinkTest) thePaymentLinkShouldBeCreatedSuccessfully() error {
	return p.apiTest.AssertStatusCode(http.StatusCreated)
}

func (p *createPaymentLinkTest) theResponseShouldContainThePaymentLinkDetails() error {
	if err := p.apiTest.AssertStringValueOnPathInResponse("data.title", p.paymentLink.Title); err != nil {
		return err
	}

	if err := p.apiTest.AssertStringValueOnPathInResponse("data.amount", p.paymentLink.Amount.String()); err != nil {
		return err
	}

	// Check that short_code and link_url are generated
	if err := p.apiTest.AssertColumnExists("data.short_code"); err != nil {
		return err
	}

	return p.apiTest.AssertColumnExists("data.link_url")
}

func (p *createPaymentLinkTest) thePaymentLinkCreationShouldFail() error {
	return p.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (p *createPaymentLinkTest) theErrorMessageShouldBe(msg string) error {
	return p.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", msg)
}

func (p *createPaymentLinkTest) iAmLoggedInAsAMerchantUser() error {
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

func (p *createPaymentLinkTest) iHaveThePermission(perm string) error {
	user, ok := p.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := p.merchant.ID.String()
	_, err := p.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (p *createPaymentLinkTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := p.PersistDB.TruncateTable(ctx, p.Logger.Named("create payment link test"), []string{
			"payment_links", "wallets", "merchants", "currencies", "users",
		})
		if err != nil {
			return nil, err
		}

		// Reset test data
		p.paymentLink = dto.CreatePaymentLinkInput{}

		return ctx, nil
	})

	ctx.Step(`^a merchant has been registered in the system$`, p.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^a currency exists in the system$`, p.aCurrencyExistsInTheSystem)
	ctx.Step(`^a wallet exists for the merchant$`, p.aWalletExistsForTheMerchant)
	ctx.Step(`^I am logged in as a merchant user$`, p.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, p.iHaveThePermission)
	ctx.Step(`^I fill out the following payment link details$`, p.iFillOutTheFollowingPaymentLinkDetails)
	ctx.Step(`^I send a request to create the payment link$`, p.iSendARequestToCreateThePaymentLink)
	ctx.Step(`^the payment link should be created successfully$`, p.thePaymentLinkShouldBeCreatedSuccessfully)
	ctx.Step(`^the response should contain the payment link details$`, p.theResponseShouldContainThePaymentLinkDetails)
	ctx.Step(`^the payment link creation should fail$`, p.thePaymentLinkCreationShouldFail)
	ctx.Step(`^the error message should be "([^"]*)"$`, p.theErrorMessageShouldBe)
}
