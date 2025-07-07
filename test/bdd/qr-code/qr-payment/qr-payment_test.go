package qrpayment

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
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type qrPaymentTest struct {
	test.Instance
	apiTest   src.ApiTest
	dropDb    func() error
	pgxSeeder seed.DB
	merchant  dto.Merchant
	wallet    map[string]string
	qrCode    map[string]interface{}
	payment   dto.QRPayment
}

func TestQRPayment(t *testing.T) {
	q := &qrPaymentTest{}

	q.Instance, q.dropDb = test.Initiate("../../../../")
	q.pgxSeeder = &test.PgxSeeder{
		DB: q.Conn,
	}
	q.apiTest.InitializeServer(q.Server)
	q.apiTest.RunTest(t, "qr payment test", &src.TestOptions{
		Paths: []string{
			"feature/qr-payment.feature",
		},
	}, q.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := q.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (q *qrPaymentTest) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := q.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	merchantSeed := seed.Seed{
		Name: "merchant",
		DB:   q.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := merchantSeed.Feed(); err != nil {
		return err
	}

	pgxData, ok := merchantSeed.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	q.merchant, ok = pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	// Create main wallet for merchant
	merchantAccount, err := q.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      q.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: m.ID.String(),
			Name:          q.merchant.Name,
			Balance:       decimal.NewFromFloat(10000.00),
		})
	if err != nil {
		return err
	}

	if _, err := q.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    merchantAccount.Data.ID,
		MerchantID:  m.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	if err := q.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data: dto.Currency{
			ID:     uuid.New(),
			Name:   "ETB",
			Code:   "ETB",
			Status: constant.StatusActive,
		},
	}); err != nil {
		return err
	}

	return nil
}

func (q *qrPaymentTest) theMerchantHasAnExistingWallet(wallet *godog.Table) error {
	var err error

	q.wallet, err = q.apiTest.ReadRowToMapString(wallet)
	if err != nil {
		return err
	}

	// Create accounting account for the wallet
	account, err := q.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      q.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: q.merchant.ID.String(),
			Name:          q.wallet["name"],
			Balance:       decimal.NewFromFloat(1000.00),
		})
	if err != nil {
		return err
	}

	q.wallet["merchant_id"] = q.merchant.ID.String()
	q.wallet["wallet_id"] = account.Data.ID
	q.wallet["id"] = uuid.New().String()

	walletSeed := seed.Seed{
		Name: "wallet",
		DB:   q.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "wallets",
			PrimaryKeyName: "id",
			Data:           q.wallet,
		},
	}

	return walletSeed.Feed()
}

func (q *qrPaymentTest) aValidQRCodeExistsForTheWallet(qrCode *godog.Table) error {
	body, err := q.apiTest.ReadRow(qrCode, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &q.qrCode); err != nil {
		return err
	}

	q.qrCode["wallet_id"] = q.wallet["id"]
	q.qrCode["id"] = uuid.New().String()
	q.qrCode["status"] = string(constant.StatusActive)
	q.qrCode["expires_at"] = time.Now().Add(24 * time.Hour).Format(time.RFC3339)

	qrCodeSeed := seed.Seed{
		Name: "qr_codes",
		DB:   q.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "qr_codes",
			PrimaryKeyName: "id",
			Data:           q.qrCode,
		},
	}

	return qrCodeSeed.Feed()
}

func (q *qrPaymentTest) iSubmitAPaymentWithDetails(payment *godog.Table) error {
	body, err := q.apiTest.ReadRow(payment, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &q.payment); err != nil {
		return err
	}

	qrCodeID, ok := q.qrCode["id"].(string)
	if !ok {
		return fmt.Errorf("invalid qr-code id")
	}
	// Generate payment token
	token, err := q.Module.Wallet.GeneratePaymentToken(context.Background(), uuid.MustParse(qrCodeID))
	if err != nil {
		return err
	}

	q.apiTest.Method = http.MethodPost
	q.apiTest.URL = "/api/v2/checkout/qr-codes/" + token + "/pay"
	q.apiTest.SetHeader("Content-Type", "application/json")
	q.apiTest.Body = body
	q.apiTest.SendRequest()

	return nil
}

func (q *qrPaymentTest) thePaymentShouldBeProcessedSuccessfully() error {
	if err := q.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	var response dto.PaymentIntent
	if err := q.apiTest.UnmarshalResponseBodyPath("data", &response); err != nil {
		return err
	}

	if response.Status != constant.StatusPending {
		return fmt.Errorf("expected payment status %s, got %s", constant.StatusPending, response.Status)
	}

	return nil
}

func (q *qrPaymentTest) anExpiredQRCodeExists(qrCode *godog.Table) error {
	body, err := q.apiTest.ReadRow(qrCode, []src.Type{
		{Column: "amount", Kind: src.Number},
	}, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &q.qrCode); err != nil {
		return err
	}

	q.qrCode["wallet_id"] = q.wallet["id"]
	q.qrCode["id"] = uuid.New().String()

	qrCodeSeed := seed.Seed{
		Name: "qr_codes",
		DB:   q.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "qr_codes",
			PrimaryKeyName: "id",
			Data:           q.qrCode,
		},
	}

	return qrCodeSeed.Feed()
}

func (q *qrPaymentTest) thePaymentShouldFailWithError(errorMsg string) error {
	if err := q.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return q.apiTest.AssertStringValueOnPathInResponse("error.message", errorMsg)
}

func (q *qrPaymentTest) thePaymentShouldFailWithFieldError(errorMsg string) error {
	if err := q.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return q.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errorMsg)
}

func (q *qrPaymentTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			q.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := q.PersistDB.TruncateTable(ctx, q.Logger, []string{
			"transactions",
			"qr_codes",
			"wallets",
			"merchants",
		}); err != nil {
			return ctx, err
		}

		q.qrCode = nil

		return ctx, nil
	})

	// Setup steps
	ctx.Step(`^A merchant is registered in the system$`, q.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^the merchant has an existing wallet$`, q.theMerchantHasAnExistingWallet)
	ctx.Step(`^a valid QR code exists for the wallet$`, q.aValidQRCodeExistsForTheWallet)
	ctx.Step(`^an expired QR code exists$`, q.anExpiredQRCodeExists)

	// Payment processing
	ctx.Step(`^I submit a payment with details$`, q.iSubmitAPaymentWithDetails)
	ctx.Step(`^the payment should be processed successfully$`, q.thePaymentShouldBeProcessedSuccessfully)
	ctx.Step(`^the payment should fail with "([^"]*)" error$`, q.thePaymentShouldFailWithError)
	ctx.Step(`^the payment should fail with field "([^"]*)" error$`, q.thePaymentShouldFailWithFieldError)
}
