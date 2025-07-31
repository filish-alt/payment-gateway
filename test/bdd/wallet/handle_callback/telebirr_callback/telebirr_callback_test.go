package telebirrcallback

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type telebirrCallBack struct {
	test.Instance
	apiTest     src.ApiTest
	pgxSeeder   seed.DB
	user        map[string]any
	initDeposit struct {
		Amount    decimal.Decimal `json:"amount"`
		ReturnURL string          `json:"return_url"`
	}
	currency        dto.Currency
	paymentID       uuid.UUID
	paymentMethodID uuid.UUID
	config          db.AddConfigRow
	userID          string
}

func TestTelebirrCallBack(t *testing.T) {
	p := &telebirrCallBack{user: map[string]any{
		"id":        uuid.NewString(),
		"sso_id":    "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		"wallet_id": "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
	}}
	instance, cleanDB := test.Initiate("../../../../../")
	p.Instance = instance
	p.Logger.Named("tele-birr-callback-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "tele-birr-callback-test",
		&src.TestOptions{
			Paths: []string{
				"feature/telebirr_callback.feature",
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
func (t *telebirrCallBack) aUserHasInitiatedAWalletDepositWithTheFollowingDetails(payment *godog.Table) error {
	body, err := t.apiTest.ReadRow(payment, []src.Type{
		{
			Column: "amount",
			Kind:   src.Any,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &t.initDeposit)
	if err != nil {
		t.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to init deposit model", zap.Error(err))

		return err
	}

	// create test user
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           t.user,
	})
	if err != nil {
		return err
	}

	// create test payment method
	t.paymentMethodID = uuid.New()
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                t.paymentMethodID,
			"name":              constant.Telebirr,
			"label":             "wallet",
			"status":            constant.StatusActive,
			"logo":              "telebirr.svg",
			"web_support":       constant.StatusBoolYes,
			"bill_support":      constant.StatusBoolYes,
			"recurring_support": constant.StatusBoolYes,
			"payout_support":    constant.StatusBoolYes,
		},
	})

	if err != nil {
		t.Logger.Error(context.Background(),
			"error unable to seed test payment method", zap.Error(err))
		return err
	}

	// create test currency
	t.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "Ethiopian Birr",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           t.currency,
	})
	if err != nil {
		t.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	t.paymentID = uuid.New()

	ssoID, ok := t.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso id not found in the user table")
	}

	t.userID = ssoID
	if err := t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "topup_payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":                t.paymentID,
			"user_id":           t.userID,
			"amount":            t.initDeposit.Amount,
			"currency_id":       t.currency.ID,
			"status":            constant.StatusProcessing,
			"payment_reason":    constant.PaymentReasonWALLETTOPUP,
			"return_url":        t.initDeposit.ReturnURL,
			"payment_method_id": t.paymentMethodID,
		},
	}); err != nil {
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

func (t *telebirrCallBack) telebirrSendsSuccessfullPaymentConfirmation() error {
	payload := telebirr.C2BNotification{
		NotifyURL:      t.State.TelebirrConfig.C2BWebCheckOut.NotifyURL,
		AppID:          t.State.TelebirrConfig.C2BWebCheckOut.MerchantAppID,
		MerchCode:      t.State.TelebirrConfig.C2BWebCheckOut.MerchantCode,
		MerchOrderID:   t.paymentID.String(),
		PaymentOrderID: uuid.NewString(),
		TotalAmount:    t.initDeposit.Amount.String(),
		TransID:        uuid.NewString(),
		TransCurrency:  "ETB",
		TradeStatus:    "Completed",
		TransEndTime:   "2021-09-01 12:00:00",
		Sign:           "some sign",
		SignType:       "",
		CallbackInfo:   t.paymentID.String(),
	}

	body, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	t.apiTest.Body = string(body)
	t.apiTest.URL = fmt.Sprintf("/api/v2/providers/telebirr/web/callBack/%v", t.paymentID)
	t.apiTest.Method = http.MethodPost
	t.apiTest.SetHeader("Content-Type", "application/json")
	t.apiTest.SendRequest()

	return nil
}

func (t *telebirrCallBack) theTopupPaymentIntentStatusShouldBeSucceeded() error {
	pi, err := t.PersistDB.GetTopupPaymentIntentByID(context.Background(), t.paymentID)
	if err != nil {
		return err
	}

	if err := t.apiTest.AssertEqual(pi.Status, db.PaymentStatus(constant.StatusSucceeded)); err != nil {
		return err
	}

	return t.apiTest.AssertStatusCode(http.StatusOK)
}

func (t *telebirrCallBack) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a user has initiated a wallet deposit with the following details:$`,
		t.aUserHasInitiatedAWalletDepositWithTheFollowingDetails)
	ctx.Step(`^telebirr sends successful payment confirmation$`,
		t.telebirrSendsSuccessfullPaymentConfirmation)
	ctx.Step(`^the top-up payment intent status should be succeeded$`,
		t.theTopupPaymentIntentStatusShouldBeSucceeded)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := t.PersistDB.TruncateTable(context.Background(), t.Logger,
			[]string{
				"topup_payment_intents",
				"currencies",
				"merchants",
				"users",
				"payment_methods",
			})
		if err != nil {
			t.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
