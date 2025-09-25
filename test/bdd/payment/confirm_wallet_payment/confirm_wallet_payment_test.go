package confirmwalletpayment

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/platform/hash"
	"paymentgateway/test"
	"strings"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type confirmWalletPaymentTest struct {
	test.Instance
	apiTest         src.ApiTest
	pgxSeeder       seed.DB
	user            map[string]any
	accessToken     string
	ssoID           string
	pin             string
	balance         int
	payment         dto.InitPaymentIntent
	branch          dto.Branch
	currency        dto.Currency
	merchant        dto.Merchant
	paymentID       uuid.UUID
	config          db.AddConfigRow
	paymentMethodID uuid.UUID
}

func TestConfirmWalletPayment(t *testing.T) {
	p := &confirmWalletPaymentTest{user: map[string]any{
		"id":        uuid.NewString(),
		"sso_id":    "dffd558e-63c6-4f94-a9ce-03d85f3c462a",
		"wallet_id": "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
	}}

	var ok bool

	p.ssoID, ok = p.user["sso_id"].(string)
	if !ok {
		t.Fatalf("sso_id is not a string")
	}

	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("confirm-wallet-payment-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "confirm wallet payment",
		&src.TestOptions{
			Paths: []string{
				"feature/confirm_wallet_payment.feature",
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

func (p *confirmWalletPaymentTest) aMerchantIsAlreadyRegisteredInTheSystemWithTheFollowingDetails(
	merchant *godog.Table) error {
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

func (p *confirmWalletPaymentTest) iHaveAValidUserAccountSecuredWithPIN(pin string) error {
	if err := p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           p.user,
	}); err != nil {
		return err
	}

	accessToken, err := sso.GetAccessTokenFor(p.ssoID, &p.Platform.SSO)
	if err != nil {
		return err
	}

	p.accessToken = accessToken

	pinHash, err := hash.HashingPassword(pin)
	if err != nil {
		return err
	}

	if err := p.PersistDB.SetUserPin(context.Background(), db.SetUserPinParams{
		SsoID:   p.ssoID,
		PinHash: sql.StringOrNull(pinHash),
	}); err != nil {
		return err
	}

	return p.PersistDB.AddPinToHistory(context.Background(), p.ssoID, pinHash, p.State.AuthConfig.TrackedPins)
}

func (p *confirmWalletPaymentTest) iHaveFilledInTheWalletPaymentRequestWithTheFollowingInformation(
	details *godog.Table) error {
	body, err := p.apiTest.ReadRow(details, []src.Type{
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

func (p *confirmWalletPaymentTest) MyInverseWalletAccountHasABalanceOf(balance int) error {
	p.balance = balance

	return nil
}
func (p *confirmWalletPaymentTest) iHaveSelectedTheInversePaymentMethod() error {
	p.paymentMethodID = uuid.New()
	if err := p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                p.paymentMethodID,
			"name":              constant.Wallet,
			"label":             "WALLET",
			"status":            constant.StatusActive,
			"logo":              "inverse.logo",
			"web_support":       constant.StatusBoolYes,
			"bill_support":      constant.StatusBoolYes,
			"recurring_support": constant.StatusBoolYes,
			"payout_support":    constant.StatusBoolYes,
		},
	}); err != nil {
		return err
	}

	return nil
}

func (p *confirmWalletPaymentTest) iHaveEnteredTheUserWalletPIN(pin string) error {
	p.pin = pin

	return nil
}

func (p *confirmWalletPaymentTest) iSendRequestToConfirmTheWalletPayment() error {
	body := url.Values{}

	pm, err := p.Persistence.PaymentMethod.GetPaymentMethodByDetail(context.Background(), constant.Wallet)
	if err != nil {
		return err
	}

	body.Set("pin", p.pin)
	body.Set("payment_method", pm.ID.String())
	formBody := body.Encode()
	p.apiTest.Body = formBody
	p.apiTest.SetHeader("Content-Type", "application/x-www-form-urlencoded")
	p.apiTest.SetHeader("Authorization", "Bearer "+p.accessToken)

	p.apiTest.Method = http.MethodPost
	p.apiTest.URL = "/api/v2/payment-intents/" + p.paymentID.String() + "/confirm"
	p.apiTest.SendRequest()

	return nil
}

func (p *confirmWalletPaymentTest) theWalletPaymentShouldBeConfirmedSuccessfully() error {
	if err := p.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	res := response.Response{}
	if err := p.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	return p.apiTest.AssertEqual(res.OK, true)
}

func (p *confirmWalletPaymentTest) thePaymentStatusShouldBeUpdatedTo(expectedStatus string) error {
	rows, err := p.Conn.Query(context.Background(),
		`select status from payment_intents where id=$1`,
		p.paymentID)
	if err != nil {
		return err
	}

	var status string
	for rows.Next() {
		err = rows.Scan(&status)
		if err != nil {
			return err
		}
	}

	return p.apiTest.AssertEqual(status, expectedStatus)
}

func (p *confirmWalletPaymentTest) theWalletPaymentRequestShouldBeFailed() error {
	if err := p.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	res := response.Response{}
	if err := p.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	return p.apiTest.AssertEqual(res.OK, false)
}

func (p *confirmWalletPaymentTest) theWalletPaymentRequestShouldFailWithStatusUnauthorized() error {
	if err := p.apiTest.AssertStatusCode(http.StatusUnauthorized); err != nil {
		return err
	}

	res := response.Response{}
	if err := p.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	return p.apiTest.AssertEqual(res.OK, false)
}

func (p *confirmWalletPaymentTest) iShouldGetErrorMessage(errMsg string) error {
	return p.apiTest.AssertStringValueOnPathInResponse("error.message", errMsg)
}

func (p *confirmWalletPaymentTest) iShouldSeeAnErrorMessageThatContains(errMsg string) error {
	res := response.Response{}
	if err := p.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	if exists := strings.Contains(res.Error.Message, errMsg); !exists {
		return fmt.Errorf("expected error message to contain %q, but got %q", errMsg, res.Error.Message)
	}

	return nil
}

func (p *confirmWalletPaymentTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		return ctx, nil
	})
	ctx.Step(`^a merchant is already registered in the system with the following details:$`,
		p.aMerchantIsAlreadyRegisteredInTheSystemWithTheFollowingDetails)
	ctx.Step(`^I have a valid user account secured with PIN "([^"]*)"$`, p.iHaveAValidUserAccountSecuredWithPIN)
	ctx.Step(`^I have filled in the wallet payment request with the following information:$`,
		p.iHaveFilledInTheWalletPaymentRequestWithTheFollowingInformation)
	ctx.Step(`^my Inverse wallet account has a balance of "(\d+)"$`, p.MyInverseWalletAccountHasABalanceOf)
	ctx.Step(`^I have selected the Inverse payment method$`, p.iHaveSelectedTheInversePaymentMethod)
	ctx.Step(`^I have entered the user wallet PIN "([^"]*)"$`, p.iHaveEnteredTheUserWalletPIN)
	ctx.Step(`^I send a request to confirm the wallet payment$`, p.iSendRequestToConfirmTheWalletPayment)
	ctx.Step(`^the wallet payment should be confirmed successfully$`, p.theWalletPaymentShouldBeConfirmedSuccessfully)
	ctx.Step(`^the payment status should be updated to "([^"]*)"$`, p.thePaymentStatusShouldBeUpdatedTo)
	ctx.Step(`^The wallet payment request should be Failed$`, p.theWalletPaymentRequestShouldBeFailed)
	ctx.Step(`^I should get error message "([^"]*)"$`, p.iShouldGetErrorMessage)
	ctx.Step(`^The wallet payment request should fail with status Unauthorized$`,
		p.theWalletPaymentRequestShouldFailWithStatusUnauthorized)
	ctx.Step(`^I should see an error message that contains "([^"]*)"$`, p.iShouldSeeAnErrorMessageThatContains)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		// Clean up after each scenario
		err := p.PersistDB.TruncateTable(context.Background(), p.Logger,
			[]string{"users", "payment_intents", "currencies", "branches",
				"merchant_keys", "customers", "merchants", "wallets"})
		if err != nil {
			p.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		p.accessToken = ""
		p.balance = 0
		p.currency = dto.Currency{}
		p.merchant = dto.Merchant{}
		p.payment = dto.InitPaymentIntent{}
		p.paymentID = uuid.Nil

		return ctx, nil
	})
}
