package payout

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

type payout struct {
	test.Instance
	apiTest              src.ApiTest
	pgxSeeder            seed.DB
	merchant             dto.Merchant
	merchantAccount      *accounting_client.AccountResponse
	merchantBankAccounts dto.MerchantBankAccount
	payout               db.Payout
	paymentMethod        dto.PaymentMethod
}

func TestPayout(t *testing.T) {
	p := &payout{}
	instance, cleanDB := test.Initiate("../../../")
	p.Instance = instance
	p.Instance.Logger.Named("payout-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "payout test",
		&src.TestOptions{
			Paths: []string{
				"feature/payout.feature",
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
func (p *payout) theMerchantHasAnActiveAccountAndABalance(account *godog.Table) error {
	body, err := p.apiTest.ReadRow(account, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &p.merchantBankAccounts)
	if err != nil {
		return err
	}

	pm, err := p.apiTest.ReadCellString(account, "account")
	if err != nil {
		return err
	}

	p.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    pm,
		Name:                     constant.PaymentProvider(pm),
		Logo:                     pm + "LOGO",
		RequirePaymentInitiation: constant.StatusBoolNO,
	}

	err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    p.paymentMethod.ID,
			"label": p.paymentMethod.Label,
			"name":  p.paymentMethod.Name,
			"logo":  p.paymentMethod.Logo,
		},
	})
	if err != nil {
		return err
	}

	p.merchantBankAccounts.ID = uuid.New()
	p.merchantBankAccounts.Merchant = dto.Merchant{ID: p.merchant.ID}
	p.merchantBankAccounts.DefaultAccount = constant.StatusBoolYes
	p.merchantBankAccounts.BankID = p.paymentMethod.ID

	return p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_bank_accounts",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":              p.merchantBankAccounts.ID,
			"status":          p.merchantBankAccounts.Status,
			"bank_id":         p.merchantBankAccounts.BankID,
			"account_number":  p.merchantBankAccounts.AccountNumber,
			"merchant_id":     p.merchantBankAccounts.Merchant.ID,
			"default_account": p.merchantBankAccounts.DefaultAccount,
		}})
}

func (p *payout) theFollowingRegisteredMerchants(merchant *godog.Table) error {
	body, err := p.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &p.merchant)
	if err != nil {
		p.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}

	p.merchant.ID = uuid.New()
	if err = p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           p.merchant,
	}); err != nil {
		return err
	}
	p.merchantAccount, err = p.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      p.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: p.merchant.ID.String(),
			Name:          p.merchant.Name,
			Balance:       decimal.NewFromFloat(5.00),
		})
	if err != nil {
		return err
	}

	if _, err := p.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    p.merchantAccount.Data.ID,
		MerchantID:  p.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	return nil
}

func (p *payout) thePayoutIsInitiatedByACronJob() error {
	p.Module.PayOut.Payout(context.Background())
	row := p.Conn.QueryRow(context.Background(),
		`select 
    id,
    paid_to,
    amount,
    status,
    provider_trans_id,
    call_back_url,
    reason_failed,
    transaction_id,
    created_at,
    updated_at 
from payouts`)

	return row.Scan(
		&p.payout.ID,
		&p.payout.PaidTo,
		&p.payout.Amount,
		&p.payout.Status,
		&p.payout.ProviderTransID,
		&p.payout.CallBackUrl,
		&p.payout.ReasonFailed,
		&p.payout.TransactionID,
		&p.payout.CreatedAt,
		&p.payout.UpdatedAt,
	)

}

func (p *payout) thePayoutIsSuccessful() error {
	payout, err := p.PersistDB.GetPayOut(context.Background(), p.payout.ID)
	if err != nil {
		return err
	}

	return p.apiTest.AssertEqual(payout.Status, db.PaymentStatus(constant.StatusSucceeded))
}

func (p *payout) thePayoutIsSuccessfullyProcessedByThePaymentProvider() error {
	payout, err := p.PersistDB.GetPayOut(context.Background(), p.payout.ID)
	if err != nil {
		return err
	}

	if err := p.apiTest.AssertEqual(payout.Status, db.PaymentStatus(constant.StatusProcessing)); err != nil {
		return err
	}

	payoutRes := BindPayoutCallBack(p.payout.ID.String(),
		"telebirr.PayoutResult", "0", "Process service request successfully.")
	p.apiTest.Body = payoutRes

	p.apiTest.URL = fmt.Sprintf("/v2/payout/callbacks/%s", p.payout.ID)
	p.apiTest.Method = http.MethodPost
	p.apiTest.SetHeader("Content-Type", "text/xml")

	// send the request
	p.apiTest.SendRequest()

	return nil
}

