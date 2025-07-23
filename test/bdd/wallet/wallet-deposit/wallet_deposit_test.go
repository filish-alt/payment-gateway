package walletdeposit_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type walletDepositTest struct {
	test.Instance
	apiTest        src.ApiTest
	pgxSeeder      seed.DB
	user           map[string]any
	currency       dto.Currency
	paymentMethods []dto.PaymentMethod
	acc            string
	depositForm    struct {
		Amount              decimal.Decimal `json:"amount"`
		Currency            string          `json:"currency"`
		ReturnURL           string          `json:"return_url"`
		ThirdPartyPaymentID string          `json:"third_party_payment_id"`
		PaymentMethod       string          `json:"payment_method"`
	}
	initDeposit dto.InitDeposit
	response    interface{}
}

func TestWalletDeposit(t *testing.T) {
	w := &walletDepositTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	w.Instance = instance
	w.Logger.Named("wallet-deposit-test")
	w.pgxSeeder = &test.PgxSeeder{
		DB: w.Conn,
	}
	w.apiTest.InitializeServer(w.Server)
	w.apiTest.RunTest(t, "wallet deposit test",
		&src.TestOptions{
			Paths: []string{
				"feature/wallet_deposit.feature",
			},
		},
		w.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (w *walletDepositTest) InitializeScenario(ctx *godog.ScenarioContext) {
	// Background steps
	ctx.Step(`^The currency "([^"]*)" exist in the system$`, w.theCurrencyExistInTheSystem)
	ctx.Step(`^The following payment methods are available$`, w.theFollowingPaymentMethodsAreAvailable)
	ctx.Step(`^I am logged in with my SSO account$`, w.iAmLoggedInWithMySSOAccount)

	// Given steps
	ctx.Step(`^I have filled the wallet deposit form with:$`, w.iHaveFilledTheWalletDepositFormWith)

	// When steps
	ctx.Step(`^I send request to deposit to my wallet$`, w.iSendRequestToDepositToMyWallet)

	// Then steps
	ctx.Step(`^My wallet top-up should be initiated and confirmed successfully$`,
		w.myWalletTopUpShouldBeInitiatedAndConfirmedSuccessfully)
	ctx.Step(`^The payment status should be set to "([^"]*)"$`, w.thePaymentStatusShouldBeSetTo)
	ctx.Step(`^The system should return an error: "([^"]*)"$`, w.theSystemShouldReturnAnError)
	ctx.Step(`^The system should return validation error "([^"]*)"$`, w.theSystemShouldReturnValidationError)

	// Clean up after each scenario
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := w.PersistDB.TruncateTable(context.Background(), w.Logger,
			[]string{"users", "currencies", "payment_methods", "topup_payment_intents"})
		if err != nil {
			w.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		// reset test cases
		w.currency = dto.Currency{}
		w.paymentMethods = nil
		w.acc = ""
		w.initDeposit = dto.InitDeposit{}
		w.response = nil

		return ctx, nil
	})
}

// Background steps
func (w *walletDepositTest) theCurrencyExistInTheSystem(currency string) error {
	w.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "Ethiopian Birr",
		Code:   currency,
		Status: constant.StatusActive,
	}

	err := w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           w.currency,
	})
	if err != nil {
		w.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	return nil
}

func (w *walletDepositTest) theFollowingPaymentMethodsAreAvailable(paymentMethods *godog.Table) error {
	body, err := w.apiTest.ReadRows(paymentMethods, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &w.paymentMethods); err != nil {
		return fmt.Errorf("error unmarshaling payment methods: %w", err)
	}

	for i, pm := range w.paymentMethods {
		w.paymentMethods[i].ID = uuid.New()
		err = w.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_methods",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                w.paymentMethods[i].ID,
				"name":              constant.PaymentProvider(pm.Name),
				"label":             pm.Label,
				"status":            constant.Status(pm.Status),
				"logo":              pm.Logo,
				"web_support":       constant.StatusBool(pm.WebSupport),
				"bill_support":      constant.StatusBool(pm.BillSupport),
				"recurring_support": constant.StatusBool(pm.RecurringSupport),
				"payout_support":    constant.StatusBool(pm.PayoutSupport),
			},
		})

		if err != nil {
			w.Logger.Error(context.Background(),
				"error unable to seed test payment method", zap.Error(err))
			return err
		}
	}

	return nil
}

func (w *walletDepositTest) iAmLoggedInWithMySSOAccount() error {
	err := w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           w.user,
	})
	if err != nil {
		return err
	}

	user, ok := w.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	// Get access token for the user
	w.acc, err = sso.GetAccessTokenFor(user, &w.Platform.SSO)
	if err != nil {
		return err
	}

	return nil
}

// Given steps
func (w *walletDepositTest) iHaveFilledTheWalletDepositFormWith(deposit *godog.Table) error {
	body, err := w.apiTest.ReadRow(deposit, []src.Type{
		{
			Column: "amount",
			Kind:   src.Any,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &w.depositForm)
	if err != nil {
		return err
	}

	pmID := uuid.Nil

	for _, pm := range w.paymentMethods {
		if pm.Name == constant.PaymentProvider(w.depositForm.PaymentMethod) {
			pmID = pm.ID
		}
	}

	CurrencyID := uuid.Nil
	if w.currency.Code == w.depositForm.Currency {
		CurrencyID = w.currency.ID
	}

	w.initDeposit = dto.InitDeposit{
		ThirdPartyPaymentID: w.depositForm.ThirdPartyPaymentID,
		Amount:              w.depositForm.Amount,
		CurrencyID:          CurrencyID,
		ReturnURL:           w.depositForm.ReturnURL,
		PaymentMethod:       pmID,
	}

	return nil
}

// When steps
func (w *walletDepositTest) iSendRequestToDepositToMyWallet() error {
	requestBody := map[string]interface{}{
		"amount":                 w.initDeposit.Amount,
		"third_party_payment_id": w.initDeposit.ThirdPartyPaymentID,
		"currency_id":            w.initDeposit.CurrencyID,
		"return_url":             w.initDeposit.ReturnURL,
		"payment_method":         w.initDeposit.PaymentMethod,
	}

	w.apiTest.SetBodyMap(requestBody)
	w.apiTest.Method = http.MethodPost
	w.apiTest.URL = "/api/v2/user/deposit"
	w.apiTest.SetHeader("Content-Type", "application/json")
	w.apiTest.SetHeader("Authorization", "Bearer "+w.acc)

	w.apiTest.SendRequest()

	return nil
}

// Then steps
func (w *walletDepositTest) myWalletTopUpShouldBeInitiatedAndConfirmedSuccessfully() error {
	if err := w.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	return nil
}

func (w *walletDepositTest) thePaymentStatusShouldBeSetTo(expectedStatus string) error {
	userID, ok := w.user["sso_id"].(string)
	if !ok {
		return errors.New("invalid user id type")
	}

	rows, err := w.Conn.Query(context.Background(),
		`select status from topup_payment_intents where third_party_payment_id=$1 AND user_id=$2 LIMIT 1`,
		w.initDeposit.ThirdPartyPaymentID, userID)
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

	return w.apiTest.AssertEqual(status, expectedStatus)
}

func (w *walletDepositTest) theSystemShouldReturnAnError(expectedError string) error {
	if err := w.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return w.apiTest.AssertStringValueOnPathInResponse("error.message", expectedError)
}

func (w *walletDepositTest) theSystemShouldReturnValidationError(expectedError string) error {
	if err := w.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return w.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", expectedError)
}
