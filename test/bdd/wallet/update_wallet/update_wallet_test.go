package updatewallet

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

type updateGigWalletTest struct {
	test.Instance
	apiTest         src.ApiTest
	dropDb          func() error
	pgxSeeder       seed.DB
	user            map[string]any
	acc             string
	merchant        dto.Merchant
	paymentMethods  []dto.PaymentMethod
	merchantKey     seed.Seed
	token           string
	wallets         []seed.Seed
	response        dto.Wallet
	walletID        string
	paymentChannels []uuid.UUID
}

func TestUpdateGigWallet(t *testing.T) {
	u := &updateGigWalletTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	u.Instance, u.dropDb = test.Initiate("../../../../")
	u.pgxSeeder = &test.PgxSeeder{
		DB: u.Conn,
	}
	u.apiTest.InitializeServer(u.Server)
	u.apiTest.RunTest(t, "update gig wallet test", &src.TestOptions{
		Paths: []string{
			"feature/update_wallet.feature",
		},
	}, u.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := u.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (u *updateGigWalletTest) aMerchantIsRegisteredInTheSystem(req *godog.Table) error {
	body, err := u.apiTest.ReadRow(req, nil, true)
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
		DB:   u.pgxSeeder,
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

	u.merchant, ok = pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	// Create main wallet for merchant
	merchantAccount, err := u.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      u.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: m.ID.String(),
			Name:          u.merchant.Name,
			Balance:       decimal.NewFromFloat(10000.00),
		})
	if err != nil {
		return err
	}

	if _, err := u.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    merchantAccount.Data.ID,
		MerchantID:  m.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	token, tokenID, err := u.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	u.merchantKey = seed.Seed{
		Name: "merchant_keys",
		DB:   u.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchant_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":             uuid.New(),
				"token_id":       tokenID,
				"webhook_secret": u.Platform.Token.GenerateRandomKey(),
				"merchant_id":    m.ID,
				"status":         constant.StatusActive,
			},
		},
	}

	if err = u.merchantKey.Feed(); err != nil {
		u.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	u.token = token

	return u.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   u.State.AuthDomains.Merchant.ID,
	})
}

func (u *updateGigWalletTest) theFollowingPaymentMethodsAreAvailable(methods *godog.Table) error {
	b, err := u.apiTest.ReadCell(methods, "payment_method", &src.Type{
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
			DB:   u.pgxSeeder,
			Data: test.PgxSeederTable{
				TableName:      "payment_methods",
				PrimaryKeyName: "id",
				Data:           paymentMethod,
			},
		}

		if err = pm.Feed(); err != nil {
			return err
		}

		u.paymentMethods = append(u.paymentMethods, paymentMethod)
	}

	return nil
}

func (u *updateGigWalletTest) iAmLoggedInAsAMerchantUserWithPermissions(perm string) error {
	err := u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           u.user,
	})
	if err != nil {
		return err
	}

	user, ok := u.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	u.acc, err = sso.GetAccessTokenFor(user, &u.Platform.SSO)
	if err != nil {
		return err
	}

	return u.iHaveTheUpdateWalletPermission(perm)
}

func (u *updateGigWalletTest) iHaveTheUpdateWalletPermission(perm string) error {
	user, ok := u.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := u.merchant.ID.String()
	_, err := u.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (u *updateGigWalletTest) theMerchantHasAnExistingGIGWallet(wallet *godog.Table) error {
	body, err := u.apiTest.ReadRowToMap(wallet, []src.Type{
		{
			Kind:      src.Array,
			Column:    "payment_channels",
			ArrayType: src.String,
		},
	}, false)
	if err != nil {
		return err
	}

	name, ok := body["name"].(string)
	if !ok {
		return fmt.Errorf("error casting name")
	}
	// Create accounting account for the wallet
	account, err := u.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      u.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: u.merchant.ID.String(),
			Name:          name,
			Balance:       decimal.NewFromFloat(1000.00),
		})
	if err != nil {
		return err
	}

	body["merchant_id"] = u.merchant.ID.String()
	body["wallet_id"] = account.Data.ID
	body["type"] = constant.WalletTypeGig
	body["id"] = "cef6dd6d-9a45-4f76-b43c-db73561e6a14"

	wPC, ok := body["payment_channels"].([]interface{})
	if !ok {
		return fmt.Errorf("error casting payment channels")
	}

	delete(body, "payment_channels")

	walletSeed := seed.Seed{
		Name: "wallet",
		DB:   u.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "wallets",
			PrimaryKeyName: "id",
			Data:           body,
		},
	}
	if err := walletSeed.Feed(); err != nil {
		return err
	}

	wID, ok := body["id"].(string)
	if !ok {
		return fmt.Errorf("error casting wallet id")
	}

	walletID, err := uuid.Parse(wID)
	if err != nil {
		return err
	}

	paymentChannels := []uuid.UUID{}

	for _, i := range u.paymentMethods {
		for _, v := range wPC {
			name, ok := v.(string)
			if !ok {
				return fmt.Errorf("error casting payment channel")
			}

			if i.Name == constant.PaymentProvider(name) {
				paymentChannels = append(paymentChannels, i.ID)
			}
		}
	}

	if err := u.PersistDB.InsertWalletPaymentChannels(context.Background(), db.InsertWalletPaymentChannelsParams{
		WalletID:        walletID,
		PaymentChannels: paymentChannels,
	}); err != nil {
		return err
	}

	u.wallets = append(u.wallets, walletSeed)
	u.walletID = walletID.String()

	return nil
}