func (p *payout) thePayoutIsFailedToBeProcessedByThePaymentProvider() error {
	payout, err := p.PersistDB.GetPayOut(context.Background(), p.payout.ID)
	if err != nil {
		return err
	}

	if err := p.apiTest.AssertEqual(payout.Status, db.PaymentStatus(constant.StatusProcessing)); err != nil {
		return err
	}

	payoutRes := BindPayoutCallBack(p.payout.ID.String(),
		"telebirr.PayoutResult", "1", "Service request failed.")
	p.apiTest.Body = payoutRes

	p.apiTest.URL = fmt.Sprintf("/v2/payout/callbacks/%s", p.payout.ID)
	p.apiTest.Method = http.MethodPost
	p.apiTest.SetHeader("Content-Type", "text/xml")

	// send the request
	p.apiTest.SendRequest()

	return nil
}

func (p *payout) thePayoutIsFailed() error {
	payout, err := p.PersistDB.GetPayOut(context.Background(), p.payout.ID)
	if err != nil {
		return err
	}

	return p.apiTest.AssertEqual(payout.Status, db.PaymentStatus(constant.StatusFailed))
}

func (p *payout) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^the merchant has an active Account and a balance$`, p.theMerchantHasAnActiveAccountAndABalance)
	ctx.Step(`^the following registered merchants:$`, p.theFollowingRegisteredMerchants)
	ctx.Step(`^the payout is initiated by a cron job$`, p.thePayoutIsInitiatedByACronJob)
	ctx.Step(`^the payout is successful$`, p.thePayoutIsSuccessful)
	ctx.Step(`^the payout is failed$`, p.thePayoutIsFailed)
	ctx.Step(`^the payout is failed to be processed by the payment provider$`,
		p.thePayoutIsFailedToBeProcessedByThePaymentProvider)
	ctx.Step(`^the payout is successfully processed by the payment provider$`,
		p.thePayoutIsSuccessfullyProcessedByThePaymentProvider)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := p.Instance.PersistDB.TruncateTable(context.Background(), p.Instance.Logger,
			[]string{"payouts",
				"merchant_bank_accounts", "merchants", "wallets"})
		if err != nil {
			p.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}

func BindPayoutCallBack(OriginatorConversationID, resultType, ResultCode, ResultDesc string) string {
	return fmt.Sprintf(result,
		OriginatorConversationID,
		resultType,
		ResultCode,
		ResultDesc,
	)
}

const result = `
<?xml version="1.0" encoding="UTF-8"?>
<soapenv:Envelope
	xmlns:soapenv="http://schemas.xmlsoap.org/soap/envelope/">
	<soapenv:Body>
		<api:Result
			xmlns:api="http://cps.huawei.com/cpsinterface/api_resultmgr"
			xmlns:res="http://cps.huawei.com/cpsinterface/result"
			xmlns:com="http://cps.huawei.com/cpsinterface/common">
			<res:Header>
				<res:Version>1.0</res:Version>
				<res:OriginatorConversationID>%s</res:OriginatorConversationID>
				<res:ConversationID>AG_20230926_70206c8f7159044ff052</res:ConversationID>
			</res:Header>
			<res:Body>
				<res:ResultType>%s</res:ResultType>
				<res:ResultCode>%s</res:ResultCode>
				<res:ResultDesc>%s</res:ResultDesc>
				<res:TransactionResult>
					<res:TransactionID>AIQ2SGVLHE</res:TransactionID>
					<res:ResultParameters>
						<res:ResultParameter>
							<com:Key>TransactionStatus</com:Key>
							<com:Value>Completed</com:Value>
						</res:ResultParameter>
						<res:ResultParameter>
							<com:Key>TransactionID</com:Key>
							<com:Value>AIQ2SGVLHE</com:Value>
						</res:ResultParameter>
						<res:ResultParameter>
							<com:Key>Balance</com:Key>
							<com:Value>625434.07</com:Value>
						</res:ResultParameter>
						<res:ResultParameter>
							<com:Key>DebitBalance</com:Key>
							<com:Value/>
						</res:ResultParameter>
						<res:ResultParameter>
							<com:Key>CreditBalance</com:Key>
							<com:Value>{
								"total":[
									{
										"amount":"266.29",
										"currency":"ETB"
									}
									],"list":[
										{
											"amount":"0.00",
											"accountno":"100000000581108956",
											"currency":"ETB",
											"accounttypename":"Customer Incentive Account"
										},
										{
											"amount":"266.29",
											"accountno":"100000000581108949",
											"currency":"ETB",
											"accounttypename":"Customer E-Money Account"
										}
										]
									}</com:Value>
						</res:ResultParameter>
					</res:ResultParameters>
				</res:TransactionResult>
				<res:ReferenceData>
					<res:ReferenceItem>
						<com:Key>Remarks</com:Key>
						<com:Value>Cash Out</com:Value>
					</res:ReferenceItem>
				</res:ReferenceData>
			</res:Body>
		</api:Result>
	</soapenv:Body>
</soapenv:Envelope>`
