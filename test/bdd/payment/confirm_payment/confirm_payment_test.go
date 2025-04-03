package initpayment

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type confirmPaymentTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	payment   dto.InitPaymentIntent
	branch    dto.Branch
	currency  dto.Currency
	merchant  dto.Merchant
	paymentID uuid.UUID
	config    db.AddConfigRow
}

type selectedMethod struct {
	PaymentMethod   string              `json:"payment_method"`
	PaymentPlatform dto.PaymentPlatform `json:"payment_platform"`
	MethodType      string              `json:"method_type"`
	AccountNumber   string              `json:"account_number"`
	OTP             string              `json:"otp"`
}

func TestConfirmPayment(t *testing.T) {
	p := &confirmPaymentTest{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("confirm-payment-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "confirm payment",
		&src.TestOptions{
			Paths: []string{
				"feature/confirm_payment.feature",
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

func (p *confirmPaymentTest) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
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
	m.CallbackURL = "http://localhost:8080/callback"

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           m,
	})
	if err != nil {
		return err
	}

	if _, err := p.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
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
		p.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	_, err = p.PersistDB.Queries.CreateAccounts(context.Background(), db.CreateAccountsParams{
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
		p.Instance.Logger.Error(context.Background(),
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
		p.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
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

func (p *confirmPaymentTest) iHaveFilledPaymentRequestForm(priceDetail *godog.Table) error {
	body, err := p.apiTest.ReadRow(priceDetail, []src.Type{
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
	p.payment.CallBackURL = p.merchant.CallbackURL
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
			"status":                 constant.StatusPending,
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

func (p *confirmPaymentTest) iSendRequestToConfirmPayment() error {
	p.apiTest.Method = http.MethodPost
	p.apiTest.URL = "/v2/checkout/payment-intents/" + p.paymentID.String() + "/confirm"
	p.apiTest.SetHeader("Content-Type", "application/json")
	p.apiTest.SendRequest()
	return nil
}

func (p *confirmPaymentTest) myPaymentShouldBeConfirmedSuccessfully() error {
	return p.apiTest.AssertStatusCode(http.StatusOK)
}

func (p *confirmPaymentTest) thePaymentStatusShouldBeChangedTo(status string) error {
	payment, err := p.Instance.Conn.Query(context.Background(),
		`select status from payment_intents where id=$1`, p.paymentID)
	if err != nil {
		return err
	}
	var statusCode string
	for payment.Next() {
		err = payment.Scan(&statusCode)
		if err != nil {
			return err
		}
	}

	return p.apiTest.AssertEqual(statusCode, status)
}

func (p *confirmPaymentTest) iHaveSelectPaymentMethodAndBank(param *godog.Table) error {
	body, err := p.apiTest.ReadRow(param, nil, true)
	if err != nil {
		return err
	}

	selectedMethod := selectedMethod{}
	err = json.Unmarshal([]byte(body), &selectedMethod)
	if err != nil {
		return err
	}

	pID := uuid.Nil
	if selectedMethod.PaymentMethod != "" {
		pID = uuid.New()
		err = p.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_methods",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                pID,
				"name":              selectedMethod.PaymentMethod,
				"label":             selectedMethod.MethodType,
				"status":            constant.StatusActive,
				"logo":              "enat.logo",
				"web_support":       constant.StatusBoolYes,
				"bill_support":      constant.StatusBoolYes,
				"recurring_support": constant.StatusBoolYes,
				"payout_support":    constant.StatusBoolYes,
			},
		})
	}
	if err != nil {
		return err
	}
	payload := dto.ConfirmPaymentIntent{
		PaymentPlatform: selectedMethod.PaymentPlatform,
		PaymentMethod:   pID,
		AccountNumber:   selectedMethod.AccountNumber,
		OTP:             selectedMethod.OTP,
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	p.apiTest.Body = string(b)
	return nil
}

func (p *confirmPaymentTest) iShouldGetErrorMessage(errMsg string) error {
	return p.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errMsg)
}

func (p *confirmPaymentTest) thePaymentRequestShouldBeFailed() error {
	return p.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (p *confirmPaymentTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		p.apiTest.Method = http.MethodPost
		p.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^A merchant is registered in the system$`, p.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I have filled payment request form$`, p.iHaveFilledPaymentRequestForm)
	ctx.Step(`^I have Select Payment Method and Bank$`, p.iHaveSelectPaymentMethodAndBank)
	ctx.Step(`^I send request to confirm payment$`, p.iSendRequestToConfirmPayment)
	ctx.Step(`^My Payment should be confirmed successfully$`, p.myPaymentShouldBeConfirmedSuccessfully)
	ctx.Step(`^The Payment status should be changed to "([^"]*)"$`, p.thePaymentStatusShouldBeChangedTo)
	ctx.Step(`^I should get error message "([^"]*)"$`, p.iShouldGetErrorMessage)
	ctx.Step(`^The payment request should be Failed$`, p.thePaymentRequestShouldBeFailed)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := p.Instance.PersistDB.TruncateTable(context.Background(), p.Instance.Logger,
			[]string{"payment_intents",
				"currencies", "branches", "merchant_keys", "customers", "merchants", "wallets"})
		if err != nil {
			p.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
