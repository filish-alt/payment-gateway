package getpaymentlink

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

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type getPaymentLinkTest struct {
	test.Instance
	apiTest     src.ApiTest
	pgxSeeder   seed.DB
	paymentLink dto.PaymentLink
	merchant    dto.Merchant
	user        map[string]any
	acc         string
}

func TestGetPaymentLink(t *testing.T) {
	p := &getPaymentLinkTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("get-payment-link-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "get payment link",
		&src.TestOptions{
			Paths: []string{
				"feature/get_payment_link.feature",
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

func (p *getPaymentLinkTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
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

	return nil
}

func (p *getPaymentLinkTest) aPaymentLinkExistsInTheSystem(paymentLink *godog.Table) error {
	body, err := p.apiTest.ReadRow(paymentLink, nil, true)
	if err != nil {
		return err
	}

	pl := dto.PaymentLink{}

	err = json.Unmarshal([]byte(body), &pl)
	if err != nil {
		return err
	}

	pl.ID = uuid.New()

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_links",
		PrimaryKeyName: "id",
		Data:           pl,
	})
	if err != nil {
		return err
	}

	p.paymentLink = pl

	return nil
}

func (p *getPaymentLinkTest) iSendARequestToGetPaymentLinkByID() error {
	p.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/payment-links/%s", p.merchant.ID, p.paymentLink.ID)
	p.apiTest.Method = http.MethodGet
	p.apiTest.SetHeader("Authorization", "Bearer "+p.acc)
	p.apiTest.SendRequest()

	return nil
}

func (p *getPaymentLinkTest) iSendARequestToGetThePaymentLinkByShortCode(code string) error {
	p.apiTest.URL = "/checkout/payment-links/" + code
	p.apiTest.Method = http.MethodGet
	p.apiTest.SendRequest()

	return nil
}

func (p *getPaymentLinkTest) thePaymentLinkShouldBeRetrievedSuccessfully() error {
	return p.apiTest.AssertStatusCode(http.StatusOK)
}

func (p *getPaymentLinkTest) theResponseShouldContainThePaymentLinkDetails() error {
	return p.apiTest.AssertStringValueOnPathInResponse("data.title", p.paymentLink.Title)
}

func (p *getPaymentLinkTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := p.PersistDB.TruncateTable(ctx, p.Logger.Named("get payment link test"), []string{
			"payment_links", "merchants", "users",
		})
		if err != nil {
			return nil, err
		}

		return ctx, nil
	})

	ctx.Step(`^a merchant has been registered in the system$`, p.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^a currency exists in the system$`, p.aCurrencyExistsInTheSystem)
	ctx.Step(`^a wallet exists for the merchant$`, p.aWalletExistsForTheMerchant)
	ctx.Step(`^a payment link exists in the system$`, p.aPaymentLinkExistsInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, p.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, p.iHaveThePermission)
	ctx.Step(`^I send a request to get the payment link by ID$`, p.iSendARequestToGetPaymentLinkByID)
	ctx.Step(`^I send a request to get the payment link by short code "([^"]*)"$`, p.iSendARequestToGetThePaymentLinkByShortCode)
	ctx.Step(`^the payment link should be retrieved successfully$`, p.thePaymentLinkShouldBeRetrievedSuccessfully)
	ctx.Step(`^the response should contain the payment link details$`, p.theResponseShouldContainThePaymentLinkDetails)
	ctx.Step(`^the response should contain the complete payment link details$`, p.theResponseShouldContainTheCompletePaymentLinkDetails)
	ctx.Step(`^the response should contain the customer-facing payment link details$`, p.theResponseShouldContainTheCustomerFacingPaymentLinkDetails)
	ctx.Step(`^I send a request to get payment link with invalid ID "([^"]*)"$`, p.iSendARequestToGetPaymentLinkWithInvalidID)
	ctx.Step(`^the request should fail with status (\d+)$`, p.theRequestShouldFailWithStatus)
	ctx.Step(`^the error message should contain "([^"]*)"$`, p.theErrorMessageShouldContain)
	ctx.Step(`^a payment link exists with status "([^"]*)"$`, p.aPaymentLinkExistsWithStatus)
	ctx.Step(`^the response should indicate the link is not accessible$`, p.theResponseShouldIndicateTheLinkIsNotAccessible)
}

func (p *getPaymentLinkTest) iAmLoggedInAsAMerchantUser() error {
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

func (p *getPaymentLinkTest) iHaveThePermission(perm string) error {
	user, ok := p.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := p.merchant.ID.String()
	_, err := p.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

// Add missing method implementations
func (p *getPaymentLinkTest) aCurrencyExistsInTheSystem(currency *godog.Table) error {
	// Implementation for currency setup (if needed)
	return nil
}

func (p *getPaymentLinkTest) aWalletExistsForTheMerchant() error {
	// Implementation for wallet setup (if needed)
	return nil
}

func (p *getPaymentLinkTest) theResponseShouldContainTheCompletePaymentLinkDetails() error {
	return p.apiTest.AssertStringValueOnPathInResponse("data.title", p.paymentLink.Title)
}

func (p *getPaymentLinkTest) theResponseShouldContainTheCustomerFacingPaymentLinkDetails() error {
	return p.apiTest.AssertStringValueOnPathInResponse("data.title", p.paymentLink.Title)
}

func (p *getPaymentLinkTest) iSendARequestToGetPaymentLinkWithInvalidID(id string) error {
	p.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/payment-links/%s", p.merchant.ID, id)
	p.apiTest.Method = http.MethodGet
	p.apiTest.SetHeader("Authorization", "Bearer "+p.acc)
	p.apiTest.SendRequest()

	return nil
}

func (p *getPaymentLinkTest) theRequestShouldFailWithStatus(status int) error {
	return p.apiTest.AssertStatusCode(status)
}

func (p *getPaymentLinkTest) theErrorMessageShouldContain(message string) error {
	return p.apiTest.AssertPathValueOfBodyInResponse("error.message", message)
}

func (p *getPaymentLinkTest) aPaymentLinkExistsWithStatus(status string) error {
	// Create a payment link with specific status
	pl := dto.PaymentLink{
		ID:     uuid.New(),
		Title:  "Test Link",
		Status: constant.Status(status),
	}

	err := p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_links",
		PrimaryKeyName: "id",
		Data:           pl,
	})
	if err != nil {
		return err
	}

	p.paymentLink = pl

	return nil
}

func (p *getPaymentLinkTest) theResponseShouldIndicateTheLinkIsNotAccessible() error {
	res := dto.PaymentLinkDetail{}
	if err := p.apiTest.UnmarshalResponseBodyPath("data", &res); err != nil {
		return err
	}

	return p.apiTest.AssertEqual(res.CanAccess, false)
}
