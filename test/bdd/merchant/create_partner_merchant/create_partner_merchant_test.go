package createpartnermerchant

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type createPartnerMerchant struct {
	test.Instance
	apiTest     src.ApiTest
	pgxSeeder   seed.DB
	merchant    dto.Merchant
	merchantKey map[string]any
	token       string
	branch      dto.Branch
	currency    dto.Currency
	user        map[string]any
	acc         string
}

func TestCreatePartnerMerchant(t *testing.T) {
	p := &createPartnerMerchant{user: map[string]any{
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
	p.apiTest.RunTest(t, "create partner merchant",
		&src.TestOptions{
			Paths: []string{
				"feature/create_partner_merchant.feature",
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

func (c *createPartnerMerchant) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := c.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}
	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}
	m.ID = uuid.New()

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           m,
	})
	if err != nil {
		return err
	}
	c.merchant = m

	token, tokenID, err := c.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}
	webHookSecret := c.Platform.Token.GenerateRandomKey()

	c.merchantKey = map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webHookSecret,
		"merchant_id":    m.ID,
		"status":         constant.StatusActive,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           c.merchantKey,
	})
	if err != nil {
		c.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	c.token = token

	// seed branch and currency
	//seed test branch data
	c.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         c.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           c.branch,
	})
	if err != nil {
		c.Instance.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}
	//test currency data
	c.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           c.currency,
	})
	if err != nil {
		c.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	return c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	})
}
func (c *createPartnerMerchant) iAmLoggedInAsAMerchantUser() error {
	c.user = map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}
	err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           c.user,
	})
	if err != nil {
		return err
	}
	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	c.acc, err = sso.GetAccessTokenFor(user, &c.Platform.SSO)
	return err
}

func (c *createPartnerMerchant) iHaveThePermission(perm string) error {
	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := c.merchant.ID.String()
	_, err := c.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}
	return nil
}
func (c *createPartnerMerchant) iCreateAPartnerMerchantWithTheFollowingDetails(pm *godog.Table) error {

	res, err := c.apiTest.ReadRow(pm, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}
	c.apiTest.Body = res
	c.apiTest.Method = http.MethodPost

	c.apiTest.URL = fmt.Sprintf("/v2/merchants/%s/create_partner_merchant", c.merchant.ID)
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SendRequest()
	return nil
}
func (c *createPartnerMerchant) iCreateAPartnerMerchantFromExistingMerchant(
	pm *godog.Table) error {
	m := dto.Merchant{
		ID:              uuid.New(),
		Name:            "Twof Capital",
		Email:           "test@twofcapital.com",
		PhoneNumber:     "0988888888",
		Address:         "Bole, Addis Ababa, Ethiopia",
		MerchantName:    "test one merchant",
		LicenseDocument: "testmerchant.jpg",
		LicenseNumber:   "123456789",
		TINNumber:       "123456789",
		Secret:          "test12",
		Logo:            "test.merchant.jpg",
		Recurring:       "twofcapital.com",
		Detail:          "this is test merchant info",
		ReturnURL:       "https://twofcapital.com",
		CallbackURL:     "https://twofcapital.com",
		Status:          constant.StatusActive,
	}
	err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           m,
	})
	if err != nil {
		return err
	}
	res, err := c.apiTest.ReadRow(pm, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}
	cpm := dto.CreatePartnerMerchantParams{}
	err = json.Unmarshal([]byte(res), &cpm)
	if err != nil {
		return err
	}
	cpm.PartnerID = m.ID
	body, err := json.Marshal(cpm)
	if err != nil {
		return err
	}
	c.apiTest.Body = string(body)
	c.apiTest.Method = http.MethodPost

	c.apiTest.URL = fmt.Sprintf("/v2/merchants/%s/create_partner_merchant", c.merchant.ID)
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SendRequest()
	return nil
}
func (c *createPartnerMerchant) theSystemShouldDisplayError(errMsg string) error {
	return c.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errMsg)
}

func (c *createPartnerMerchant) iShouldSeeASuccessMessage() error {
	if c.apiTest.Response.Code != http.StatusCreated {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusCreated, c.apiTest.Response.Code)
	}
	return c.apiTest.AssertBodyColumnsMatch()
}
func (c *createPartnerMerchant) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		c.apiTest.Method = http.MethodPost
		c.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^A merchant is registered in the system$`,
		c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I have the "([^"]*)" permission$`,
		c.iHaveThePermission)
	ctx.Step(`^I am logged in as a merchant user$`,
		c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I create a partner merchant with the following details:$`,
		c.iCreateAPartnerMerchantWithTheFollowingDetails)
	ctx.Step(`^the system should display error "([^"]*)"$`, c.theSystemShouldDisplayError)
	ctx.Step(`^I should see a success message$`,
		c.iShouldSeeASuccessMessage)
	ctx.Step(`^I create a partner merchant from existing merchant:$`,
		c.iCreateAPartnerMerchantFromExistingMerchant)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := c.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           c.user,
		}); err != nil {
			return ctx, err
		}

		err := c.Instance.PersistDB.TruncateTable(context.Background(), c.Instance.Logger,
			[]string{"payment_intents", "currencies", "branches", "merchant_keys", "customers", "merchants"})
		if err != nil {
			c.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
