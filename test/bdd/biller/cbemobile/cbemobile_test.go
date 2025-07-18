package cbemobile

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/cbemobile"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"paymentgateway/test/bdd"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type generateToken struct {
	test.Instance
	apiTest            src.ApiTest
	pgxSeeder          seed.DB
	merchant           dto.Merchant
	merchantKey        map[string]any
	token              string
	branch             dto.Branch
	currency           dto.Currency
	user               map[string]any
	acc                string
	paymentMethod      dto.PaymentMethod
	merchantPaymentKey db.MerchantPaymentKey
	cbemobileQueryRes  cbemobile.CBEMobileQueryResponse
}

func TestGenerateMerchantKeyS(t *testing.T) {
	p := &generateToken{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("init-payment-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "create parner merchant",
		&src.TestOptions{
			Paths: []string{
				"feature/cbemobile.feature",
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
func (c *generateToken) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := c.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &c.merchant)
	if err != nil {
		return err
	}

	c.merchant.ID = uuid.New()
	c.merchant.TINNumber = bdd.GenerateRandomString(10)

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           c.merchant,
	})
	if err != nil {
		return err
	}

	if _, err := c.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  c.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	token, tokenID, err := c.Platform.Token.CreatePasetoToken(c.merchant.ID,
		uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	webHookSecret := c.Platform.Token.GenerateRandomKey()

	c.merchantKey = map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webHookSecret,
		"merchant_id":    c.merchant.ID,
		"status":         constant.StatusActive,
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           c.merchantKey,
	})
	if err != nil {
		c.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	c.token = token

	account, err := c.PersistDB.CreateAccounts(context.Background(), db.CreateAccountsParams{
		MerchantID:              c.merchant.ID,
		AssetAccountID:          "1000",
		LiabilityAccountID:      "2000",
		EquityAccountID:         "3000",
		RevenueAccountID:        "4000",
		ExpenseAccountID:        "5000",
		BankAccounts:            "1000-fabcc3fe-2531-45af-a97a-e69bbee8602a",
		BankIn:                  "1000-4ab9ea3a-9139-4a24-982a-fcff429e877f",
		BankOut:                 "1000-143049da-27d6-469b-84bd-19e57b601e1e",
		ReceivableAccount:       "1000-121c6671-fb0b-418b-8a8b-22972c535d9e",
		VatAccount:              "2000-67d3f3d0-5cf2-4852-a2ca-7437d84909cc",
		RetainedEarningsAccount: "3000-0a77e575-d083-4e99-9bfd-5d554f8b5332",
		MerchantRevenue:         "4000-5e41ba89-16e7-4015-9785-8c42563a46b4",
		ReimbursementAccount:    "5000-e2cc0a83-fde9-4711-8f7a-49a903c72804",
		GiftAccount:             "5000-ca100ec1-3ff9-433a-84de-8b26540cebc1",
		OperationalCostAccount:  "5000-ca100ec1-3ff9-433a-84de-8b26540cebc1",
		PgPayable:               "5000-98bcbc64-5416-46a4-9b60-5536affca223",
	})
	if err != nil {
		return err
	}

	if _, err = c.PersistDB.UpdateAccounts(context.Background(),
		db.UpdateAccountsParams{
			ID:                        account.ID,
			CbeAccountCbeMobileCashIn: sql.StringOrNull("1000-0096bdf4-bb3c-4748-898b-52c4e31cb8fd"),
		}); err != nil {
		return err
	}
	// seed branch and currency
	//seed test branch data
	c.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         c.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           c.branch,
	})
	if err != nil {
		c.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))

		return err
	}
	//test currency data
	c.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           c.currency,
	})
	if err != nil {
		c.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	c.paymentMethod = dto.PaymentMethod{
		ID:    uuid.New(),
		Label: "cbemobile",
		Name:  constant.CBEMobile,
		Logo:  "cbe",
		// Status: dto.StatusBoolYES,
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    c.paymentMethod.ID,
			"label": c.paymentMethod.Label,
			"name":  c.paymentMethod.Name,
			"logo":  c.paymentMethod.Logo,
		},
	})
	if err != nil {
		return err
	}

	return c.Platform.Opa.CreateTenant(context.Background(),
		opa.CreateTenant{
			TenantName: c.merchant.ID.String(),
			DomainID:   c.State.AuthDomains.Merchant.ID,
		})
}
func (c *generateToken) generateMerchantPaymentKeySuccessfully() error {
	clientID := c.Platform.Token.GenerateRandomKey()
	// generate secret key
	secretToken, tokenID, err := c.Platform.Token.CreatePasetoToken(c.merchant.ID,
		c.paymentMethod.ID, time.Duration(time.Second*120))
	if err != nil {
		return err
	}
	// generate webhook secret

	c.merchantPaymentKey, err = c.PersistDB.CreateMerchantPaymentKey(context.Background(),
		db.CreateMerchantPaymentKeyParams{
			TokenID:         tokenID,
			MerchantID:      c.merchant.ID,
			PaymentMethodID: c.paymentMethod.ID,
			ClientID:        clientID,
		})
	if err != nil {
		return err
	}

	c.acc = secretToken

	return nil
}

