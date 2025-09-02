package awashbankcallback

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/awash"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"go.uber.org/zap"
)

type awashBankCallbackTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	payment   dto.InitPaymentIntent
	branch    dto.Branch
	currency  dto.Currency
	merchant  dto.Merchant
	paymentID uuid.UUID
	request   awash.CallbackPayload
	config    db.AddConfigRow
}

func TestAwashbankCallback(t *testing.T) {
	p := &awashBankCallbackTest{}
	instance, cleanDB := test.Initiate("../../../../../")
	p.Instance = instance
	p.Logger.Named("awash-bank-callback-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "awashBank callback test",
		&src.TestOptions{
			Paths: []string{
				"features/awash_bank_callback.feature",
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

func (p *awashBankCallbackTest) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := p.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           m,
	})
	if err != nil {
		return err
	}

	if _, err := p.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-9af62808-4978-48d4-abdd-88d7266005b8",
		MerchantID:  m.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	p.merchant = m

	_, tokenID, err := p.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	webHookSecret := p.Platform.Token.GenerateRandomKey()
	merchantKey := map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webHookSecret,
		"merchant_id":    p.merchant.ID,
		"status":         constant.StatusActive,
	}

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           merchantKey,
	})
	if err != nil {
		p.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	_, err = p.PersistDB.CreateAccounts(context.Background(), db.CreateAccountsParams{
		MerchantID:              p.merchant.ID,
		AssetAccountID:          "10001",
		LiabilityAccountID:      "20001",
		EquityAccountID:         "30001",
		RevenueAccountID:        "40001",
		ExpenseAccountID:        "50001",
		BankAccounts:            "10000023256",
		BankIn:                  "10000456477",
		BankOut:                 "10000w2345678",
		ReceivableAccount:       "100000647889",
		VatAccount:              "2000000145657",
		RetainedEarningsAccount: "4000036478",
		MerchantRevenue:         "400002354676",
		ReimbursementAccount:    "500000243545",
		GiftAccount:             "500002345678",
		OperationalCostAccount:  "500003245678",
		PgPayable:               "204567895678",
	})
	if err != nil {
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
		p.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))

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

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"label":                      "bank",
			"name":                       "AWASH",
			"logo":                       "https://www.awashbanksc.com/",
			"status":                     "ACTIVE",
			"web_support":                "YES",
			"bill_support":               "YES",
			"recurring_support":          "YES",
			"payout_support":             "YES",
			"require_payment_initiation": "YES",
		},
	})
	if err != nil {
		return err
	}

	if p.config, err = p.PersistDB.AddConfig(context.Background(), db.AddConfigParams{
		MinPayout:  decimal.NewFromInt(10),
		MaxPayout:  decimal.NewFromInt(1000000),
		Tax:        decimal.NewFromInt(10),
		Vat:        decimal.NewFromInt(10),
		ServiceFee: decimal.NewFromInt(5),
	}); err != nil {
		return err
	}

	return nil
}

func (p *awashBankCallbackTest) thereIsAProcessingPayment(paymentData *godog.Table) error {
	body, err := p.apiTest.ReadRow(paymentData, []src.Type{
		{
			Column: "amount",
			Kind:   src.Any,
		},
		{
			Column: "currency",
			Kind:   src.Any,
		},
		{
			Column: "split_bill",
			Kind:   src.Any,
		},
		{
			WithName: "customer",
			Columns: []string{
				"full_name",
				"phone_number",
				"email"},
			Kind: src.Object,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &p.payment)
	if err != nil {
		return err
	}

	p.payment.BranchID = p.branch.ID
	p.payment.CurrencyID = p.currency.ID
	cID := uuid.New()

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":           cID,
			"full_name":    p.payment.Customer.FullName,
			"phone_number": p.payment.Customer.PhoneNumber,
			"email":        p.payment.Customer.Email,
			"merchant_id":  p.merchant.ID,
		},
	})
	if err != nil {
		return err
	}

	pID := uuid.New()
	p.paymentID = pID

	wallet, err := p.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), p.merchant.ID)
	if err != nil {
		return err
	}

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     pID,
			"amount":                 p.payment.Amount,
			"currency_id":            p.payment.CurrencyID,
			"branch_id":              p.payment.BranchID,
			"customer_id":            cID,
			"merchant_id":            p.merchant.ID,
			"split_bill":             p.payment.SplitBill,
			"status":                 constant.StatusProcessing,
			"bill_ref_no":            p.payment.BillRefNO,
			"description":            p.payment.Description,
			"return_url":             p.payment.ReturnURL,
			"callback_url":           p.payment.CallBackURL,
			"payment_type":           constant.PaymentTypeOneTime,
			"third_party_payment_id": uuid.NewString(),
			"config_version":         1,
			"wallet_id":              wallet.ID,
		},
	})
	if err != nil {
		return err
	}

	return nil
}

func (p *awashBankCallbackTest) theCallbackConfirmationData(callback *godog.Table) error {
	body, err := p.apiTest.ReadRow(callback, []src.Type{
		{
			Column: "returnCode",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &p.request)
	if err != nil {
		return err
	}

	p.request.ExternalReference = p.paymentID.String()
	p.request.Amount = p.payment.Amount.InexactFloat64()

	b, err := json.Marshal(p.request)
	if err != nil {
		return err
	}

	p.apiTest.Body = string(b)

	return nil
}

func (p *awashBankCallbackTest) theBankSendCallbackForProcessingPayment() error {
	p.apiTest.URL = "/api/v2/providers/payment-intents/awashbank/confirm"
	p.apiTest.SetHeader("Content-Type", "application/json")
	p.apiTest.SendRequest()

	return nil
}

func (p *awashBankCallbackTest) theCallbackShouldFailed() error {
	return p.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (p *awashBankCallbackTest) theCallbackShouldSuccessful() error {
	return p.apiTest.AssertStatusCode(http.StatusOK)
}
func (p *awashBankCallbackTest) thePaymentShouldBe(PaymentStatus string) error {
	//get the payment intent and check it is succeeded
	pi, err := p.PersistDB.GetPaymentIntentDetail(context.Background(), db.GetPaymentIntentDetailParams{
		ID:         p.paymentID,
		MerchantID: sql.UUIDOrNull(p.merchant.ID),
	})
	if err != nil {
		return err
	}

	if err := p.apiTest.AssertEqual(pi.Status, db.PaymentStatus(PaymentStatus)); err != nil {
		return err
	}

	return p.apiTest.AssertStatusCode(http.StatusOK)
}

func (p *awashBankCallbackTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		p.apiTest.Method = http.MethodPost
		p.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	ctx.Step(`^A merchant is registered in the system$`, p.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^there is a processing payment:$`, p.thereIsAProcessingPayment)
	ctx.Step(`^the callback confirmation data:$`, p.theCallbackConfirmationData)
	ctx.Step(`^the banks send Callback for processing payment$`, p.theBankSendCallbackForProcessingPayment)
	ctx.Step(`^the callback should successful$`, p.theCallbackShouldSuccessful)
	ctx.Step(`^the callback should failed$`, p.theCallbackShouldFailed)
	ctx.Step(`^the payment should be "([^"]*)"$`, p.thePaymentShouldBe)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := p.PersistDB.TruncateTable(context.Background(), p.Logger,
			[]string{"call_backs", "transactions", "payment_intents",
				"currencies",
				"branches", "customers", "merchants", "wallets"})
		if err != nil {
			p.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
