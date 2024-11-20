package cbemobile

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
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type generateToken struct {
	test.Instance
	apiTest            src.ApiTest
	pgxSeeder          seed.DB
	merchant           dto.Merchant
	merchantKey        map[string]any
	token              string
	branch             dto.Branch
	currency           dto.Currency
	user               map[string]any
	acc                string
	paymentMethod      dto.PaymentMethod
	merchantPaymentKey db.MerchantPaymentKey
}

func TestGenerateMerchantKeyS(t *testing.T) {
	p := &generateToken{user: map[string]any{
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
	p.apiTest.RunTest(t, "create parner merchant",
		&src.TestOptions{
			Paths: []string{
				"feature/cbemobile.feature",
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
func (c *generateToken) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {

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
	c.paymentMethod = dto.PaymentMethod{
		ID:    uuid.New(),
		Label: "telebirrWallet",
		Name:  constant.Telebirr,
		Logo:  "tele",
		// Status: dto.StatusBoolYES,
	}
	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    c.paymentMethod.ID,
			"label": c.paymentMethod.Label,
			"name":  c.paymentMethod.Name,
			"logo":  c.paymentMethod.Logo,
		},
	})
	if err != nil {
		return err
	}
	return c.Platform.Opa.CreateTenant(context.Background(),
		opa.CreateTenant{
			TenantName: m.ID.String(),
			DomainID:   c.State.AuthDomains.Merchant.ID,
		})
}
func (c *generateToken) generateMerchantPaymentKeySuccessfully() error {
	clientID := c.Platform.Token.GenerateRandomKey()
	// generate secret key
	secretToken, tokenID, err := c.Platform.Token.CreatePasetoToken(c.merchant.ID,
		c.paymentMethod.ID, time.Duration(time.Second*1))
	if err != nil {
		return err
	}
	// generate webhook secret

	c.merchantPaymentKey, err = c.PersistDB.Queries.CreateMerchantPaymentKey(context.Background(),
		db.CreateMerchantPaymentKeyParams{
			TokenID:         tokenID,
			MerchantID:      c.merchant.ID,
			PaymentMethodID: c.paymentMethod.ID,
			ClientID:        clientID,
		})
	if err != nil {
		return err
	}
	c.acc = secretToken
	return nil
}

func (c *generateToken) iAmLoggedInAsAMerchantUser() error {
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

	_, err = sso.GetAccessTokenFor(user, &c.Platform.SSO)
	return err
}

func (c *generateToken) iHaveThePermission(perm string) error {
	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := c.merchant.ID.String()
	_, err := c.AssignRole(user, tenant, "mod",
		[]permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}
	return nil
}

func (c *generateToken) iRequestToGenerateBillerToken() error {
	body := dto.TokenRequest{
		GrantType:    "client_credentials",
		ClientID:     c.merchantPaymentKey.ClientID,
		ClientSecret: c.acc,
		Scope:        "Unified_Outgoing",
	}
	jsonBody, err := json.Marshal(body)
	if err != nil {
		return err
	}
	c.apiTest.Body = string(jsonBody)
	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = "/v2/cbemobile/token"
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SendRequest()
	return nil
}

func (c *generateToken) iShouldSeeBillerTokenDetails() error {
	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}
	var res dto.TokenResponse
	if err := c.apiTest.UnmarshalJSONAt(c.apiTest.ResponseBody, "data", &res); err != nil {
		return err
	}
	if res.AccessToken == "" || res.TokenType == "" || res.Scope == "" ||
		res.ExpiresIn == 0 {
		return fmt.Errorf("expected response to have access token, token type, scope and expires in")
	}
	return nil
}
func (c *generateToken) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^A merchant is registered in the system$`, c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^Generate merchant payment key successfully$`, c.generateMerchantPaymentKeySuccessfully)
	ctx.Step(`^I am logged in as a merchant user$`, c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, c.iHaveThePermission)
	ctx.Step(`^I request to generate biller token$`, c.iRequestToGenerateBillerToken)
	ctx.Step(`^I should see biller token details$`, c.iShouldSeeBillerTokenDetails)
}