func (u *updateGigWalletTest) iUpdateTheWalletsPaymentChannels(channels *godog.Table) error {
	body, err := u.apiTest.ReadCell(channels, "payment_channels", &src.Type{
		Kind:      src.Array,
		Column:    "payment_channels",
		ArrayType: src.String,
	})
	if err != nil {
		return err
	}

	for _, i := range u.paymentMethods {
		bo, ok := body.([]string)
		if !ok {
			return fmt.Errorf("error casting payment method name")
		}

		for _, v := range bo {
			if i.Name == constant.PaymentProvider(v) {
				u.paymentChannels = append(u.paymentChannels, i.ID)
			}
		}
	}

	reqBod := map[string]interface{}{
		"payment_channels": u.paymentChannels,
	}

	mergedBody, err := json.Marshal(reqBod)
	if err != nil {
		return err
	}

	u.apiTest.Method = http.MethodPatch
	u.apiTest.URL = "/api/v2/merchants/" + u.merchant.ID.String() + "/wallets/" + u.walletID
	u.apiTest.SetHeader("Content-Type", "application/json")
	u.apiTest.SetHeader("Authorization", "Bearer "+u.acc)
	u.apiTest.Body = string(mergedBody)
	u.apiTest.SendRequest()

	return nil
}

func (u *updateGigWalletTest) theUpdatedChannelsShouldMatchTheProvidedValues() error {
	ok := false

	for _, g := range u.paymentChannels {
		for _, n := range u.response.PaymentChannels {
			if n.ID == g {
				ok = true
			}
		}

		if !ok {
			return fmt.Errorf("the updated channels do not match")
		}
	}

	return nil
}

func (u *updateGigWalletTest) theWalletShouldHaveExactlyPaymentChannels(count int) error {
	if err := u.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	if err := u.apiTest.UnmarshalResponseBodyPath("data", &u.response); err != nil {
		return err
	}

	if len(u.response.PaymentChannels) != count {
		return fmt.Errorf("expected %d payment channels, got %d", count, len(u.response.PaymentChannels))
	}

	return nil
}

func (u *updateGigWalletTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			u.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := u.PersistDB.TruncateTable(ctx, u.Logger, []string{
			"payment_methods",
			"merchants",
			"wallets",
			"wallet_payment_channels",
		}); err != nil {
			return ctx, err
		}

		err = u.pgxSeeder.Starve(
			test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data:           u.user,
			},
		)
		if err != nil {
			return ctx, err
		}

		if err := seed.StarveSeeds([]seed.Seed{u.merchantKey}); err != nil {
			return ctx, err
		}

		u.wallets = []seed.Seed{}

		return ctx, nil
	})

	// Merchant setup
	ctx.Step(`^A merchant is registered in the system$`, u.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^the following payment methods are available$`, u.theFollowingPaymentMethodsAreAvailable)
	ctx.Step(`^I am logged in as a merchant user with "([^"]*)" permissions$`,
		u.iAmLoggedInAsAMerchantUserWithPermissions)

	// Wallet update
	ctx.Step(`^I update the wallet's payment channels$`, u.iUpdateTheWalletsPaymentChannels)
	ctx.Step(`^the wallet should have exactly (\d+) payment channels$`, u.theWalletShouldHaveExactlyPaymentChannels)
	ctx.Step(`^the updated channels should match the provided values$`, u.theUpdatedChannelsShouldMatchTheProvidedValues)
	ctx.Step(`^the merchant has an existing GIG wallet$`, u.theMerchantHasAnExistingGIGWallet)
}
