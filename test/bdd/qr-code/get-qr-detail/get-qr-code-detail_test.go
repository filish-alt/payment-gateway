package getqrdetail

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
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

type getQrCodeDetailTest struct {
	test.Instance
	apiTest   src.ApiTest
	dropDb    func() error
	pgxSeeder seed.DB
	wallet    map[string]string
	merchant  dto.Merchant
	qrCode    map[string]any
}

func TestGetQRCodeDetail(t *testing.T) {
	g := &getQrCodeDetailTest{}

	g.Instance, g.dropDb = test.Initiate("../../../../")
	g.pgxSeeder = &test.PgxSeeder{
		DB: g.Conn,
	}
	g.apiTest.InitializeServer(g.Server)

	g.apiTest.RunTest(t, "get qr code detail test", &src.TestOptions{
		Paths: []string{
			"feature/get-qr-code-detail.feature",
		},
	}, g.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := g.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (g *getQrCodeDetailTest) aMerchantIsRegisteredInTheSystem(req *godog.Table) error {
	body, err := g.apiTest.ReadRow(req, nil, true)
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
		DB:   g.pgxSeeder,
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

	g.merchant, ok = pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	// Create main wallet for merchant
	merchantAccount, err := g.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      g.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: m.ID.String(),
			Name:          g.merchant.Name,
			Balance:       decimal.NewFromFloat(10000.00),
		})
	if err != nil {
		return err
	}

	if _, err := g.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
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

func (g *getQrCodeDetailTest) theMerchantHasAnExistingWallet(req *godog.Table) error {
	var err error

	g.wallet, err = g.apiTest.ReadRowToMapString(req)
	if err != nil {
		return err
	}

	// Create accounting account for the wallet
	account, err := g.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      g.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: g.merchant.ID.String(),
			Name:          g.wallet["name"],
			Balance:       decimal.NewFromFloat(1000.00),
		})
	if err != nil {
		return err
	}

	g.wallet["merchant_id"] = g.merchant.ID.String()
	g.wallet["wallet_id"] = account.Data.ID
	g.wallet["id"] = "cef6dd6d-9a45-4f76-b43c-db73561e6a14"

	wallet := seed.Seed{
		Name: "wallet",
		DB:   g.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "wallets",
			PrimaryKeyName: "id",
			Data:           g.wallet,
		},
	}

	if err := wallet.Feed(); err != nil {
		return err
	}

	return nil
}

func (g *getQrCodeDetailTest) aValidQRCodeExistsForTheWallet(data *godog.Table) error {
	body, err := g.apiTest.ReadRow(data, []src.Type{
		{Column: "amount", Kind: src.Number},
	}, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &g.qrCode); err != nil {
		return err
	}

	g.qrCode["wallet_id"] = g.wallet["id"]
	g.qrCode["id"] = uuid.NewString()

	qrCode := seed.Seed{
		Name: "qr_codes",
		DB:   g.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "qr_codes",
			PrimaryKeyName: "id",
			Data:           g.qrCode},
	}

	return qrCode.Feed()
}

func (g *getQrCodeDetailTest) iRequestDetailsForTheQRCode() error {
	qrCodeID, ok := g.qrCode["id"].(string)
	if !ok {
		return fmt.Errorf("invalid qr-code id")
	}

	token, err := g.Module.Wallet.GeneratePaymentToken(context.Background(), uuid.MustParse(qrCodeID))
	if err != nil {
		return err
	}

	g.apiTest.Method = http.MethodGet
	g.apiTest.URL = fmt.Sprintf("/api/v2/checkout/qr-codes/%v", token)
	g.apiTest.SendRequest()

	return nil
}

func (g *getQrCodeDetailTest) theResponseShouldContainQRCodeDetails(details *godog.Table) error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	expectedValues, err := g.apiTest.ReadRowsToMapString(details)
	if err != nil {
		return err
	}

	var response dto.QrCode
	if err := g.apiTest.UnmarshalResponseBodyPath("data", &response); err != nil {
		return err
	}

	for _, row := range expectedValues {
		field := row["field"]
		expectedValue := row["expected_value"]

		switch field {
		case "wallet":
			if response.Wallet.Name != expectedValue {
				return fmt.Errorf("expected wallet name %s, got %s", expectedValue, response.Wallet.Name)
			}
		case "amount":
			expectedAmount, err := decimal.NewFromString(expectedValue)
			if err != nil || !response.Amount.Equal(expectedAmount) {
				return fmt.Errorf("expected amount %s, got %s", expectedValue, response.Amount)
			}
		case "type":
			if response.Type != constant.QrCodeType(expectedValue) {
				return fmt.Errorf("expected qr type %s, got %s", expectedValue, response.Type)
			}
		case "merchant":
			if response.Wallet.Merchant.Name != expectedValue {
				return fmt.Errorf("expected merchant name %s, got %s", expectedValue, response.Wallet.Merchant.Name)
			}
		}
	}

	return nil
}

func (g *getQrCodeDetailTest) theRequestShouldFailWithError(errorMsg string) error {
	if err := g.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return g.apiTest.AssertStringValueOnPathInResponse("error.message", errorMsg)
}

func (g *getQrCodeDetailTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			g.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := g.PersistDB.TruncateTable(ctx, g.Logger, []string{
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
	ctx.Step(`^A merchant is registered in the system$`, g.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^the merchant has an existing wallet$`, g.theMerchantHasAnExistingWallet)

	// Get QR Code detail
	ctx.Step(`^a valid QR code exists for the wallet$`, g.aValidQRCodeExistsForTheWallet)
	ctx.Step(`^I request details for the QR code$`, g.iRequestDetailsForTheQRCode)
	ctx.Step(`^the response should contain QR code details$`, g.theResponseShouldContainQRCodeDetails)
	ctx.Step(`^the request should fail with "([^"]*)" error$`, g.theRequestShouldFailWithError)
}
