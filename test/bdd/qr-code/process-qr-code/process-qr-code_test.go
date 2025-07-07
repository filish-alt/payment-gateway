package processqrcode

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"
	"paymentgateway/test"
	"strings"
	"testing"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type processQrCodeTest struct {
	test.Instance
	apiTest      src.ApiTest
	dropDb       func() error
	pgxSeeder    seed.DB
	wallet       map[string]string
	merchant     dto.Merchant
	qrCode       map[string]any
	paymentToken string
}

func TestProcessQRCode(t *testing.T) {
	p := &processQrCodeTest{}

	p.Instance, p.dropDb = test.Initiate("../../../../")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)

	p.apiTest.RunTest(t, "process qr code test", &src.TestOptions{
		Paths: []string{
			"feature/process-qr-code.feature",
		},
	}, p.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := p.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (p *processQrCodeTest) aMerchantIsRegisteredInTheSystem(req *godog.Table) error {
	body, err := p.apiTest.ReadRow(req, nil, true)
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
		DB:   p.pgxSeeder,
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

	p.merchant, ok = pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	// Create main wallet for merchant
	merchantAccount, err := p.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      p.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: m.ID.String(),
			Name:          p.merchant.Name,
			Balance:       decimal.NewFromFloat(10000.00),
		})
	if err != nil {
		return err
	}

	if _, err := p.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    merchantAccount.Data.ID,
		MerchantID:  m.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	return nil
}

func (p *processQrCodeTest) theMerchantHasAnExistingWallet(req *godog.Table) error {
	var err error

	p.wallet, err = p.apiTest.ReadRowToMapString(req)
	if err != nil {
		return err
	}

	// Create accounting account for the wallet
	account, err := p.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      p.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: p.merchant.ID.String(),
			Name:          p.wallet["name"],
			Balance:       decimal.NewFromFloat(1000.00),
		})
	if err != nil {
		return err
	}

	p.wallet["merchant_id"] = p.merchant.ID.String()
	p.wallet["wallet_id"] = account.Data.ID
	p.wallet["id"] = "cef6dd6d-9a45-4f76-b43c-db73561e6a14"

	wallet := seed.Seed{
		Name: "wallet",
		DB:   p.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "wallets",
			PrimaryKeyName: "id",
			Data:           p.wallet,
		},
	}

	if err := wallet.Feed(); err != nil {
		return err
	}

	return nil
}

func (p *processQrCodeTest) aValidQRCodeExistsForTheWallet(data *godog.Table) error {
	body, err := p.apiTest.ReadRow(data, []src.Type{
		{Column: "amount", Kind: src.Number},
	}, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &p.qrCode); err != nil {
		return err
	}

	p.qrCode["wallet_id"] = p.wallet["id"]
	p.qrCode["id"] = uuid.NewString()

	qrCode := seed.Seed{
		Name: "qr_codes",
		DB:   p.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "qr_codes",
			PrimaryKeyName: "id",
			Data:           p.qrCode},
	}

	return qrCode.Feed()
}

func (p *processQrCodeTest) iScanTheQRCode() error {
	// Generate qr signature
	qrCodeID, ok := p.qrCode["id"].(string)
	if !ok {
		return fmt.Errorf("invalid qr-code id")
	}

	qrSign := url.QueryEscape(utils.GenerateHMAC(qrCodeID, p.State.QRCode.Secret))

	p.apiTest.Method = http.MethodGet
	p.apiTest.URL = fmt.Sprintf("/api/v2/checkout/qr-codes/qr_%v_%s/process", p.qrCode["id"], qrSign)
	p.apiTest.SetHeader("Content-Type", "application/json")
	p.apiTest.SendRequest()

	return nil
}

func (p *processQrCodeTest) aPaymentTokenShouldBeGenerated() error {
	if err := p.apiTest.AssertStatusCode(302); err != nil {
		return err
	}

	location, err := p.apiTest.Response.Result().Location()
	if err != nil {
		return fmt.Errorf("no redirect location: %v", err)
	}

	p.paymentToken = location.Query().Get("token")
	if p.paymentToken == "" {
		return fmt.Errorf("no token is generated")
	}

	return nil
}

func (p *processQrCodeTest) iShouldBeRedirectedToThePaymentPageWithTheToken() error {
	location, err := p.apiTest.Response.Result().Location()
	if err != nil {
		return err
	}

	if !strings.Contains(p.State.QRCode.PaymentURL, location.Host) {
		return fmt.Errorf("incorrect redirect location: %s", location)
	}

	if location.Query().Get("token") != p.paymentToken {
		return fmt.Errorf("token mismatch in redirect URL")
	}

	return nil
}

func (p *processQrCodeTest) theTokenShouldBeValidForPayment() error {
	// Validate the token structure
	qrID, _, err := p.Module.Wallet.ValidatePaymentToken(context.Background(), p.paymentToken)
	if err != nil {
		return err
	}

	qrCodeID, ok := p.qrCode["id"].(string)
	if !ok {
		return fmt.Errorf("invalid qr-code id")
	}

	if qrID.String() != qrCodeID {
		return fmt.Errorf("token not associated with QR code")
	}

	return nil
}

func (p *processQrCodeTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			p.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := p.PersistDB.TruncateTable(ctx, p.Logger, []string{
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
	ctx.Step(`^A merchant is registered in the system$`, p.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^the merchant has an existing wallet$`, p.theMerchantHasAnExistingWallet)

	// QR Code payment processing
	ctx.Step(`^a valid QR code exists for the wallet$`, p.aValidQRCodeExistsForTheWallet)
	ctx.Step(`^I scan the QR code$`, p.iScanTheQRCode)
	ctx.Step(`^a payment token should be generated$`, p.aPaymentTokenShouldBeGenerated)
	ctx.Step(`^I should be redirected to the payment page with the token$`,
		p.iShouldBeRedirectedToThePaymentPageWithTheToken)
	ctx.Step(`^the token should be valid for payment$`, p.theTokenShouldBeValidForPayment)
}
