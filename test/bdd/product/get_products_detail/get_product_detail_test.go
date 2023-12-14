package createusersubscription

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"

	"go.uber.org/zap"
)

type getProductDetailTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	products  []dto.Product
	merchant  dto.Merchant
	productID string
}

func TestGetProductDetail(t *testing.T) {
	p := &getProductDetailTest{}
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
				"features/get_product_detail.feature",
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
func (s *getProductDetailTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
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
	return s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           s.merchant,
	})
}

func (s *getProductDetailTest) thereAreAListOfRegisteredProducts(products *godog.Table) error {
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
	return nil
}
func (s *getProductDetailTest) theUserSendsGetProductDetailRequest(product string) error {

	for _, v := range s.products {
		if v.Name == product {
			s.productID = v.ID.String()
		}
	}
	s.apiTest.URL = "/v2/merchants/" + s.merchant.ID.String() + "/products/" + s.productID
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SendRequest()
	return nil
}

func (s *getProductDetailTest) theUserShouldGetTheProductDetail() error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	product := dto.Product{}
	err := s.apiTest.UnmarshalResponseBodyPath("data", &product)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal payment method response")
		s.Instance.Logger.Error(context.Background(),
			"unable to unmarshal test user subscription response", zap.Error(er))
		return err
	}

	//assert customer information
	for _, v := range s.products {
		if err = utils.StructEqual(v, product, []string{
			"Name",
			"Status",
		}); err == nil {
			break
		}
	}

	if err != nil {
		return err
	}

	return nil
}
func (s *getProductDetailTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		s.apiTest.Method = http.MethodGet
		s.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^a merchant has been registered in the system$`, s.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^there are a list of registered products:$`,
		s.thereAreAListOfRegisteredProducts)
	ctx.Step(`^the user sends get product detail request "([^"]*)"$`, s.theUserSendsGetProductDetailRequest)
	ctx.Step(`^the user should get the product detail information$`, s.theUserShouldGetTheProductDetail)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := s.Instance.PersistDB.TruncateTable(context.Background(), s.Instance.Logger,
			[]string{"products", "merchants"})
		if err != nil {
			s.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