func (c *generateToken) iAmLoggedInAsAMerchantUser() error {
	c.user = map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}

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

	_, err = sso.GetAccessTokenFor(user, &c.Platform.SSO)

	return err
}

func (c *generateToken) iRequestToGenerateBillerToken() error {
	body := url.Values{}
	body.Set("grant_type", "client_credentials")
	body.Set("client_id", c.merchantPaymentKey.ClientID)
	body.Set("client_secret", c.acc)
	body.Set("scope", "Unified_Outgoing")

	formBody := body.Encode()
	c.apiTest.Body = formBody
	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = "/api/v2/providers/cbemobile/token"
	c.apiTest.SetHeader("Content-Type", "application/x-www-form-urlencoded")
	c.apiTest.SendRequest()

	return nil
}

func (c *generateToken) iSendQueryRequest() error {
	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	var res cbemobile.TokenResponse
	if err := c.apiTest.UnmarshalJSON(c.apiTest.ResponseBody, &res); err != nil {
		return err
	}

	c.acc = res.AccessToken
	body := cbemobile.CBEMobileQueryRequest{
		DestinationAPIName: "THIRD PARTY_QUERY",
		EndToEndTxnID:      uuid.NewString(),
		BillID:             "251911111111",
		Phone_No:           "251911111111",
		AdditionalFields: []cbemobile.KeyValuePair{
			{
				Key:   "amount",
				Value: "10.00",
			},
		},
	}

	jbody, err := json.Marshal(body)
	if err != nil {
		return err
	}

	c.apiTest.Body = string(jbody)
	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = "/api/v2/providers/cbemobile/query"
	c.apiTest.SetHeader("Content-Type", "application/x-www-form-urlencoded")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}
func (c *generateToken) iSendPaymentRequest() error {
	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	var resq cbemobile.CBEMobileQueryResponse
	if err := c.apiTest.UnmarshalJSON(c.apiTest.ResponseBody, &resq); err != nil {
		return err
	}

	c.cbemobileQueryRes = resq
	body := cbemobile.CBEMobilePaymentRequest{
		DestinationAPIName: "THIRD PARTY_PAYMENT",
		EndToEndTxnID:      c.cbemobileQueryRes.EndToEndTxnID,
		BillID:             c.cbemobileQueryRes.BillId,
		Amount:             "10.00",
		PhoneNo:            "251911111111",
		Timestamp:          time.Now().Format(time.RFC3339),
		AdditionalFields: []cbemobile.KeyValuePair{
			{
				Key:   constant.PaymentIntentID,
				Value: c.cbemobileQueryRes.PaymentReason,
			},
		},
	}

	jbody, err := json.Marshal(body)
	if err != nil {
		return err
	}

	c.apiTest.Body = string(jbody)
	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = "/api/v2/providers/cbemobile/payment"
	c.apiTest.SetHeader("Content-Type", "application/x-www-form-urlencoded")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}
