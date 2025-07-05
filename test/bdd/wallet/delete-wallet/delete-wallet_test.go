package deletewallet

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

type walletDeleteTest struct {
	test.Instance
	apiTest     src.ApiTest
	dropDb      func() error
	pgxSeeder   seed.DB
	merchant    dto.Merchant
	wallets     []map[string]string
	gigWallet   map[string]string
	user        map[string]any
	acc         string
	merchantKey seed.Seed
	token       string
}

func TestWalletDelete(t *testing.T) {
	w := &walletDeleteTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	w.Instance, w.dropDb = test.Initiate("../../../../")
	w.pgxSeeder = &test.PgxSeeder{
		DB: w.Conn,
	}
	w.apiTest.InitializeServer(w.Server)
	w.apiTest.RunTest(t, "wallet delete test", &src.TestOptions{
		Paths: []string{
			"feature/delete-wallet.feature",
		},
	}, w.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := w.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (w *walletDeleteTest) aMerchantIsRegisteredInTheSystem(req *godog.Table) error {
	body, err := w.apiTest.ReadRow(req, nil, true)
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
		DB:   w.pgxSeeder,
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

	w.merchant, ok = pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	token, tokenID, err := w.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	w.merchantKey = seed.Seed{
		Name: "merchant_keys",
		DB:   w.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchant_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":             uuid.New(),
				"token_id":       tokenID,
				"webhook_secret": w.Platform.Token.GenerateRandomKey(),
				"merchant_id":    m.ID,
				"status":         constant.StatusActive,
			},
		},
	}

	if err = w.merchantKey.Feed(); err != nil {
		return err
	}

	w.token = token

	return w.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   w.State.AuthDomains.Merchant.ID,
	})
}

func (w *walletDeleteTest) theMerchantHasAnExistingWallet(req *godog.Table) error {
	var err error

	w.wallets, err = w.apiTest.ReadRowsToMapString(req)
	if err != nil {
		return err
	}

	for _, wallet := range w.wallets {
		// Create accounting account for the wallet
		account, err := w.Platform.Acc.CreateAccount(
			context.Background(), accounting_client.CreateAccountRequest{
				ParentID:      w.State.AccountingParams.MerchantsAccountParentID,
				AccountHolder: w.merchant.ID.String(),
				Name:          wallet["name"],
				Balance:       decimal.NewFromFloat(1000.00),
			})
		if err != nil {
			return err
		}

		wallet["wallet_id"] = account.Data.ID
		wallet["merchant_id"] = w.merchant.ID.String()
		wallet["id"] = uuid.New().String()

		walletSeed := seed.Seed{
			Name: "wallet",
			DB:   w.pgxSeeder,
			Data: test.PgxSeederTable{
				TableName:      "wallets",
				PrimaryKeyName: "id",
				Data:           wallet,
			},
		}

		if err := walletSeed.Feed(); err != nil {
			return err
		}

		if wallet["type"] == string(constant.WalletTypeGig) {
			w.gigWallet = wallet
		}
	}

	return nil
}

func (w *walletDeleteTest) iSendADeleteRequestForTheGIGWallet() error {
	w.apiTest.Method = http.MethodDelete

	w.apiTest.URL = fmt.Sprintf("/api/v2/merchants/"+w.merchant.ID.String()+"/wallets/%s", w.gigWallet["id"])
	w.apiTest.SetHeader("Content-Type", "application/json")
	w.apiTest.SetHeader("Authorization", "Bearer "+w.acc)

	w.apiTest.SendRequest()

	return nil
}

func (w *walletDeleteTest) theWalletShouldBeDeleted() error {
	if err := w.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	if _, err := w.PersistDB.GetWalletByID(context.Background(), db.GetWalletByIDParams{
		ID:         uuid.MustParse(w.gigWallet["id"]),
		MerchantID: sql.UUIDOrNull(w.merchant.ID),
	}); err == nil {
		return fmt.Errorf("expected wallet to be DELETED")
	}

	return nil
}

func (w *walletDeleteTest) iSendADeleteRequestForTheMainWallet() error {
	w.apiTest.Method = http.MethodDelete

	wallet, err := w.PersistDB.GetPrimaryWalletByMerchantID(context.Background(), w.merchant.ID)
	if err != nil {
		return err
	}

	w.apiTest.URL = fmt.Sprintf("/api/v2/merchants/"+w.merchant.ID.String()+"/wallets/%s", wallet.ID)
	w.apiTest.SetHeader("Content-Type", "application/json")
	w.apiTest.SetHeader("Authorization", "Bearer "+w.acc)

	w.apiTest.SendRequest()

	return nil
}

func (w *walletDeleteTest) iAmLoggedInAsAMerchantUserWithPermissions(perm string) error {
	err := w.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           w.user,
	})
	if err != nil {
		return err
	}

	user, ok := w.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	w.acc, err = sso.GetAccessTokenFor(user, &w.Platform.SSO)
	if err != nil {
		return err
	}

	return w.iHaveTheCreateWalletPermission(perm)
}

func (w *walletDeleteTest) iHaveTheCreateWalletPermission(perm string) error {
	user, ok := w.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := w.merchant.ID.String()
	_, err := w.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (w *walletDeleteTest) theRequestShouldFailWithError(errorMsg string) error {
	if errorMsg == "wallet not found" {
		if err := w.apiTest.AssertStatusCode(http.StatusNotFound); err != nil {
			return err
		}
	} else {
		if err := w.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
			return err
		}
	}

	return w.apiTest.AssertStringValueOnPathInResponse("error.message", errorMsg)
}

func (w *walletDeleteTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			w.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := w.PersistDB.TruncateTable(ctx, w.Logger, []string{
			"wallets",
			"users",
			"merchant_keys",
			"merchants",
		}); err != nil {
			return ctx, err
		}

		return ctx, nil
	})

	// Setup steps
	ctx.Step(`^A merchant is registered in the system$`, w.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^the merchant has an existing wallet$`, w.theMerchantHasAnExistingWallet)
	ctx.Step(`^I am logged in as a merchant user with "([^"]*)" permissions$`,
		w.iAmLoggedInAsAMerchantUserWithPermissions)
	// Wallet deletion
	ctx.Step(`^I send a DELETE request for the GIG wallet$`, w.iSendADeleteRequestForTheGIGWallet)
	ctx.Step(`^I send a DELETE request for the main wallet$`, w.iSendADeleteRequestForTheMainWallet)
	ctx.Step(`^the wallet should be deleted$`, w.theWalletShouldBeDeleted)
	ctx.Step(`^I send a DELETE request for the wallet again$`, w.iSendADeleteRequestForTheGIGWallet)
	ctx.Step(`^the request should fail with "([^"]*)" error$`, w.theRequestShouldFailWithError)
}
