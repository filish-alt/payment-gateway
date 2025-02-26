package getlistofmerchantkeys

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type getListOfMerchantKeysTest struct {
	test.Instance
	apiTest      src.ApiTest
	pgxSeeder    seed.DB
	merchant     dto.Merchant
	user         map[string]any
	merchantKeys []dto.MerchantKey
	acc          string
}

func TestGetListOfMerchantKeys(t *testing.T) {
	p := &getListOfMerchantKeysTest{user: map[string]any{
		"id":     "7a628b40-8a65-4f6d-9a45-46b825feb4cb",
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("get-list-of-merchant-keys")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "get merchant keys",
		&src.TestOptions{
			Paths: []string{
				"features/get_list_of_merchant_keys.feature",
			},
		},
		p.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		},
	)
}

func (g *getListOfMerchantKeysTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := g.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &g.merchant)
	if err != nil {
		g.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}

	g.merchant.ID = uuid.New()
	if err := g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           g.merchant,
	}); err != nil {
		return err
	}
	return g.Platform.Opa.CreateTenant(context.Background(),
		opa.CreateTenant{
			TenantName: g.merchant.ID.String(),
			DomainID:   g.State.AuthDomains.Merchant.ID,
		})
}

func (g *getListOfMerchantKeysTest) iAmLoggedInAsAMerchantUser() error {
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

	return err
}

func (g *getListOfMerchantKeysTest) iHaveThePermission(perm string) error {
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := g.merchant.ID.String()
	_, err := g.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}
	return nil
}

func (g *getListOfMerchantKeysTest) aMerchantHasTheFollowingRegisteredMerchantKeys(keys *godog.Table) error {
	data, err := g.apiTest.ReadRows(keys, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(data), &g.merchantKeys); err != nil {
		g.Logger.Error(context.Background(),
			"unable to unmarshal merchant key list feature file", zap.Error(err))
		return err
	}

	for i := 0; i < len(g.merchantKeys); i++ {
		g.merchantKeys[i].ID = uuid.New()
		g.merchantKeys[i].TokenID = uuid.New()

		err := g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "merchant_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":             g.merchantKeys[i].ID,
				"token_id":       g.merchantKeys[i].TokenID,
				"webhook_secret": g.merchantKeys[i].WebhookSecret,
				"status":         g.merchantKeys[i].Status,
				"merchant_id":    g.merchant.ID,
			},
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *getListOfMerchantKeysTest) iSendRequestToRetrieveTheListOfMerchantKeys() error {
	g.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/merchant_keys", g.merchant.ID)
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SendRequest()
	return nil
}

func (g *getListOfMerchantKeysTest) iShouldReceiveAListOfMerchantKeys() error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	merchantKeysResponse := []dto.MerchantKey{}
	if err := g.apiTest.UnmarshalResponseBodyPath("data", &merchantKeysResponse); err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal merchant key list response")
		g.Instance.Logger.Error(context.Background(),
			"unable to unmarshal merchant key list response", zap.Error(er))
		return err
	}

	if err := g.apiTest.AssertEqual(len(merchantKeysResponse), len(g.merchantKeys)); err != nil {
		return err
	}

	// assert merchant key information
	var err error
	for _, v := range merchantKeysResponse {
		for _, k := range g.merchantKeys {
			err = utils.StructEqual(v, k, []string{
				"ID",
				"TokenID",
				"WebhookSecret",
				"Status",
			})
			if err == nil {
				break
			}
		}
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *getListOfMerchantKeysTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant has been registered in the system:$`, g.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, g.iHaveThePermission)
	ctx.Step(`^a merchant has the following registered merchant keys:$`, g.aMerchantHasTheFollowingRegisteredMerchantKeys)
	ctx.Step(`^I send a request to retrieve the list of merchant keys$`, g.iSendRequestToRetrieveTheListOfMerchantKeys)
	ctx.Step(`^I should receive a list of merchant keys$`, g.iShouldReceiveAListOfMerchantKeys)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := g.Instance.PersistDB.TruncateTable(context.Background(), g.Logger,
			[]string{"merchant_keys", "users", "merchants"})
		if err != nil {
			g.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