func (c *generateToken) iSendQueryRequestWithInvalidToken() error {
	var err error

	token, _, err := c.Platform.Token.CreatePasetoToken(uuid.New(), uuid.New(), time.Hour)
	if err != nil {
		return err
	}

	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	var res cbemobile.TokenResponse
	if err := c.apiTest.UnmarshalJSON(c.apiTest.ResponseBody, &res); err != nil {
		return err
	}

	c.acc = res.AccessToken
	body := cbemobile.CBEMobileQueryRequest{
		DestinationAPIName: "THIRD PARTY_QUERY",
		EndToEndTxnID:      uuid.NewString(),
		BillID:             "251911111111",
		Phone_No:           "251911111111",
		AdditionalFields: []cbemobile.KeyValuePair{
			{
				Key:   "amount",
				Value: "10.00",
			},
		},
	}

	jbody, err := json.Marshal(body)
	if err != nil {
		return err
	}

	c.apiTest.Body = string(jbody)
	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = "/api/v2/providers/cbemobile/query"
	c.apiTest.SetHeader("Content-Type", "application/x-www-form-urlencoded")
	c.apiTest.SetHeader("Authorization", "Bearer "+token)
	c.apiTest.SendRequest()

	return nil
}
func (c *generateToken) iRequestToGenerateBillerTokenWithTheFollowingDetails(token *godog.Table) error {
	bodyJSON, err := c.apiTest.ReadRow(token, nil, true)
	if err != nil {
		return err
	}

	req := cbemobile.TokenRequest{}

	err = json.Unmarshal([]byte(bodyJSON), &req)
	if err != nil {
		return err
	}

	body := url.Values{}
	body.Set("grant_type", req.GrantType)
	body.Set("client_secret", c.acc)
	body.Set("scope", req.Scope)

	if req.ClientID != "" {
		body.Set("client_id", c.merchantPaymentKey.ClientID)
	}

	formBody := body.Encode()
	c.apiTest.Body = formBody
	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = "/api/v2/providers/cbemobile/token"
	c.apiTest.SetHeader("Content-Type", "application/x-www-form-urlencoded")
	c.apiTest.SendRequest()

	return nil
}
func (c *generateToken) iSendQueryRequestWithTheFollowingDetails(query *godog.Table) error {
	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	var res cbemobile.TokenResponse
	if err := c.apiTest.UnmarshalJSON(c.apiTest.ResponseBody, &res); err != nil {
		return err
	}

	c.acc = res.AccessToken
	// read body from table
	bodyJSON, err := c.apiTest.ReadRow(query, nil, true)
	if err != nil {
		return err
	}

	req := cbemobile.CBEMobileQueryRequest{}

	err = json.Unmarshal([]byte(bodyJSON), &req)
	if err != nil {
		return err
	}

	req.AdditionalFields = []cbemobile.KeyValuePair{{
		Key:   "amount",
		Value: "10.00",
	}}

	jbody, err := json.Marshal(req)
	if err != nil {
		return err
	}

	c.apiTest.Body = string(jbody)
	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = "/api/v2/providers/cbemobile/query"
	c.apiTest.SetHeader("Content-Type", "application/x-www-form-urlencoded")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}
func (c *generateToken) iSendPaymentRequestWithTheFollowingDetails(payment *godog.Table) error {
	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	var resq cbemobile.CBEMobileQueryResponse
	if err := c.apiTest.UnmarshalJSON(c.apiTest.ResponseBody, &resq); err != nil {
		return err
	}

	c.cbemobileQueryRes = resq
	// read body from table
	bodyJSON, err := c.apiTest.ReadRow(payment, nil, true)
	if err != nil {
		return err
	}

	req := cbemobile.CBEMobilePaymentRequest{}

	err = json.Unmarshal([]byte(bodyJSON), &req)
	if err != nil {
		return err
	}

	req.AdditionalFields = []cbemobile.KeyValuePair{
		{
			Key:   constant.PaymentIntentID,
			Value: c.cbemobileQueryRes.PaymentReason,
		},
	}
	req.Timestamp = time.Now().Format(time.RFC3339)

	if req.EndToEndTxnID != "" {
		req.EndToEndTxnID = c.cbemobileQueryRes.EndToEndTxnID
	}

	if req.BillID != "" {
		req.BillID = c.cbemobileQueryRes.BillId
	}

	body, err := json.Marshal(req)
	if err != nil {
		return err
	}

	c.apiTest.Body = string(body)
	c.apiTest.Method = http.MethodPost
	c.apiTest.URL = "/api/v2/providers/cbemobile/payment"
	c.apiTest.SetHeader("Content-Type", "application/x-www-form-urlencoded")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}
