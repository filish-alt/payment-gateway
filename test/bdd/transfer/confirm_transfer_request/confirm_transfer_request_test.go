package confirmtransferrequest

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type confirmTransferRequest struct {
	test.Instance
	apiTest     src.ApiTest
	dropDb      func() error
	pgxSeeder   seed.DB
	user        map[string]any
	acc         string
	merchant    seed.Seed
	banks       []seed.Seed
	merchantKey seed.Seed
	token       string
	transfers   []struct {
		Method string
		seed   seed.Seed
	}
	id uuid.UUID
}

func TestConfirmTransferRequest(t *testing.T) {
	c := &confirmTransferRequest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	c.Instance, c.dropDb = test.Initiate("../../../../")
	c.pgxSeeder = &test.PgxSeeder{
		DB: c.Conn,
	}
	c.apiTest.InitializeServer(c.Server)
	c.apiTest.RunTest(t, "confirm transfer request test", &src.TestOptions{
		Paths: []string{
			"feature/confirm_transfer_request.feature",
		},
	}, c.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := c.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (c *confirmTransferRequest) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := c.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	c.merchant = seed.Seed{
		Name: "merchant",
		DB:   c.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := c.merchant.Feed(); err != nil {
		return err
	}

	merchantAccount, err := c.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      c.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: m.ID.String(),
			Name:          c.merchant.Name,
			Balance:       decimal.NewFromFloat(10000.00),
		})
	if err != nil {
		return err
	}

	if _, err := c.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    merchantAccount.Data.ID,
		MerchantID:  m.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	token, tokenID, err := c.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	c.merchantKey = seed.Seed{
		Name: "merchant_keys",
		DB:   c.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchant_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":             uuid.New(),
				"token_id":       tokenID,
				"webhook_secret": c.Platform.Token.GenerateRandomKey(),
				"merchant_id":    m.ID,
				"status":         constant.StatusActive,
			},
		},
	}

	if err = c.merchantKey.Feed(); err != nil {
		c.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	c.token = token

	return c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	})
}

func (c *confirmTransferRequest) aRegisteredTranferIsAvailable(arg1 *godog.Table) error {
	body, err := c.apiTest.ReadRows(arg1, []src.Type{
		{
			Column: "transfer_amount",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	var requestBody []dto.CreateTransfer

	err = json.Unmarshal([]byte(body), &requestBody)
	if err != nil {
		return err
	}

	merchant, ok := c.merchant.Data.(test.PgxSeederTable).Data.(dto.Merchant)
	if !ok {
		return errors.New("invalid Merchant data")
	}

	for _, v := range requestBody {
		for _, b := range c.banks {
			bank, ok := b.Data.(test.PgxSeederTable).Data.(dto.PaymentMethod)
			if !ok {
				return fmt.Errorf("%v is not a valid supported bank", b.Data)
			}

			if string(bank.Name) == v.BankIdentifier {
				transfer := seed.Seed{
					Name: "transfer",
					DB:   c.pgxSeeder,
					Data: test.PgxSeederTable{
						TableName:      "transfers",
						PrimaryKeyName: "id",
						Data: map[string]interface{}{
							"id":                uuid.New().String(),
							"merchant_id":       merchant.ID.String(),
							"call_back_url":     v.CallBackURL,
							"return_url":        v.ReturnURL,
							"bank_identifier":   bank.ID.String(),
							"recipient_name":    v.RecipientName,
							"transfer_amount":   v.TransferAmount,
							"payment_reference": v.PaymentReference,
							"recipient_account": v.RecipientAccount,
						},
					},
				}
				if err := transfer.Feed(); err != nil {
					return err
				}

				c.transfers = append(c.transfers, struct {
					Method string
					seed   seed.Seed
				}{
					Method: string(bank.Name),
					seed:   transfer,
				})

				break
			}
		}
	}

	return nil
}

func (c *confirmTransferRequest) iAmLoggedInAsAMerchantUser() error {
	err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           c.user,
	})
	if err != nil {
		return err
	}

	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	c.acc, err = sso.GetAccessTokenFor(user, &c.Platform.SSO)

	return err
}

func (c *confirmTransferRequest) iHaveThePermission(perm string) error {
	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := c.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	_, err := c.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (c *confirmTransferRequest) iSendARequestToConfirmTheTransferRequest() error {
	c.apiTest.Method = http.MethodPatch
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.token)
	c.apiTest.SendRequest()

	return nil
}

func (c *confirmTransferRequest) iWantedToConfirmTheTransferRequest(method string) error {
	var err error

	for _, r := range c.transfers {
		seeder, ok := r.seed.Data.(test.PgxSeederTable)
		if !ok {
			return fmt.Errorf("invalid transfer data")
		}

		data, ok := seeder.Data.(map[string]interface{})
		if !ok {
			return fmt.Errorf("invalid transfer data")
		}

		id, ok := data["id"].(string)
		if !ok {
			return fmt.Errorf("invalid transfer data")
		}

		if method == r.Method {
			c.id, err = uuid.Parse(id)
			if err != nil {
				return err
			}

			break
		}
	}

	c.apiTest.URL = "/api/v2/internal/transfers/" + c.id.String()

	return nil
}

func (c *confirmTransferRequest) theRequestShouldBeSuccessful() error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return fmt.Errorf("expected status code 201, got %d", c.apiTest.Response.Code)
	}

	pgxData, ok := c.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tranfer, err := c.PersistDB.GetTransferRequest(context.Background(), db.GetTransferRequestParams{
		ID: c.id,
		MerchantID: uuid.NullUUID{
			Valid: true,
			UUID:  merchant.ID,
		},
	})
	if err != nil {
		return err
	}

	return c.apiTest.AssertEqual(tranfer.Status, db.PaymentStatus(constant.StatusSucceeded))
}

