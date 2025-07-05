package creategigwallet

import (
	"context"
	"encoding/json"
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

type createGigWalletTest struct {
	test.Instance
	apiTest        src.ApiTest
	dropDb         func() error
	pgxSeeder      seed.DB
	user           map[string]any
	acc            string
	merchant       dto.Merchant
	paymentMethods []dto.PaymentMethod
	merchantKey    seed.Seed
	token          string
	wallets        []seed.Seed
	response       dto.Wallet
}

func TestCreateGigWallet(t *testing.T) {
	g := &createGigWalletTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	g.Instance, g.dropDb = test.Initiate("../../../../")
	g.pgxSeeder = &test.PgxSeeder{
		DB: g.Conn,
	}
	g.apiTest.InitializeServer(g.Server)
	g.apiTest.RunTest(t, "create gig wallet test", &src.TestOptions{
		Paths: []string{
			"feature/create-gig-wallet.feature",
		},
	}, g.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := g.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (g *createGigWalletTest) aMerchantIsRegisteredInTheSystem(req *godog.Table) error {
	body, err := g.apiTest.ReadRow(req, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	merchant := seed.Seed{
		Name: "merchant",
		DB:   g.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := merchant.Feed(); err != nil {
		return err
	}

	pgxData, ok := merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	g.merchant, ok = pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	// Create main wallet for merchant
	merchantAccount, err := g.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      g.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: m.ID.String(),
			Name:          g.merchant.Name,
			Balance:       decimal.NewFromFloat(10000.00),
		})
	if err != nil {
		return err
	}

	if _, err := g.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    merchantAccount.Data.ID,
		MerchantID:  m.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	token, tokenID, err := g.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	g.merchantKey = seed.Seed{
		Name: "merchant_keys",
		DB:   g.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchant_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":             uuid.New(),
				"token_id":       tokenID,
				"webhook_secret": g.Platform.Token.GenerateRandomKey(),
				"merchant_id":    m.ID,
				"status":         constant.StatusActive,
			},
		},
	}

	if err = g.merchantKey.Feed(); err != nil {
		g.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	g.token = token

	return g.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   g.State.AuthDomains.Merchant.ID,
	})
}

func (g *createGigWalletTest) theFollowingPaymentMethodsAreAvailable(methods *godog.Table) error {
	b, err := g.apiTest.ReadCell(methods, "payment_method", &src.Type{
		Kind:   src.Array,
		Column: "payment_method",
	})
	if err != nil {
		return err
	}

	paymentMethods, ok := b.([]string)
	if !ok {
		return fmt.Errorf("error casting payment methods detail")
	}

	for _, method := range paymentMethods {
		paymentMethod := dto.PaymentMethod{
			ID:                       uuid.New(),
			Label:                    method,
			Name:                     constant.PaymentProvider(method),
			Status:                   constant.StatusActive,
			WebSupport:               constant.StatusBoolYes,
			BillSupport:              constant.StatusBoolYes,
			RecurringSupport:         constant.StatusBoolYes,
			RequirePaymentInitiation: constant.StatusBoolNO,
			PayoutSupport:            constant.StatusBoolYes,
			RequireAccount:           constant.StatusBoolYes,
		}

		pm := seed.Seed{
			Name: "payment-methods",
			DB:   g.pgxSeeder,
			Data: test.PgxSeederTable{
				TableName:      "payment_methods",
				PrimaryKeyName: "id",
				Data:           paymentMethod,
			},
		}

		if err = pm.Feed(); err != nil {
			return err
		}

		g.paymentMethods = append(g.paymentMethods, paymentMethod)
	}

	return nil
}

func (g *createGigWalletTest) iAmLoggedInAsAMerchantUserWithPermissions(perm string) error {
	err := g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           g.user,
	})
	if err != nil {
		return err
	}

	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	g.acc, err = sso.GetAccessTokenFor(user, &g.Platform.SSO)
	if err != nil {
		return err
	}

	return g.iHaveTheCreateWalletPermission(perm)
}

