package createqrcode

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

	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
)

type createQrCodeTest struct {
	test.Instance
	apiTest     src.ApiTest
	dropDb      func() error
	pgxSeeder   seed.DB
	wallet      map[string]string
	token       string
	merchant    dto.Merchant
	merchantKey seed.Seed
	user        map[string]any
	acc         string
}

func TestCreateQRCode(t *testing.T) {
	q := &createQrCodeTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	q.Instance, q.dropDb = test.Initiate("../../../../")
	q.pgxSeeder = &test.PgxSeeder{
		DB: q.Conn,
	}
	q.apiTest.InitializeServer(q.Server)
	q.apiTest.RunTest(t, "create qr code test", &src.TestOptions{
		Paths: []string{
			"feature/create-qr-code.feature",
		},
	}, q.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := q.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (c *createQrCodeTest) aMerchantIsRegisteredInTheSystem(req *godog.Table) error {
	body, err := c.apiTest.ReadRow(req, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	merchant := seed.Seed{
		Name: "merchant",
		DB:   c.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := merchant.Feed(); err != nil {
		return err
	}

	pgxData, ok := merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	c.merchant, ok = pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	// Create main wallet for merchant
	merchantAccount, err := c.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      c.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: m.ID.String(),
			Name:          c.merchant.Name,
			Balance:       decimal.NewFromFloat(10000.00),
		})
	if err != nil {
		return err
	}

	if _, err := c.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    merchantAccount.Data.ID,
		MerchantID:  m.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	token, tokenID, err := c.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	c.merchantKey = seed.Seed{
		Name: "merchant_keys",
		DB:   c.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchant_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":             uuid.New(),
				"token_id":       tokenID,
				"webhook_secret": c.Platform.Token.GenerateRandomKey(),
				"merchant_id":    m.ID,
				"status":         constant.StatusActive,
			},
		},
	}

	if err = c.merchantKey.Feed(); err != nil {
		return err
	}

	c.token = token

	return c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	})
}

func (c *createQrCodeTest) theMerchantHasAnExistingWallet(req *godog.Table) error {
	var err error

	c.wallet, err = c.apiTest.ReadRowToMapString(req)
	if err != nil {
		return err
	}

	// Create accounting account for the wallet
	account, err := c.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      c.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: c.merchant.ID.String(),
			Name:          c.wallet["name"],
			Balance:       decimal.NewFromFloat(1000.00),
		})
	if err != nil {
		return err
	}

	c.wallet["merchant_id"] = c.merchant.ID.String()
	c.wallet["wallet_id"] = account.Data.ID
	c.wallet["id"] = "cef6dd6d-9a45-4f76-b43c-db73561e6a14"

	wallet := seed.Seed{
		Name: "wallet",
		DB:   c.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "wallets",
			PrimaryKeyName: "id",
			Data:           c.wallet,
		},
	}

	if err := wallet.Feed(); err != nil {
		return err
	}

	return nil
}

func (c *createQrCodeTest) iAmLoggedInAsAMerchantUserWithPermissions(perm string) error {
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
	if err != nil {
		return err
	}

	return c.iHaveTheCreateQRCodePermission(perm)
}

func (c *createQrCodeTest) iHaveTheCreateQRCodePermission(perm string) error {
	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := c.merchant.ID.String()
	_, err := c.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (c *createQrCodeTest) iProvideTheDetails(walletDetails *godog.Table) error {
	body, err := c.apiTest.ReadRow(walletDetails, nil, true)
	if err != nil {
		return err
	}

	var qrCodeData map[string]interface{}
	if err := json.Unmarshal([]byte(body), &qrCodeData); err != nil {
		return err
	}

	qrCodeData["wallet_id"] = c.wallet["id"]

	mergedBody, err := json.Marshal(qrCodeData)
	if err != nil {
		return err
	}

	c.apiTest.Body = (string(mergedBody))

	return nil
}

func (c *createQrCodeTest) iSubmitTheQRCodeCreationRequest() error {
	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = "/api/v2/merchants/" + c.merchant.ID.String() + "/wallets/" + c.wallet["id"] + "/qr-codes"
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SendRequest()

	return nil
}

func (c *createQrCodeTest) theQRCodeShouldBeCreatedSuccessfully() error {
	if err := c.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	var response dto.QrCode
	if err := c.apiTest.UnmarshalResponseBodyPath("data", &response); err != nil {
		return err
	}

	if response.ID == uuid.Nil {
		return fmt.Errorf("QR code ID not generated")
	}

	_, err := c.PersistDB.GetQRMetaData(context.Background(), response.ID)

	return err
}

func (c *createQrCodeTest) theRequestShouldFailWithError(errorMsg string) error {
	if err := c.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return c.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errorMsg)
}

func (c *createQrCodeTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			c.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := c.PersistDB.TruncateTable(ctx, c.Logger, []string{
			"users",
			"transactions",
			"qr_codes",
			"wallets",
			"merchants",
		}); err != nil {
			return ctx, err
		}

		return ctx, nil
	})

	// Setup steps
	ctx.Step(`^A merchant is registered in the system$`, c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^the merchant has an existing wallet$`, c.theMerchantHasAnExistingWallet)
	ctx.Step(`^I am logged in as a merchant user with "([^"]*)" permissions$`,
		c.iAmLoggedInAsAMerchantUserWithPermissions)

	// Create QR Code
	ctx.Step(`^I want to create a new qr code$`, func() error { return nil }) // No action needed
	ctx.Step(`^I provide the details$`, c.iProvideTheDetails)
	ctx.Step(`^I submit the qr-code creation request$`, c.iSubmitTheQRCodeCreationRequest)
	ctx.Step(`^the QR code should be created successfully$`, c.theQRCodeShouldBeCreatedSuccessfully)
	ctx.Step(`^the request should fail with "([^"]*)" error$`, c.theRequestShouldFailWithError)
}
