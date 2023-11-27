package enatbankcallback

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"

	"go.uber.org/zap"
)

type enatbankCallbackTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	payment   dto.InitPaymentIntent
	branch    dto.Branch
	currency  dto.Currency
	merchant  dto.Merchant
	paymentID uuid.UUID
}

func TestEnatbankCallback(t *testing.T) {
	p := &enatbankCallbackTest{}
	instance, cleanDB := test.Initiate("../../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("enat-bank-callback-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "enatBank callback test",
		&src.TestOptions{
			Paths: []string{
				"features/enat_bank_callback.feature",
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

func (p *enatbankCallbackTest) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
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
	p.merchant = m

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
	return nil
}

func (p *enatbankCallbackTest) thereIsAProcessingPayment(paymentData *godog.Table) error {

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

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_intents",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":           pID,
			"amount":       p.payment.Amount,
			"currency_id":  p.payment.CurrencyID,
			"branch_id":    p.payment.BranchID,
			"customer_id":  cID,
			"merchant_id":  p.merchant.ID,
			"split_bill":   p.payment.SplitBill,
			"status_code":  constant.StatusPending,
			"bill_ref_no":  p.payment.BillRefNO,
			"description":  p.payment.Description,
			"return_url":   p.payment.ReturnURL,
			"callback_url": p.payment.CallBackURL,
			"payment_type": constant.PaymentTypeOneTime,
		},
	})
	if err != nil {
		return err
	}

	return nil
}

func (p *enatbankCallbackTest) theCallbackConfirmationData(callback *godog.Table) error {
	body, err := p.apiTest.ReadRow(callback, []src.Type{}, true)
	if err != nil {
		return err
	}
	p.apiTest.Body = body
	return nil
}

func (p *enatbankCallbackTest) theBankSendCallbackForProcessingPayment() error {
	p.apiTest.URL = "/v2/payment-intents/enatbank/confirm"
	p.apiTest.SetHeader("Content-Type", "application/json")
	p.apiTest.SendRequest()
	return nil
}

func (s *enatbankCallbackTest) theCallbackShouldSuccessful() error {
	return s.apiTest.AssertStatusCode(http.StatusOK)
}
func (s *enatbankCallbackTest) thePaymentShouldBe(PaymentStatus string) error {

	//get the payment intent and check it is succeeded
	response := enatbank.EBSubscriptionConfirmationForSystem{}
	err := s.apiTest.UnmarshalResponseBodyPath("data", &response)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal callback response")
		s.Instance.Logger.Error(context.Background(),
			"unable to unmarshal callback response", zap.Error(er))
		return err
	}

	payment, err := s.PersistDB.GetPaymentIntentDetail(context.Background(), db.GetPaymentIntentDetailParams{
		ID: response.AcknowledgementID,
	})
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to get payment intent by id")
		s.Instance.Logger.Error(context.Background(),
			"unable to get payment intent by id", zap.Error(er))
		return err
	}
	return s.apiTest.AssertEqual(payment.Status, PaymentStatus)
}

func (p *enatbankCallbackTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		p.apiTest.Method = http.MethodPost
		p.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})

	ctx.Step(`^A merchant is registered in the system$`, p.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^there is a processing payment:$`, p.thereIsAProcessingPayment)
	ctx.Step(`^the callback confirmation data:$`, p.theCallbackConfirmationData)
	ctx.Step(`^the banks send Callback for processing payment$`, p.theBankSendCallbackForProcessingPayment)
	ctx.Step(`^the callback should successful$`, p.theCallbackShouldSuccessful)
	ctx.Step(`^the payment should be "([^"]*)"$`, p.thePaymentShouldBe)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := p.Instance.PersistDB.TruncateTable(context.Background(), p.Instance.Logger,
			[]string{"call_backs", "transactions", "payment_intents",
				"currencies",
				"branches", "customers", "merchants"})
		if err != nil {
			p.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
