package createusersubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"

	"go.uber.org/zap"
)

type getProductsTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	products  []dto.Product
	currency  dto.Currency
	merchant  dto.Merchant
	user      map[string]any
	acc       string
}

func TestGetProducts(t *testing.T) {
	p := &getProductsTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("get-payment-methods-list-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "get payment methods",
		&src.TestOptions{
			Paths: []string{
				"features/get_products.feature",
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
func (s *getProductsTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := s.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &s.merchant)
	if err != nil {
		s.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}

	s.merchant.ID = uuid.New()
	if err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           s.merchant,
	}); err != nil {
		return err
	}

	return s.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: s.merchant.ID.String(),
		DomainID:   s.State.AuthDomains.Merchant.ID,
	})
}

func (s *getProductsTest) thereAreAListOfRegisteredProducts(products *godog.Table) error {
	body, err := s.apiTest.ReadRows(products, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.products)
	if err != nil {
		return err
	}

	//seed payment methods
	for i, v := range s.products {

		v.ID = uuid.New()
		s.products[i].ID = v.ID
		v.MerchantID = s.merchant.ID

		err = s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "products",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":          v.ID,
				"name":        v.Name,
				"status":      v.Status,
				"description": v.Description,
				"merchant_id": v.MerchantID,
			},
		})
		if err != nil {
			s.Instance.Logger.Error(context.Background(),
				"error unable to seed test products", zap.Error(err))
			return err
		}
	}
	//test currency data
	s.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           s.currency,
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test currency data", zap.Error(err))
		return err
	}

	//seed test prices and test currencies
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "prices",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"name":               "Sewasew Music Monthly Subscription",
			"product_id":         s.products[0].ID,
			"currency_id":        s.currency.ID,
			"description":        "Sewasew Music Monthly Subscription",
			"amount":             "100",
			"expiration":         time.Now().AddDate(1, 1, 1),
			"frequency":          constant.FrequencyMonthly,
			"frequency_interval": 2,
			"recurring_cycle":    2,
		},
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test prices", zap.Error(err))
		return err
	}

	return nil
}
func (s *getProductsTest) theUserSendsGetProductsRequest() error {
	s.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/products", s.merchant.ID)
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SetHeader("Authorization", "Bearer "+s.acc)
	s.apiTest.SendRequest()
	return nil
}

func (s *getProductsTest) theUserShouldGetTheListOfProducts() error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	products := []dto.Product{}
	err := s.apiTest.UnmarshalResponseBodyPath("data", &products)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal payment method response")
		s.Instance.Logger.Error(context.Background(),
			"unable to unmarshal test user subscription response", zap.Error(er))
		return err
	}

	//assert customer information
	for _, v := range s.products {
		var err error
		for _, re := range products {
			if err = utils.StructEqual(v, re, []string{
				"Name",
				"Status",
			}); err == nil {
				break
			}
		}
		if err != nil {
			return err
		}
	}

	return nil
}

func (s *getProductsTest) iAmLoggedInAsAMerchantUser() error {
	err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           s.user,
	})
	if err != nil {
		return err
	}
	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	s.acc, err = sso.GetAccessTokenFor(user, &s.Platform.SSO)
	return err
}

func (s *getProductsTest) iHaveThePermission(perm string) error {
	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := s.merchant.ID.String()
	_, err := s.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}
func (s *getProductsTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.apiTest.Method = http.MethodGet
		s.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^a merchant has been registered in the system$`, s.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^there are a list of registered products:$`,
		s.thereAreAListOfRegisteredProducts)
	ctx.Step(`^the user sends get products request$`, s.theUserSendsGetProductsRequest)
	ctx.Step(`^the user should get the list of productd$`, s.theUserShouldGetTheListOfProducts)
	ctx.Step(`^I am logged in as a merchant user$`, s.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, s.iHaveThePermission)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := s.Instance.PersistDB.TruncateTable(context.Background(), s.Instance.Logger,
			[]string{"prices", "currencies", "products", "merchants", "users"})
		if err != nil {
			s.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
