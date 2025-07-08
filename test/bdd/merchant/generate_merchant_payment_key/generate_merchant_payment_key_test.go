package generatemerchantpaymentkey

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
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type generateMerchantkey struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	merchant      dto.Merchant
	merchantKey   map[string]any
	token         string
	branch        dto.Branch
	currency      dto.Currency
	user          map[string]any
	acc           string
	paymentMethod dto.PaymentMethod
}

func TestGenerateMerchantKey(t *testing.T) {
	p := &generateMerchantkey{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("init-payment-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "create parner merchant",
		&src.TestOptions{
			Paths: []string{
				"feature/generate_merchant_payment_key.feature",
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

func (c *generateMerchantkey) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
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
	m.TINNumber = uuid.NewString()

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
		c.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	c.token = token

	_, err = c.PersistDB.CreateAccounts(context.Background(), db.CreateAccountsParams{
		MerchantID:              sql.UUIDOrNull(c.merchant.ID),
		AssetAccountID:          "1000",
		LiabilityAccountID:      "2000",
		EquityAccountID:         "3000",
		RevenueAccountID:        "4000",
		ExpenseAccountID:        "5000",
		BankAccounts:            "1000-fabcc3fe-2531-45af-a97a-e69bbee8602a",
		BankIn:                  "1000-4ab9ea3a-9139-4a24-982a-fcff429e877f",
		BankOut:                 "1000-143049da-27d6-469b-84bd-19e57b601e1e",
		ReceivableAccount:       "1000-121c6671-fb0b-418b-8a8b-22972c535d9e",
		VatAccount:              "2000-67d3f3d0-5cf2-4852-a2ca-7437d84909cc",
		RetainedEarningsAccount: "3000-0a77e575-d083-4e99-9bfd-5d554f8b5332",
		MerchantRevenue:         "4000-5e41ba89-16e7-4015-9785-8c42563a46b4",
		ReimbursementAccount:    "5000-e2cc0a83-fde9-4711-8f7a-49a903c72804",
		GiftAccount:             "5000-ca100ec1-3ff9-433a-84de-8b26540cebc1",
		OperationalCostAccount:  "5000-ca100ec1-3ff9-433a-84de-8b26540cebc1",
		PgPayable:               "5000-98bcbc64-5416-46a4-9b60-5536affca223",
	})
	if err != nil {
		return err
	}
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
		c.Logger.Error(context.Background(),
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
		c.Logger.Error(context.Background(),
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
func (c *generateMerchantkey) iAmLoggedInAsAMerchantUser() error {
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

func (c *generateMerchantkey) iHaveThePermission(perm string) error {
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

func (c *generateMerchantkey) iRequestToGenerateAMerchantPaymentClientIDAndClientSecret() error {
	c.apiTest.Method = http.MethodPost

	c.apiTest.URL = "/api/v2/merchants/" + c.merchant.ID.String() + "/payment-methods/" +
		c.paymentMethod.ID.String() + "/generate_key"
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SendRequest()

	return nil
}

func (c *generateMerchantkey) iShouldReceiveTheClientSecretAndClientIDForTheGivenPaymentMethod() error {
	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	var res dto.MerchantPaymentKey
	if err := c.apiTest.UnmarshalJSONAt(c.apiTest.ResponseBody, "data", &res); err != nil {
		return err
	}

	if res.TokenID.String() == "" || res.ClientID == "" || res.SecretKey == "" ||
		res.ID.String() == "" {
		return fmt.Errorf("expected response to have token id, client id, secret key and id")
	}

	return nil
}
func (c *generateMerchantkey) iRequestToRegenerateAMerchantPaymentClientIDAndClientSecret() error {
	err := c.iRequestToGenerateAMerchantPaymentClientIDAndClientSecret()
	if err != nil {
		return err
	}

	return c.iShouldReceiveTheClientSecretAndClientIDForTheGivenPaymentMethod()
}
func (c *generateMerchantkey) iGenerateAMerchantPaymentClientIDAndClientSecret() error {
	return c.iRequestToGenerateAMerchantPaymentClientIDAndClientSecret()
}
func (c *generateMerchantkey) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant is registered in the system$`, c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, c.iHaveThePermission)
	ctx.Step(`^I request to generate a merchant payment client id and client secret$`,
		c.iRequestToGenerateAMerchantPaymentClientIDAndClientSecret)
	ctx.Step(`^I should receive the client secret and client id for the given payment method$`,
		c.iShouldReceiveTheClientSecretAndClientIDForTheGivenPaymentMethod)
	ctx.Step(`^I request to regenerate a merchant payment client id and client secret$`,
		c.iRequestToRegenerateAMerchantPaymentClientIDAndClientSecret)
	ctx.Step(`^I generate a merchant payment client id and client secret$`,
		c.iGenerateAMerchantPaymentClientIDAndClientSecret)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := c.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           c.user,
		}); err != nil {
			return ctx, err
		}

		err := c.PersistDB.TruncateTable(context.Background(), c.Logger,
			[]string{"payment_intents", "currencies", "branches", "merchant_keys", "customers", "merchants"})
		if err != nil {
			c.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