func (g *createGigWalletTest) iHaveTheCreateWalletPermission(perm string) error {
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := g.merchant.ID.String()
	_, err := g.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (g *createGigWalletTest) iProvideTheWalletDetails(walletDetails *godog.Table) error {
	body, err := g.apiTest.ReadRow(walletDetails, nil, true)
	if err != nil {
		return err
	}

	g.apiTest.Body = body

	return nil
}

func (g *createGigWalletTest) iSelectAvailablePaymentChannels(channels *godog.Table) error {
	paymentChannel, err := g.apiTest.ReadCell(channels, "payment_channels", &src.Type{
		Kind:   src.String,
		Column: "payment_channels",
	})
	if err != nil {
		return err
	}

	var walletData map[string]interface{}
	if err := json.Unmarshal([]byte(g.apiTest.Body), &walletData); err != nil {
		return err
	}

	paymentChannels := make(uuid.UUIDs, 0)

	for _, i := range g.paymentMethods {
		pc, ok := paymentChannel.(string)
		if !ok {
			return fmt.Errorf("error casting payment channel")
		}

		if i.Name == constant.PaymentProvider(pc) {
			paymentChannels = append(paymentChannels, i.ID)
		}
	}

	walletData["payment_channels"] = paymentChannels

	mergedBody, err := json.Marshal(walletData)
	if err != nil {
		return err
	}

	g.apiTest.Body = string(mergedBody)

	return nil
}

func (g *createGigWalletTest) iSubmitTheWalletCreationRequest() error {
	g.apiTest.Method = http.MethodPost
	g.apiTest.URL = "/api/v2/merchants/" + g.merchant.ID.String() + "/gig-wallets"
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SendRequest()

	return nil
}

func (g *createGigWalletTest) theWalletShouldBeCreatedSuccessfully() error {
	if err := g.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	if err := g.apiTest.UnmarshalResponseBodyPath("data", &g.response); err != nil {
		return err
	}

	return nil
}

func (g *createGigWalletTest) theResponseShouldContainWalletDetails(details *godog.Table) error {
	expectedValues, err := g.apiTest.ReadRowsToMapString(details)
	if err != nil {
		return err
	}

	for _, row := range expectedValues {
		field := row["field"]
		expectedValue := row["expected_value"]

		switch field {
		case "type":
			if g.response.Type != constant.WalletType(expectedValue) {
				return fmt.Errorf("expected wallet type %s, got %s", expectedValue, g.response.Type)
			}
		case "status":
			if g.response.Status != constant.Status(expectedValue) {
				return fmt.Errorf("expected wallet status %s, got %s", expectedValue, g.response.Status)
			}
		case "wallet_id":
			if g.response.WalletID == "" {
				return fmt.Errorf("expected wallet_id to not be empty")
			}
		}
	}

	return nil
}

func (g *createGigWalletTest) theRequestShouldFailWithError(errorMsg string) error {
	if err := g.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return g.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errorMsg)
}

func (g *createGigWalletTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			g.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := g.PersistDB.TruncateTable(ctx, g.Logger, []string{
			"payment_methods",
			"merchants",
			"wallets",
			"wallet_payment_channels",
		}); err != nil {
			return ctx, err
		}

		err = g.pgxSeeder.Starve(
			test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data:           g.user,
			},
		)
		if err != nil {
			return ctx, err
		}

		if err := seed.StarveSeeds([]seed.Seed{g.merchantKey}); err != nil {
			return ctx, err
		}

		g.wallets = []seed.Seed{}

		return ctx, nil
	})

	// Merchant setup
	ctx.Step(`^A merchant is registered in the system$`, g.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^the following payment methods are available$`, g.theFollowingPaymentMethodsAreAvailable)
	ctx.Step(`^I am logged in as a merchant user with "([^"]*)" permissions$`,
		g.iAmLoggedInAsAMerchantUserWithPermissions)

	// Wallet creation
	ctx.Step(`^I want to create a new wallet$`, func() error { return nil }) // No action needed
	ctx.Step(`^I provide the wallet details$`, g.iProvideTheWalletDetails)
	ctx.Step(`^I select available payment channels$`, g.iSelectAvailablePaymentChannels)
	ctx.Step(`^I submit the wallet creation request$`, g.iSubmitTheWalletCreationRequest)
	ctx.Step(`^the wallet should be created successfully$`, g.theWalletShouldBeCreatedSuccessfully)
	ctx.Step(`^the response should contain wallet details$`, g.theResponseShouldContainWalletDetails)
	ctx.Step(`^the request should fail with "([^"]*)" error$`, g.theRequestShouldFailWithError)
}
