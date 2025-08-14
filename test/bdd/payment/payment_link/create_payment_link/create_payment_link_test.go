package createpaymentlink

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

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
	branch      dto.Branch
	wallet      dto.Wallet
	user        map[string]any
	acc         string
	products  []dto.Product
	productID uuid.UUID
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


func (p *createPaymentLinkTest) iFillOutTheFollowingPaymentLinkDetails(paymentLink *godog.Table) error {
	body, err := p.apiTest.ReadRow(paymentLink, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &p.paymentLink)
	if err != nil {
		return err
	}

	p.paymentLink.CurrencyID = p.currency.ID
	p.paymentLink.WalletID = p.wallet.ID
	reqBody, err := json.Marshal(p.paymentLink)
	if err != nil {
		return err
	}

	p.apiTest.Body = string(reqBody)

	return nil
}

func (p *createPaymentLinkTest) iSendARequestToCreateThePaymentLink() error {
	p.apiTest.URL = "/api/v2/merchants/" + p.merchant.ID.String() + "/paymentlink"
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
	return p.apiTest.AssertColumnExists("data.link_url")
}

func (s *createPaymentLinkTest) thereAreAListOfRegisteredProducts(products *godog.Table) error {
	body, err := s.apiTest.ReadRows(products, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.products)
	if err != nil {
		return err
	}

	for i, v := range s.products {
		v.ID = uuid.New()
		s.products[i].ID = v.ID
		v.MerchantID = s.merchant.ID

		if v.PaymentType == constant.PaymentTypeRecurring {
			v.Amount = decimal.NewFromInt(0)
		}
		s.productID = v.ID
		err = s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "products",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":          v.ID,
				"name":        v.Name,
				"status":      v.Status,
				"description": v.Description,
				"amount":      v.Amount,
				"type":        v.PaymentType,
				"merchant_id": v.MerchantID,
			},
		})
		fmt.Println("products in test", s.productID)
		if err != nil {
			s.Logger.Error(context.Background(),
				"error unable to seed test products", zap.Error(err))

			return err
		}
	}

	for _, v := range s.products {
		if v.PaymentType == constant.PaymentTypeRecurring {
			err = s.pgxSeeder.Feed(test.PgxSeederTable{
				TableName:      "prices",
				PrimaryKeyName: "id",
				Data: map[string]any{
					"id":                 uuid.New(),
					"name":               "Sewasew Music Monthly Subscription",
					"product_id":         v.ID,
					"currency_id":        s.currency.ID,
					"description":        "Sewasew Music Monthly Subscription",
					"amount":             1000,
					"expiration":         time.Now().AddDate(1, 1, 1),
					"frequency":          constant.FrequencyMonthly,
					"frequency_interval": 2,
					"recurring_cycle":    2,
				},
			})
			if err != nil {
				s.Logger.Error(context.Background(),
					"error unable to seed test prices", zap.Error(err))
				return err
			}
		}
	}

	return nil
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
			"payment_links", 
			"wallets", 
			"merchants",
			"currencies", 
			"users",
			"branches",
		})
		if err != nil {
			return nil, err
		}

		// Reset test data
		p.paymentLink = dto.CreatePaymentLinkInput{}

		return ctx, nil
	})

	ctx.Step(`^a merchant has been registered in the system$`, p.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, p.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, p.iHaveThePermission)
	ctx.Step(`^I fill out the following payment link details$`, p.iFillOutTheFollowingPaymentLinkDetails)
	ctx.Step(`^I send a request to create the payment link$`, p.iSendARequestToCreateThePaymentLink)
	ctx.Step(`^the payment link should be created successfully$`, p.thePaymentLinkShouldBeCreatedSuccessfully)
	ctx.Step(`^the response should contain the payment link details$`, p.theResponseShouldContainThePaymentLinkDetails)
    ctx.Step(`^there are a list of registered products:$`, p.thereAreAListOfRegisteredProducts)
	
}