func (c *confirmTransferRequest) thereAreMultipleBankOptionsAvailable(arg1 *godog.Table) error {
	b, err := c.apiTest.ReadCell(arg1, "bank", &src.Type{
		Kind:   src.Array,
		Column: "bank",
	})
	if err != nil {
		return err
	}

	banks, ok := b.([]string)
	if !ok {
		return fmt.Errorf("error casting banks detail")
	}

	for _, bank := range banks {
		pm := seed.Seed{
			Name: "payment-methods",
			DB:   c.pgxSeeder,
			Data: test.PgxSeederTable{
				TableName:      "payment_methods",
				PrimaryKeyName: "id",
				Data: dto.PaymentMethod{
					ID:                       uuid.New(),
					Label:                    bank,
					Name:                     constant.PaymentProvider(bank),
					Status:                   constant.StatusActive,
					WebSupport:               constant.StatusBoolYes,
					BillSupport:              constant.StatusBoolYes,
					RecurringSupport:         constant.StatusBoolYes,
					RequirePaymentInitiation: constant.StatusBoolNO,
					PayoutSupport:            constant.StatusBoolYes,
					RequireAccount:           constant.StatusBoolYes,
				},
			},
		}

		if err = pm.Feed(); err != nil {
			return err
		}

		c.banks = append(c.banks, pm)
	}

	return nil
}

func (c *confirmTransferRequest) theTransferIsSuccessfullyProcessedByThePaymentProvider() error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return fmt.Errorf("expected status code 201, got %d", c.apiTest.Response.Code)
	}

	pgxData, ok := c.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tranfer, err := c.PersistDB.GetTransferRequest(context.Background(), db.GetTransferRequestParams{
		ID: c.id,
		MerchantID: uuid.NullUUID{
			Valid: true,
			UUID:  merchant.ID,
		},
	})
	if err != nil {
		return err
	}

	if err := c.apiTest.AssertEqual(tranfer.Status, db.PaymentStatus(constant.StatusProcessing)); err != nil {
		return err
	}

	payoutRes := BindPayoutCallBack(c.id.String(),
		"telebirr.PayoutResult", "0", "Process service request successfully.")
	c.apiTest.Body = payoutRes

	c.apiTest.URL = fmt.Sprintf("/api/v2/providers/transfers/callbacks/%s", c.id.String())
	c.apiTest.Method = http.MethodPost
	c.apiTest.SetHeader("Content-Type", "text/xml")

	// send the request
	c.apiTest.SendRequest()

	return nil
}

