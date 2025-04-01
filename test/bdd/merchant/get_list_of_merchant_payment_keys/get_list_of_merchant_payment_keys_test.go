package getlistofmerchantpaymentkeys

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

type getListOfMerchantPaymentKeysTest struct {
	test.Instance
	apiTest             src.ApiTest
	pgxSeeder           seed.DB
	merchant            dto.Merchant
	user                map[string]any
	merchantPaymentKeys []dto.MerchantPaymentKey
	paymentMethods      []dto.PaymentMethod
	acc                 string
}

func TestGetListOfMerchantKeys(t *testing.T) {
	g := &getListOfMerchantPaymentKeysTest{user: map[string]any{
		"id":     "7a628b40-8a65-4f6d-9a45-46b825feb4cb",
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	g.Instance = instance
	g.Instance.Logger.Named("get-list-of-merchant-payment-keys")
	g.pgxSeeder = &test.PgxSeeder{
		DB: g.Conn,
	}
	g.apiTest.InitializeServer(g.Instance.Server)
	g.apiTest.RunTest(t, "get merchant payment keys",
		&src.TestOptions{
			Paths: []string{
				"features/get_list_of_merchant_payment_keys.feature",
			},
		},
		g.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		},
	)
}

func (g *getListOfMerchantPaymentKeysTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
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

func (g *getListOfMerchantPaymentKeysTest) thereAreAListOfPaymentMethods(methods *godog.Table) error {
	body, err := g.apiTest.ReadRows(methods, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &g.paymentMethods)
	if err != nil {
		return err
	}

	//seed payment methods
	for i, v := range g.paymentMethods {
		g.paymentMethods[i].ID = uuid.New()
		v.ID = g.paymentMethods[i].ID

		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_methods",
			PrimaryKeyName: "id",
			Data:           v,
		})
		if err != nil {
			g.Instance.Logger.Error(context.Background(),
				"error unable to seed test payment methods", zap.Error(err))
			return err
		}
	}
	return nil
}

func (g *getListOfMerchantPaymentKeysTest) iAmLoggedInAsAMerchantUser() error {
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

func (g *getListOfMerchantPaymentKeysTest) iHaveThePermission(perm string) error {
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

func (g *getListOfMerchantPaymentKeysTest) aMerchantHasTheFollowingRegisteredMerchantPaymentKeys(
	keys *godog.Table) error {
	data, err := g.apiTest.ReadRows(keys, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(data), &g.merchantPaymentKeys); err != nil {
		g.Logger.Error(context.Background(),
			"unable to unmarshal merchant payment key list feature file", zap.Error(err))
		return err
	}

	for i := 0; i < len(g.merchantPaymentKeys); i++ {
		g.merchantPaymentKeys[i].ID = uuid.New()
		g.merchantPaymentKeys[i].TokenID = uuid.New()
		g.merchantPaymentKeys[i].PaymentMethodID = g.paymentMethods[i].ID

		err := g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "merchant_payment_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                g.merchantPaymentKeys[i].ID,
				"token_id":          g.merchantPaymentKeys[i].TokenID,
				"client_id":         g.merchantPaymentKeys[i].ClientID,
				"status":            g.merchantPaymentKeys[i].Status,
				"merchant_id":       g.merchant.ID,
				"payment_method_id": g.merchantPaymentKeys[i].PaymentMethodID,
			},
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (g *getListOfMerchantPaymentKeysTest) iSendRequestToRetrieveTheListOfMerchantPaymentKeys() error {
	g.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/merchant_payment_keys", g.merchant.ID)
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SendRequest()
	return nil
}

func (g *getListOfMerchantPaymentKeysTest) iShouldReceiveAListOfMerchantPaymentKeys() error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	paymentKeysResponse := []dto.MerchantPaymentKey{}
	if err := g.apiTest.UnmarshalResponseBodyPath("data", &paymentKeysResponse); err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal merchant payment key list response")
		g.Instance.Logger.Error(context.Background(),
			"unable to unmarshal merchant payment key list response", zap.Error(er))
		return err
	}

	if err := g.apiTest.AssertEqual(len(paymentKeysResponse), len(g.merchantPaymentKeys)); err != nil {
		return err
	}

	// assert merchant payment key information
	var err error
	for _, v := range paymentKeysResponse {
		for _, k := range g.merchantPaymentKeys {
			err = utils.StructEqual(v, k, []string{
				"ID",
				"TokenID",
				"ClientID",
				"Status",
				"PaymentMethodID",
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

func (g *getListOfMerchantPaymentKeysTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant has been registered in the system:$`, g.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^there are a list of payment methods:$`, g.thereAreAListOfPaymentMethods)
	ctx.Step(`^I am logged in as a merchant user$`, g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, g.iHaveThePermission)
	ctx.Step(`^a merchant has the following registered merchant payment keys:$`,
		g.aMerchantHasTheFollowingRegisteredMerchantPaymentKeys)
	ctx.Step(`^I send a request to retrieve the list of merchant payment keys$`,
		g.iSendRequestToRetrieveTheListOfMerchantPaymentKeys)
	ctx.Step(`^I should receive a list of merchant payment keys$`, g.iShouldReceiveAListOfMerchantPaymentKeys)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := g.Instance.PersistDB.TruncateTable(context.Background(), g.Logger,
			[]string{"merchant_payment_keys", "users", "merchants"})
		if err != nil {
			g.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
