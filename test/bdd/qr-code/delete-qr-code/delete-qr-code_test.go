package getqrdetail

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

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type deleteQrCodeTest struct {
	test.Instance
	apiTest     src.ApiTest
	dropDb      func() error
	pgxSeeder   seed.DB
	wallet      map[string]string
	merchant    dto.Merchant
	qrCode      map[string]any
	user        map[string]any
	acc         string
	token       string
	merchantKey seed.Seed
}

func TestDeleteQRCode(t *testing.T) {
	d := &deleteQrCodeTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	d.Instance, d.dropDb = test.Initiate("../../../../")
	d.pgxSeeder = &test.PgxSeeder{
		DB: d.Conn,
	}
	d.apiTest.InitializeServer(d.Server)

	d.apiTest.RunTest(t, "delete qr code test", &src.TestOptions{
		Paths: []string{
			"feature/delete-qr-code.feature",
		},
	}, d.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := d.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (d *deleteQrCodeTest) aMerchantIsRegisteredInTheSystem(req *godog.Table) error {
	body, err := d.apiTest.ReadRow(req, nil, true)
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
		DB:   d.pgxSeeder,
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

	d.merchant, ok = pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	// Create main wallet for merchant
	merchantAccount, err := d.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      d.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: m.ID.String(),
			Name:          d.merchant.Name,
			Balance:       decimal.NewFromFloat(10000.00),
		})
	if err != nil {
		return err
	}

	if _, err := d.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    merchantAccount.Data.ID,
		MerchantID:  m.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	token, tokenID, err := d.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	d.merchantKey = seed.Seed{
		Name: "merchant_keys",
		DB:   d.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchant_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":             uuid.New(),
				"token_id":       tokenID,
				"webhook_secret": d.Platform.Token.GenerateRandomKey(),
				"merchant_id":    m.ID,
				"status":         constant.StatusActive,
			},
		},
	}

	if err = d.merchantKey.Feed(); err != nil {
		return err
	}

	d.token = token

	return d.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   d.State.AuthDomains.Merchant.ID,
	})
}

func (d *deleteQrCodeTest) theMerchantHasAnExistingWallet(req *godog.Table) error {
	var err error

	d.wallet, err = d.apiTest.ReadRowToMapString(req)
	if err != nil {
		return err
	}

	// Create accounting account for the wallet
	account, err := d.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      d.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: d.merchant.ID.String(),
			Name:          d.wallet["name"],
			Balance:       decimal.NewFromFloat(1000.00),
		})
	if err != nil {
		return err
	}

	d.wallet["merchant_id"] = d.merchant.ID.String()
	d.wallet["wallet_id"] = account.Data.ID
	d.wallet["id"] = "cef6dd6d-9a45-4f76-b43c-db73561e6a14"

	wallet := seed.Seed{
		Name: "wallet",
		DB:   d.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "wallets",
			PrimaryKeyName: "id",
			Data:           d.wallet,
		},
	}

	if err := wallet.Feed(); err != nil {
		return err
	}

	return nil
}

func (d *deleteQrCodeTest) iAmLoggedInAsAMerchantUserWithPermissions(perm string) error {
	err := d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           d.user,
	})
	if err != nil {
		return err
	}

	user, ok := d.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	d.acc, err = sso.GetAccessTokenFor(user, &d.Platform.SSO)
	if err != nil {
		return err
	}

	return d.iHaveTheDeleteQRCodePermission(perm)
}

func (d *deleteQrCodeTest) iHaveTheDeleteQRCodePermission(perm string) error {
	user, ok := d.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := d.merchant.ID.String()
	_, err := d.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (d *deleteQrCodeTest) aValidQRCodeExistsForTheWallet(data *godog.Table) error {
	body, err := d.apiTest.ReadRow(data, []src.Type{
		{Column: "amount", Kind: src.Number},
	}, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &d.qrCode); err != nil {
		return err
	}

	d.qrCode["wallet_id"] = d.wallet["id"]
	d.qrCode["id"] = uuid.NewString()

	qrCode := seed.Seed{
		Name: "qr_codes",
		DB:   d.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "qr_codes",
			PrimaryKeyName: "id",
			Data:           d.qrCode},
	}

	return qrCode.Feed()
}

func (d *deleteQrCodeTest) theRequestShouldFailWithError(errorMsg string) error {
	if err := d.apiTest.AssertStatusCode(http.StatusNotFound); err != nil {
		return err
	}

	return d.apiTest.AssertStringValueOnPathInResponse("error.message", errorMsg)
}

func (d *deleteQrCodeTest) iSendADeleteRequestForTheQRCode() error {
	d.apiTest.Method = http.MethodDelete
	d.apiTest.URL = fmt.Sprintf("/api/v2/merchants/"+d.merchant.ID.String()+"/qr-codes/%s", d.qrCode["id"])
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SetHeader("Authorization", "Bearer "+d.acc)
	d.apiTest.SendRequest()

	return nil
}

func (d *deleteQrCodeTest) theQRCodeShouldBeDeleted() error {
	if err := d.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	qrCodeID, ok := d.qrCode["id"].(string)
	if !ok {
		return fmt.Errorf("invalid qr-code id")
	}

	if _, err := d.PersistDB.GetQRMetaData(context.Background(), uuid.MustParse(qrCodeID)); err == nil {
		return fmt.Errorf("expected qr-code to be DELETED")
	}

	return nil
}

func (d *deleteQrCodeTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			d.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := d.PersistDB.TruncateTable(ctx, d.Logger, []string{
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
	ctx.Step(`^A merchant is registered in the system$`, d.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^the merchant has an existing wallet$`, d.theMerchantHasAnExistingWallet)
	ctx.Step(`^a valid QR code exists for the wallet$`, d.aValidQRCodeExistsForTheWallet)
	ctx.Step(`^I am logged in as a merchant user with "([^"]*)" permissions$`,
		d.iAmLoggedInAsAMerchantUserWithPermissions)

	// QR Code deletion
	ctx.Step(`^I send a DELETE request for the qr-code$`, d.iSendADeleteRequestForTheQRCode)
	ctx.Step(`^the qr-code should be deleted$`, d.theQRCodeShouldBeDeleted)
	ctx.Step(`^I send a DELETE request for the qr-code again$`, d.iSendADeleteRequestForTheQRCode)
	ctx.Step(`^the request should fail with "([^"]*)" error$`, d.theRequestShouldFailWithError)
}