func (c *confirmTransferRequest) theRequestShouldBeFailAsWell() error {
	pgxData, ok := c.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	transfer, err := c.PersistDB.GetTransferRequest(context.Background(), db.GetTransferRequestParams{
		ID: c.id,
		MerchantID: uuid.NullUUID{
			Valid: true,
			UUID:  merchant.ID,
		},
	})
	if err != nil {
		return err
	}

	return c.apiTest.AssertEqual(transfer.Status, db.PaymentStatus(constant.StatusFailed))
}

func (c *confirmTransferRequest) theTransferIsFailedToBeProcessedByThePaymentProvider() error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return fmt.Errorf("expected status code 201, got %d", c.apiTest.Response.Code)
	}

	pgxData, ok := c.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	transfer, err := c.PersistDB.GetTransferRequest(context.Background(), db.GetTransferRequestParams{
		ID: c.id,
		MerchantID: uuid.NullUUID{
			Valid: true,
			UUID:  merchant.ID,
		},
	})
	if err != nil {
		return err
	}

	if err := c.apiTest.AssertEqual(transfer.Status, db.PaymentStatus(constant.StatusProcessing)); err != nil {
		return err
	}

	payoutRes := BindPayoutCallBack(c.id.String(),
		"telebirr.PayoutResult", "1", "Service request failed.")
	c.apiTest.Body = payoutRes

	c.apiTest.URL = fmt.Sprintf("/api/v2/providers/transfers/callbacks/%s", c.id.String())
	c.apiTest.Method = http.MethodPost
	c.apiTest.SetHeader("Content-Type", "text/xml")

	// send the request
	c.apiTest.SendRequest()

	return nil
}

func (c *confirmTransferRequest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			c.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := c.PersistDB.TruncateTable(ctx,
			c.Logger,
			[]string{
				"merchant_bank_accounts",
				"transfers",
				"wallets",
			}); err != nil {
			return ctx, err
		}

		err = c.pgxSeeder.Starve(
			test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data:           c.user,
			},
		)
		if err != nil {
			return ctx, err
		}

		if err := seed.StarveSeeds(append(
			c.banks,
			c.merchantKey,
			c.merchant,
		),
		); err != nil {
			return ctx, err
		}

		c.banks = []seed.Seed{}
		c.transfers = []struct {
			Method string
			seed   seed.Seed
		}{}

		return ctx, nil
	})

	ctx.Step(`^A merchant is registered in the system$`, c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^a registered tranfer is available$`, c.aRegisteredTranferIsAvailable)
	ctx.Step(`^I am logged in as a merchant user$`, c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, c.iHaveThePermission)
	ctx.Step(`^i send a request to confirm the transfer request$`, c.iSendARequestToConfirmTheTransferRequest)
	ctx.Step(`^i wanted to confirm the "([^"]*)" transfer request$`, c.iWantedToConfirmTheTransferRequest)
	ctx.Step(`^the request should be successful$`, c.theRequestShouldBeSuccessful)
	ctx.Step(`^there are multiple bank options available$`, c.thereAreMultipleBankOptionsAvailable)
	ctx.Step(`^the transfer is successfully processed by the payment provider$`,
		c.theTransferIsSuccessfullyProcessedByThePaymentProvider)
	ctx.Step(`^the request should be fail as well$`, c.theRequestShouldBeFailAsWell)
	ctx.Step(`^the transfer is failed to be processed by the payment provider$`,
		c.theTransferIsFailedToBeProcessedByThePaymentProvider)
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
