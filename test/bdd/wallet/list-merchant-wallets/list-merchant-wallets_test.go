package listmerchantwallets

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

type listMerchantWalletsTest struct {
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
	response       []dto.Wallet
}

func TestListMerchantWallet(t *testing.T) {
	l := &listMerchantWalletsTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	l.Instance, l.dropDb = test.Initiate("../../../../")
	l.pgxSeeder = &test.PgxSeeder{
		DB: l.Conn,
	}
	l.apiTest.InitializeServer(l.Server)
	l.apiTest.RunTest(t, "list merchant wallet detail test", &src.TestOptions{
		Paths: []string{
			"feature/list-merchant-wallets.feature",
		},
	}, l.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := l.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (l *listMerchantWalletsTest) aMerchantIsRegisteredInTheSystem(req *godog.Table) error {
	body, err := l.apiTest.ReadRow(req, nil, true)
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
		DB:   l.pgxSeeder,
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

	l.merchant, ok = pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	// Create main wallet for merchant
	merchantAccount, err := l.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      l.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: m.ID.String(),
			Name:          l.merchant.Name,
			Balance:       decimal.NewFromFloat(10000.00),
		})
	if err != nil {
		return err
	}

	if _, err := l.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    merchantAccount.Data.ID,
		MerchantID:  m.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	token, tokenID, err := l.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	l.merchantKey = seed.Seed{
		Name: "merchant_keys",
		DB:   l.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchant_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":             uuid.New(),
				"token_id":       tokenID,
				"webhook_secret": l.Platform.Token.GenerateRandomKey(),
				"merchant_id":    m.ID,
				"status":         constant.StatusActive,
			},
		},
	}

	if err = l.merchantKey.Feed(); err != nil {
		l.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	l.token = token

	return l.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   l.State.AuthDomains.Merchant.ID,
	})
}

func (l *listMerchantWalletsTest) theFollowingPaymentMethodsAreAvailable(methods *godog.Table) error {
	b, err := l.apiTest.ReadCell(methods, "payment_method", &src.Type{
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
			DB:   l.pgxSeeder,
			Data: test.PgxSeederTable{
				TableName:      "payment_methods",
				PrimaryKeyName: "id",
				Data:           paymentMethod,
			},
		}

		if err = pm.Feed(); err != nil {
			return err
		}

		l.paymentMethods = append(l.paymentMethods, paymentMethod)
	}

	return nil
}

func (l *listMerchantWalletsTest) iAmLoggedInAsAMerchantUserWithPermissions(perm string) error {
	err := l.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           l.user,
	})
	if err != nil {
		return err
	}

	user, ok := l.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	l.acc, err = sso.GetAccessTokenFor(user, &l.Platform.SSO)
	if err != nil {
		return err
	}

	return l.iHaveTheListMerchantWalletPermission(perm)
}

func (l *listMerchantWalletsTest) iHaveTheListMerchantWalletPermission(perm string) error {
	user, ok := l.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := l.merchant.ID.String()
	_, err := l.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (l *listMerchantWalletsTest) theMerchantHasMultipleGIGWallets(wallets *godog.Table) error {
	rows, err := l.apiTest.ReadRowsToMap(wallets, nil, false)
	if err != nil {
		return err
	}

	for _, row := range rows {
		status := row["status"]

		name, ok := row["name"].(string)
		if !ok {
			return fmt.Errorf("invalid wallet name")
		}
		// Create accounting account for the wallet
		account, err := l.Platform.Acc.CreateAccount(
			context.Background(), accounting_client.CreateAccountRequest{
				ParentID:      l.State.AccountingParams.MerchantsAccountParentID,
				AccountHolder: l.merchant.ID.String(),
				Name:          name,
				Balance:       decimal.NewFromFloat(1000.00),
			})
		if err != nil {
			return err
		}

		walletData := map[string]interface{}{
			"id":          uuid.New(),
			"merchant_id": l.merchant.ID,
			"name":        name,
			"type":        "GIG",
			"status":      status,
			"wallet_id":   account.Data.ID,
		}

		walletSeed := seed.Seed{
			Name: "wallet",
			DB:   l.pgxSeeder,
			Data: test.PgxSeederTable{
				TableName:      "wallets",
				PrimaryKeyName: "id",
				Data:           walletData,
			},
		}

		if err := walletSeed.Feed(); err != nil {
			return err
		}

		l.wallets = append(l.wallets, walletSeed)
	}

	return nil
}

func (l *listMerchantWalletsTest) iRequestAListOfAllGIGWallets() error {
	l.apiTest.Method = http.MethodGet
	filter := "?filter=[{\"column_field\":\"type\",\"operator_value\":\"=\",\"value\":\"GIG\"}]" +
		"&link_operator=AND"
	l.apiTest.URL = "/api/v2/merchants/" + l.merchant.ID.String() + "/wallets" + filter
	l.apiTest.SetHeader("Authorization", "Bearer "+l.acc)
	l.apiTest.SendRequest()

	return nil
}

func (l *listMerchantWalletsTest) theResponseShouldContainWallets(count int) error {
	if err := l.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	if err := l.apiTest.UnmarshalResponseBodyPath("data", &l.response); err != nil {
		return err
	}

	if len(l.response) != count {
		return fmt.Errorf("expected %d wallets, got %d", count, len(l.response))
	}

	return nil
}

func (l *listMerchantWalletsTest) walletsShouldHaveStatus(status string, count int) error {
	var matching int

	for _, wallet := range l.response {
		if wallet.Status == constant.Status(status) {
			matching++
		}
	}

	if matching != count {
		return fmt.Errorf("expected %d wallets with status %s, got %d", count, status, matching)
	}

	return nil
}

func (l *listMerchantWalletsTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			l.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := l.PersistDB.TruncateTable(ctx, l.Logger, []string{
			"payment_methods",
			"merchants",
			"wallets",
			"wallet_payment_channels"}); err != nil {
			return ctx, err
		}

		err = l.pgxSeeder.Starve(
			test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data:           l.user,
			},
		)
		if err != nil {
			return ctx, err
		}

		if err := seed.StarveSeeds([]seed.Seed{l.merchantKey}); err != nil {
			return ctx, err
		}

		l.wallets = []seed.Seed{}

		return ctx, nil
	})

	// Merchant setup
	ctx.Step(`^A merchant is registered in the system$`, l.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^the following payment methods are available$`, l.theFollowingPaymentMethodsAreAvailable)
	ctx.Step(`^I am logged in as a merchant user with "([^"]*)" permissions$`,
		l.iAmLoggedInAsAMerchantUserWithPermissions)

	// Listing wallets
	ctx.Step(`^the merchant has multiple GIG wallets$`, l.theMerchantHasMultipleGIGWallets)
	ctx.Step(`^I request a list of all GIG wallets$`, l.iRequestAListOfAllGIGWallets)
	ctx.Step(`^the response should contain (\d+) wallets$`, l.theResponseShouldContainWallets)
	ctx.Step(`^(\d+) wallets should have status ACTIVE$`,
		func(count int) error { return l.walletsShouldHaveStatus("ACTIVE", count) })
	ctx.Step(`^(\d+) wallet should have status INACTIVE$`,
		func(count int) error { return l.walletsShouldHaveStatus("INACTIVE", count) })
}
