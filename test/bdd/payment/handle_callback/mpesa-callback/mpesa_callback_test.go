package mpesacallback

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

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type mpesaCallBack struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	merchant      dto.Merchant
	payment       dto.InitPaymentIntent
	currency      dto.Currency
	branch        dto.Branch
	paymentID     uuid.UUID
	paymentMethod dto.PaymentMethod
	config        db.AddConfigRow
}

func TestMpesaCallBack(t *testing.T) {
	p := &mpesaCallBack{}
	instance, cleanDB := test.Initiate("../../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("get-payment-detail-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "get-payment-detail detail",
		&src.TestOptions{
			Paths: []string{
				"feature/mpesa_callback.feature",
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
func (t *mpesaCallBack) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := t.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &t.merchant)
	if err != nil {
		t.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}

	t.merchant.ID = uuid.New()
	if err := t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           t.merchant,
	}); err != nil {
		return err
	}

	if _, err := t.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  t.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	_, err = t.PersistDB.Queries.CreateAccounts(context.Background(), db.CreateAccountsParams{
		MerchantID:              t.merchant.ID,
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
	_, tokenID, err := t.Platform.Token.CreatePasetoToken(t.merchant.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}
	webHookSecret := t.Platform.Token.GenerateRandomKey()
	merchantKey := map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webHookSecret,
		"merchant_id":    t.merchant.ID,
		"status":         constant.StatusActive,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           merchantKey,
	})
	if err != nil {
		t.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	//test currency data
	t.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           t.currency,
	})
	if err != nil {
		t.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	if err := t.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: t.merchant.ID.String(),
		DomainID:   t.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}
	//seed test branch data
	t.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         t.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           t.branch,
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}
	t.paymentMethod = dto.PaymentMethod{
		ID:    uuid.New(),
		Label: "mpesaWallet",
		Name:  constant.MPesa,
		Logo:  "mpesa",
		// Status: dto.StatusBoolYES,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    t.paymentMethod.ID,
			"label": t.paymentMethod.Label,
			"name":  t.paymentMethod.Name,
			"logo":  t.paymentMethod.Logo,
		},
	})
	if err != nil {
		t.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	if t.config, err = t.PersistDB.AddConfig(context.Background(), db.AddConfigParams{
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

func (t *mpesaCallBack) mpesaSendsSuccessfullPaymentConfirmation() error {
	payload := dto.Envelope{
		Envelope: dto.EnvelopeBody{
			Body: dto.Body{
				StkCallback: dto.StkCallback{
					MerchantRequestID: uuid.NewString(),
					CheckoutRequestID: uuid.NewString(),
					ResultCode:        0,
					ResultDesc:        "Successful payment confirmation",
					CallbackMetadata:  dto.CallbackMetadata{},
				},
			},
		},
	}
	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	t.apiTest.Body = string(body)
	t.apiTest.URL = fmt.Sprintf("/v2/mpesa/callback/%v", t.paymentID)
	t.apiTest.Method = http.MethodPost
	t.apiTest.SetHeader("Content-Type", "application/json")
	t.apiTest.SendRequest()
	return nil
}

func (t *mpesaCallBack) theMerchantCreatesPaymentWithTheFollowingDetails(payment *godog.Table) error {
	body, err := t.apiTest.ReadRow(payment, []src.Type{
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

	err = json.Unmarshal([]byte(body), &t.payment)
	if err != nil {
		return err
	}

	t.payment.BranchID = t.branch.ID
	t.payment.CurrencyID = t.currency.ID
	cID := uuid.New()

	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":           cID,
			"full_name":    t.payment.Customer.FullName,
			"phone_number": t.payment.Customer.PhoneNumber,
			"email":        t.payment.Customer.Email,
			"merchant_id":  t.merchant.ID,
		},
	})
	if err != nil {
		return err
	}

	pID := uuid.New()
	t.paymentID = pID
	t.payment.Customer.ID = cID
	wallet, err := t.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), t.merchant.ID)
	if err != nil {
		return err
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     pID,
			"amount":                 t.payment.Amount,
			"currency_id":            t.payment.CurrencyID,
			"branch_id":              t.payment.BranchID,
			"customer_id":            cID,
			"merchant_id":            t.merchant.ID,
			"split_bill":             t.payment.SplitBill,
			"status":                 constant.StatusProcessing,
			"bill_ref_no":            t.payment.BillRefNO,
			"description":            t.payment.Description,
			"return_url":             t.payment.ReturnURL,
			"callback_url":           t.payment.CallBackURL,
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

func (t *mpesaCallBack) thePaymentIntentStatusCouldBeSuccededAndTransactionMustBeCompleted() error {
	if err := t.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	pi, err := t.Instance.PersistDB.Queries.GetPaymentIntentDetail(context.Background(), db.GetPaymentIntentDetailParams{
		ID:         t.paymentID,
		MerchantID: sql.UUIDOrNull(t.merchant.ID),
	})
	if err != nil {
		return err
	}
	if constant.Status(pi.Status) != constant.StatusSucceeded {
		return fmt.Errorf("payment status code should be %v", constant.StatusSucceeded)
	}
	return nil
}

func (t *mpesaCallBack) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant has been registered in the system:$`,
		t.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^mpesa sends successful payment confirmation$`,
		t.mpesaSendsSuccessfullPaymentConfirmation)
	ctx.Step(`^the merchant creates payment with the following details:$`,
		t.theMerchantCreatesPaymentWithTheFollowingDetails)
	ctx.Step(`^the payment intent Status could be succeeded and transaction must be completed$`,
		t.thePaymentIntentStatusCouldBeSuccededAndTransactionMustBeCompleted)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := t.Instance.PersistDB.TruncateTable(context.Background(), t.Instance.Logger,
			[]string{"transactions",
				"payment_intents",
				"currencies",
				"branches",
				"merchant_keys",
				"customers",
				"merchants",
				"wallets",
			})
		if err != nil {
			t.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
