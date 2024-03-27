package creatpriceconfig_test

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

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type createSubscriptionPriceConfig struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	merchant  dto.Merchant
	branch    dto.Branch
	product   dto.Product
	price     dto.CreatePriceConfigParams
	currency  dto.Currency
	user      map[string]any
	acc       string
}

func TestCreateSubscriptionPriceConfig(t *testing.T) {
	p := &createSubscriptionPriceConfig{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("create-user-subscription-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "create user subscription test",
		&src.TestOptions{
			Paths: []string{
				"feature/create_price.feature",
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
func (c *createSubscriptionPriceConfig) thereIsAMerchantInTheSystem() error {
	var err error
	//seed test merchant data
	c.merchant = dto.Merchant{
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

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           c.merchant,
	})
	if err != nil {
		c.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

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
	//seed test product data
	c.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		BranchID:    c.branch.ID,
		Description: "Sewasew music stream",
		MerchantID:  c.merchant.ID,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          c.product.ID,
			"name":        c.product.Name,
			"branch_id":   c.branch.ID,
			"merchant_id": c.product.MerchantID,
			"description": "Sewasew music stream",
		},
	})
	if err != nil {
		c.Instance.Logger.Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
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
		TenantName: c.merchant.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	})
}
func (c *createSubscriptionPriceConfig) aMerchantNeedsToCreateProductPriceConfigWithTheFollowingDetails(
	plans *godog.Table) error {
	priceconfg, err := c.apiTest.ReadRow(plans, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
		{
			Column: "expiration",
			Kind:   src.Any,
		},
		{
			Column: "recurring_cycle",
			Kind:   src.Number,
		},
		{
			Column: "frequency_interval",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(priceconfg), &c.price)
	if err != nil {
		return err
	}
	c.price.CurrencyID = c.currency.ID
	c.price.GracePeriod = "2h"
	c.Logger.Info(context.Background(), "body sending price", zap.Any("price", c.price))
	body, err := json.Marshal(c.price)
	if err != nil {
		return err
	}
	c.apiTest.Body = string(body)
	return nil
}
func (c *createSubscriptionPriceConfig) userFillsInTheDataAndHitsSubmit() error {
	c.apiTest.URL = "/v2/merchants/" + c.merchant.ID.String() + "/products/" + c.product.ID.String() + "/prices"
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.Method = http.MethodPost
	c.apiTest.SendRequest()
	return nil
}
func (c *createSubscriptionPriceConfig) priceconfigShouldBeCreatedWithStatusActive() error {
	var err error
	if err = c.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}
	if err = c.apiTest.AssertBodyColumnsMatch(); err != nil {
		return err
	}
	return c.apiTest.AssertStringValueOnPathInResponse("data.status", "ACTIVE")

}

func (c *createSubscriptionPriceConfig) priceconfigShouldNotBeCreated() error {
	return c.apiTest.AssertStatusCode(http.StatusBadRequest)

}

func (c *createSubscriptionPriceConfig) iAmLoggedInAsAMerchantUser() error {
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

func (c *createSubscriptionPriceConfig) iHaveThePermission(perm string) error {
	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := c.merchant.ID.String()
	_, err := c.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}
func (c *createSubscriptionPriceConfig) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^A Merchant needs to create Product price config with the following details:$`,
		c.aMerchantNeedsToCreateProductPriceConfigWithTheFollowingDetails)
	ctx.Step(`^priceconfig should be created with status Active$`, c.priceconfigShouldBeCreatedWithStatusActive)
	ctx.Step(`^priceconfig should not be created$`, c.priceconfigShouldNotBeCreated)

	ctx.Step(`^there is a merchant in the system$`, c.thereIsAMerchantInTheSystem)
	ctx.Step(`^user fills in the data and hits submit$`, c.userFillsInTheDataAndHitsSubmit)
	ctx.Step(`^I am logged in as a merchant user$`, c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, c.iHaveThePermission)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := c.Instance.PersistDB.TruncateTable(context.Background(), c.Instance.Logger,
			[]string{"user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants", "users"})
		if err != nil {
			c.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
