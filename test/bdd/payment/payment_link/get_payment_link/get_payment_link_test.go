package getpaymentlink

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type getPaymentLinkTest struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	createtLinkID uuid.UUID
	paymentLink   dto.PaymentLink
	merchant      dto.Merchant
	currency      dto.Currency
	branch        dto.Branch
	user          map[string]any
	acc           string
}

func TestGetPaymentLink(t *testing.T) {
	p := &getPaymentLinkTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../../")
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

	if _, err := p.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  p.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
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
		p.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	if err := p.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: p.merchant.ID.String(),
		DomainID:   p.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}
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
		p.Instance.Logger.Named("Create payment link Test").Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))

		return err
	}

	return nil
}

func (p *getPaymentLinkTest) aPaymentLinkExistsInTheSystem(paymentLink *godog.Table) error {
	body, err := p.apiTest.ReadRow(paymentLink, nil, true)
	if err != nil {
		return err
	}

	pl := dto.CreatePaymentLink{}

	err = json.Unmarshal([]byte(body), &pl)
	if err != nil {
		return err
	}

	pl.IsProductBased = constant.StatusBoolNO
	if len(pl.Items) > 0 {
		pl.IsProductBased = constant.StatusBoolYes
	}

	rec, err := p.PersistDB.CreatePaymentLink(context.Background(), db.CreatePaymentLinkParams{
		MerchantID:     p.merchant.ID,
		Title:          pl.Title,
		Description:    sql.StringOrNull(pl.Description),
		TotalAmount:    sql.DecimalOrNull(pl.TotalAmount),
		CurrencyID:     p.currency.ID,
		CustomerName:   sql.StringOrNull(pl.CustomerName),
		CustomerEmail:  sql.StringOrNull(pl.CustomerEmail),
		CustomerPhone:  sql.StringOrNull(pl.CustomerPhone),
		ExpiresAt:      sql.TimeOrNullpntr(pl.ExpiresAt),
		IsProductBased: db.StatusBool(pl.IsProductBased),
		LinkUrl:        pl.LinkURL,
		Code:           pl.Code,
		WalletID:       sql.UUIDOrNull(pl.WalletID),
		MaxUsage:       sql.Int64OrNull(pl.MaxUsage),
	})
	if err != nil {
		return err
	}

	p.createtLinkID = rec.ID

	productID := uuid.New()

	// Insert product
	if err := p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          productID,
			"name":        "Test Product",
			"status":      "ACTIVE",
			"description": "new product",
			"amount":      800,
			"type":        constant.PaymentTypeOneTime,
			"merchant_id": p.merchant.ID,
		},
	}); err != nil {
		return err
	}

	for _, item := range pl.Items {
		err = p.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_link_products",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"payment_link_id":         p.createtLinkID.ID,
				"product_id":              item.ProductID,
				"merchant_quantity":       item.Quantity,
				"allow_customer_quantity": item.CustomerCanAdjust,
				"min_quantity":            item.MinQuantity,
				"max_quantity":            item.MaxQuantity,
			},
		})
		if err != nil {
			return err
		}
	}

	return nil
}

func (p *getPaymentLinkTest) iSendARequestToGetPaymentLinkByID() error {
	p.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/payment-links/id/%s", p.merchant.ID, p.createtLinkID)
	p.apiTest.Method = http.MethodGet
	p.apiTest.SetHeader("Authorization", "Bearer "+p.acc)
	p.apiTest.SendRequest()

	return nil
}

func (p *getPaymentLinkTest) iSendARequestToGetThePaymentLinkByShortCode(code string) error {
	p.apiTest.URL = "/api/v2/checkout/payment-links/" + code
	p.apiTest.Method = http.MethodGet
	p.apiTest.SendRequest()

	return nil
}

func (p *getPaymentLinkTest) thePaymentLinkShouldBeRetrievedSuccessfully() error {
	return p.apiTest.AssertStatusCode(http.StatusOK)
}

func (p *getPaymentLinkTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := p.PersistDB.TruncateTable(ctx, p.Logger.Named("get payment link test"), []string{
			"payment_links",
			"merchants",
			"users",
			"payment_link_products",
			"wallets",
			"currencies",
			"branches",
		})
		if err != nil {
			return nil, err
		}

		return ctx, nil
	})

	ctx.Step(`^a merchant has been registered in the system$`, p.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^a payment link exists in the system$`, p.aPaymentLinkExistsInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, p.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, p.iHaveThePermission)
	ctx.Step(`^I send a request to get the payment link by ID$`, p.iSendARequestToGetPaymentLinkByID)
	ctx.Step(`^I send a request to get the payment link by short code "([^"]*)"$`,
		p.iSendARequestToGetThePaymentLinkByShortCode)
	ctx.Step(`^the payment link should be retrieved successfully$`,
		p.thePaymentLinkShouldBeRetrievedSuccessfully)
	ctx.Step(`^the response should contain the complete payment link details$`,
		p.theResponseShouldContainTheCompletePaymentLinkDetails)
	ctx.Step(`^I send a request to get payment link with invalid ID "([^"]*)"$`,
		p.iSendARequestToGetPaymentLinkWithInvalidID)
	ctx.Step(`^the request should fail with status (\d+)$`, p.theRequestShouldFailWithStatus)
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

func (p *getPaymentLinkTest) theResponseShouldContainTheCompletePaymentLinkDetails() error {
	return p.apiTest.AssertStringValueOnPathInResponse("data.title", p.paymentLink.Title)
}

func (p *getPaymentLinkTest) iSendARequestToGetPaymentLinkWithInvalidID(id string) error {
	p.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/payment-links/id/%s", p.merchant.ID, id)
	p.apiTest.Method = http.MethodGet
	p.apiTest.SetHeader("Authorization", "Bearer "+p.acc)
	p.apiTest.SendRequest()

	return nil
}

func (p *getPaymentLinkTest) theRequestShouldFailWithStatus(status int) error {
	return p.apiTest.AssertStatusCode(status)
}
