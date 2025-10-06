package initpaymentintentforuser

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type initPaymentIntentForUserTest struct {
	test.Instance
	apiTest           src.ApiTest
	pgxSeeder         seed.DB
	userPaymentIntent dto.InitUserPaymentIntent
	merchant          dto.Merchant
	branch            dto.Branch
	currency          dto.Currency
	user              map[string]any
	accessToken       string
	config            db.AddConfigRow
}

func TestInitPaymentIntentForUser(t *testing.T) {
	p := &initPaymentIntentForUserTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("init-payment-intent-for-user-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "init payment intent for user",
		&src.TestOptions{
			Paths: []string{
				"features/init_payment_intent_for_user.feature",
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

func (p *initPaymentIntentForUserTest) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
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

	// Create wallet for the merchant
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

	// Create accounts for the merchant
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

	// Seed test branch data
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

	// Test currency data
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
			"error unable to seed test currency", zap.Error(err))

		return err
	}

	// Create config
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

func (p *initPaymentIntentForUserTest) iFillOutTheUserPaymentIntentDetails(paymentDetails *godog.Table) error {
	body, err := p.apiTest.ReadRow(paymentDetails, []src.Type{
		{
			Column: "amount",
			Kind:   src.Any,
		},
		{
			Column: "description",
			Kind:   src.Any,
		},
		{
			Column: "return_url",
			Kind:   src.Any,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &p.userPaymentIntent)
	if err != nil {
		return err
	}

	// Set merchant ID and currency ID
	p.userPaymentIntent.MerchantID = p.merchant.ID.String()
	p.userPaymentIntent.CurrencyID = p.currency.ID

	// Marshal payment intent and pass to API test body
	data, err := json.Marshal(p.userPaymentIntent)
	if err != nil {
		p.Logger.Error(context.Background(),
			"error unable to marshal user payment intent", zap.Error(err))

		return err
	}

	p.apiTest.Body = string(data)

	return nil
}

func (p *initPaymentIntentForUserTest) iSendRequestToInitializePaymentIntentForUser() error {
	p.apiTest.URL = "/api/v2/payment-intents"
	p.apiTest.SetHeader("Content-Type", "application/json")
	p.apiTest.SetHeader("Authorization", "Bearer "+p.accessToken)
	p.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	p.apiTest.SendRequest()

	return nil
}

func (p *initPaymentIntentForUserTest) paymentIntentShouldBeCreatedSuccessfully() error {
	return p.apiTest.AssertStatusCode(http.StatusCreated)
}

func (p *initPaymentIntentForUserTest) paymentIntentShouldFailToCreate() error {
	return p.apiTest.AssertStatusCode(http.StatusBadRequest)
}

func (p *initPaymentIntentForUserTest) theErrorMessageShouldBe(errMsg string) error {
	return p.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errMsg)
}

func (p *initPaymentIntentForUserTest) theResponseShouldContainPaymentIntentDetails() error {
	uidStr, ok := p.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("sso_id is not a string")
	}

	uid, err := uuid.Parse(uidStr)
	if err != nil {
		return err
	}

	user, err := p.Platform.SSO.GetUserByID(context.Background(), uid)
	if err != nil {
		return err
	}

	// Check customer details are populated from user info
	err = p.apiTest.AssertStringValueOnPathInResponse("data.customer.full_name",
		user.FirstName+" "+user.LastName)
	if err != nil {
		return err
	}

	err = p.apiTest.AssertStringValueOnPathInResponse("data.customer.phone_number", phonenumber.Parse(user.Phone, "ET"))
	if err != nil {
		return err
	}

	return p.apiTest.AssertStringValueOnPathInResponse("data.customer.email", user.Email)
}

func (p *initPaymentIntentForUserTest) iAmLoggedInAsAUser() error {
	if err := p.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           p.user,
	}); err != nil {
		return err
	}

	user, ok := p.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	acc, err := sso.GetAccessTokenFor(user, &p.Platform.SSO)
	if err != nil {
		return err
	}

	p.accessToken = acc

	_, err = p.Module.Auth.HandleSession(context.Background(), user, dto.ClientInfo{
		DeviceFingerprint: "test-device-fingerprint",
	})
	if err != nil {
		return err
	}

	return nil
}

func (p *initPaymentIntentForUserTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		p.apiTest.Method = http.MethodPost
		p.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})

	ctx.Step(`^A merchant is registered in the system$`, p.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I fill out the user payment intent details$`, p.iFillOutTheUserPaymentIntentDetails)
	ctx.Step(`^I send request to initialize payment intent for user$`, p.iSendRequestToInitializePaymentIntentForUser)
	ctx.Step(`^Payment intent should be created successfully$`, p.paymentIntentShouldBeCreatedSuccessfully)
	ctx.Step(`^Payment intent should fail to create$`, p.paymentIntentShouldFailToCreate)
	ctx.Step(`^The error message should be "([^"]*)"$`, p.theErrorMessageShouldBe)
	ctx.Step(`^The response should contain payment intent details$`, p.theResponseShouldContainPaymentIntentDetails)
	ctx.Step(`^I am logged in as a user$`, p.iAmLoggedInAsAUser)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		// Cleanup test data
		err := p.PersistDB.TruncateTable(context.Background(), p.Logger,
			[]string{"payment_intents", "currencies", "branches", "customers",
				"merchants", "wallets", "users", "configs"})
		if err != nil {
			p.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		// Clean up user data
		if err := p.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           p.user,
		}); err != nil {
			return ctx, err
		}

		return ctx, nil
	})
}
