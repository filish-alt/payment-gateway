package validatecustomer

import (
	"context"
	"encoding/json"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type validateCustomerTest struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	payment       dto.InitPaymentIntent
	branch        dto.Branch
	currency      dto.Currency
	merchant      dto.Merchant
	paymentID     uuid.UUID
	paymentMethod selectedMethod
}

type selectedMethod struct {
	ID              uuid.UUID           `json:"id"`
	PaymentMethod   string              `json:"payment_method"`
	PaymentPlatform dto.PaymentPlatform `json:"payment_platform"`
	MethodType      string              `json:"method_type"`
	AccountNumber   string              `json:"account_number"`
	OTP             string              `json:"otp"`
}

func TestValidateCustomerConsent(t *testing.T) {
	p := &validateCustomerTest{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("validate-customer-consent-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "validate customer consent test",
		&src.TestOptions{
			Paths: []string{
				"feature/validate_customer.feature",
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

func (p *validateCustomerTest) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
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

	if _, err := p.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  p.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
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
	return nil
}

func (p *validateCustomerTest) iHavePendingPaymentRequest(priceDetail *godog.Table) error {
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
			"wallet_id":              wallet.ID,
		},
	})
	if err != nil {
		return err
	}

	return nil
}

func (p *validateCustomerTest) iHaveSelectPaymentMethodAndBank(param *godog.Table) error {
	body, err := p.apiTest.ReadRow(param, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &p.paymentMethod)
	if err != nil {
		return err
	}

	p.paymentMethod.ID = uuid.Nil
	if p.paymentMethod.PaymentMethod != "" {
		p.paymentMethod.ID = uuid.New()
		err = p.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_methods",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                p.paymentMethod.ID,
				"name":              p.paymentMethod.PaymentMethod,
				"label":             p.paymentMethod.MethodType,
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

	return nil
}

func (p *validateCustomerTest) iHaveEnterMyConsentToPay(consent *godog.Table) error {
	body, err := p.apiTest.ReadRow(consent, nil, true)
	if err != nil {
		return err
	}

	customerConsent := dto.ValidateCustomerConsent{}
	err = json.Unmarshal([]byte(body), &customerConsent)
	if err != nil {
		return err
	}
	customerConsent.PaymentMethodID = p.paymentMethod.ID

	b, err := json.Marshal(customerConsent)
	if err != nil {
		return err
	}
	p.apiTest.Body = string(b)
	return nil
}

func (p *validateCustomerTest) iSendRequestToVAlidateMyConsent() error {
	p.apiTest.URL = "/v2/payment-intents/" + p.paymentID.String() + "/validate-customer"
	p.apiTest.SetHeader("Content-Type", "application/json")
	p.apiTest.SendRequest()
	return nil
}

func (p *validateCustomerTest) myConsentShouldBeValidatedSuccessfully() error {
	return p.apiTest.AssertStatusCode(http.StatusOK)
}

func (p *validateCustomerTest) iShouldSeeErrorMessage(errMsg string) error {
	return p.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errMsg)
}

func (p *validateCustomerTest) myConsentShouldNotBeValidatedSuccessfully() error {
	return p.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (p *validateCustomerTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		p.apiTest.Method = http.MethodPost
		p.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^A merchant is registered in the system$`, p.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I have pending payment request$`, p.iHavePendingPaymentRequest)
	ctx.Step(`^I have Select Payment Method and Bank$`, p.iHaveSelectPaymentMethodAndBank)
	ctx.Step(`^I have enter my consent to pay$`, p.iHaveEnterMyConsentToPay)
	ctx.Step(`^I send request to validate my consent$`, p.iSendRequestToVAlidateMyConsent)
	ctx.Step(`^My Consent should be validated successfully$`, p.myConsentShouldBeValidatedSuccessfully)
	ctx.Step(`^I should see error message "([^"]*)"$`, p.iShouldSeeErrorMessage)
	ctx.Step(`^My Consent should not be validated successfully$`, p.myConsentShouldNotBeValidatedSuccessfully)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := p.Instance.PersistDB.TruncateTable(context.Background(), p.Instance.Logger,
			[]string{"payment_intents",
				"currencies", "branches", "merchant_keys", "customers", "merchants"})
		if err != nil {
			p.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