func (c *generateToken) iShouldSeeFailedPaymentResponseWithErrorMessage(message string) error {
	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	var res cbemobile.CBEMobilePaymentResponse
	if err := c.apiTest.UnmarshalJSON(c.apiTest.ResponseBody, &res); err != nil {
		return err
	}

	if res.ResponseCode != "1" {
		return fmt.Errorf("expected response code 1 but got %s",
			res.ResponseCode)
	}

	if res.ResponseDescription != message {
		return fmt.Errorf("expected response description %s but got %s",
			message, res.ResponseDescription)
	}

	return nil
}
func (c *generateToken) iShouldSeeFailedQueryResponseWithErrorMessage(message string) error {
	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	var res cbemobile.CBEMobileQueryResponse
	if err := c.apiTest.UnmarshalJSON(c.apiTest.ResponseBody, &res); err != nil {
		return err
	}

	if res.ResponseCode != "1" {
		return fmt.Errorf("expected response code 1 but got %s",
			res.ResponseCode)
	}

	if res.ResponseDescription != message {
		return fmt.Errorf("expected response description %s but got %s",
			message, res.ResponseDescription)
	}

	return nil
}
func (c *generateToken) iShouldSeeFailedTokenResponseWithErrorMessage(message string) error {
	if c.apiTest.Response.Code != http.StatusUnauthorized {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	err := c.apiTest.AssertStringValueOnPathInResponse("error", message)
	if err != nil {
		return err
	}

	return nil
}
func (c *generateToken) iShouldSeeFailedQueryResponse() error {
	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	var res cbemobile.CBEMobileQueryResponse
	if err := c.apiTest.UnmarshalJSON(c.apiTest.ResponseBody, &res); err != nil {
		return err
	}

	if res.ResponseCode != "1" {
		return fmt.Errorf("expected response code 1 but got %s", res.ResponseCode)
	}

	return nil
}
func (c *generateToken) iShouldSeeBillerTokenDetails() error {
	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	var res cbemobile.TokenResponse
	if err := c.apiTest.UnmarshalJSON(c.apiTest.ResponseBody, &res); err != nil {
		return err
	}

	if res.AccessToken == "" || res.TokenType == "" || res.Scope == "" ||
		res.ExpiresIn == 0 {
		return fmt.Errorf("expected response to have access token, token type, scope and expires in")
	}
	// err := c.apiTest.AssertStringValueOnPathInResponse("error", "")
	// if err == nil {
	// 	return err
	// }
	return nil
}

func (c *generateToken) iShouldSeeSucessQueryResponse() error {
	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	var res cbemobile.CBEMobileQueryResponse
	if err := c.apiTest.UnmarshalJSON(c.apiTest.ResponseBody, &res); err != nil {
		return err
	}

	if res.ResponseCode != "0" ||
		res.BillId == "" ||
		res.EndToEndTxnID == "" ||
		res.DestinationAPIName != "THIRD PARTY_QUERY" {
		return fmt.Errorf("expected response not achieved")
	}

	if res.PaymentReason == "" {
		return fmt.Errorf("expected response to have third party payment id")
	}

	_, err := uuid.Parse(res.PaymentReason)
	if err != nil {
		return fmt.Errorf("expected response to have third party payment id in uuid format")
	}

	c.cbemobileQueryRes = res

	return nil
}
func (c *generateToken) iShouldSeeSucessPaymentResponse() error {
	if c.apiTest.Response.Code != http.StatusOK {
		return fmt.Errorf("expected status code %d but got %d",
			http.StatusOK, c.apiTest.Response.Code)
	}

	var res cbemobile.CBEMobilePaymentResponse
	if err := c.apiTest.UnmarshalJSON(c.apiTest.ResponseBody, &res); err != nil {
		return err
	}

	fmt.Printf("Biller payment response: %+#v \n", res)

	if res.ResponseCode != "0" ||
		res.DestinationAPIName != "THIRD PARTY_PAYMENT" ||
		res.EndToEndTxnID == "" {
		return fmt.Errorf("expected response not achieved")
	}

	return nil
}
func (c *generateToken) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^A merchant is registered in the system$`,
		c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^Generate merchant payment key successfully$`,
		c.generateMerchantPaymentKeySuccessfully)
	ctx.Step(`^I am logged in as a merchant user$`,
		c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I request to generate biller token$`,
		c.iRequestToGenerateBillerToken)
	ctx.Step(`^I should see biller token details$`,
		c.iShouldSeeBillerTokenDetails)
	ctx.Step(`^I send Payment request$`,
		c.iSendPaymentRequest)
	ctx.Step(`^I send Query request$`,
		c.iSendQueryRequest)
	ctx.Step(`^I should see success Payment response$`,
		c.iShouldSeeSucessPaymentResponse)
	ctx.Step(`^I should see success Query response$`,
		c.iShouldSeeSucessQueryResponse)
	ctx.Step(`^I send Query request with invalid token$`,
		c.iSendQueryRequestWithInvalidToken)
	ctx.Step(`^I should see failed Query response$`,
		c.iShouldSeeFailedQueryResponse)
	ctx.Step(`^I request to generate biller token with the following details$`,
		c.iRequestToGenerateBillerTokenWithTheFollowingDetails)
	ctx.Step(`^I should see failed Token response with error message "([^"]*)"$`,
		c.iShouldSeeFailedTokenResponseWithErrorMessage)
	ctx.Step(`^I send Query request with the following details$`,
		c.iSendQueryRequestWithTheFollowingDetails)
	ctx.Step(`^I should see failed Query response with error message "([^"]*)"$`,
		c.iShouldSeeFailedQueryResponseWithErrorMessage)
	ctx.Step(`^I send Payment request with the following details$`,
		c.iSendPaymentRequestWithTheFollowingDetails)
	ctx.Step(`^I should see failed Payment response with error message "([^"]*)"$`,
		c.iShouldSeeFailedPaymentResponseWithErrorMessage)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := c.PersistDB.TruncateTable(context.Background(), c.Logger,
			[]string{"users", "payment_intents",
				"currencies", "branches", "merchant_keys", "customers", "merchants", "wallets"})
		if err != nil {
			c.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		c.user = nil

		return ctx, nil
	})
}
