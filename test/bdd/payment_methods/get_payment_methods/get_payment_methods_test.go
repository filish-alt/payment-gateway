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

type getPaymentMethodsTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	methods   []dto.PaymentMethod
}

func TestGetPaymentMethods(t *testing.T) {
	p := &getPaymentMethodsTest{}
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
				"features/get_payment_methods.feature",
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

func (s *getPaymentMethodsTest) thereAreAListOfPaymentMethods(methods *godog.Table) error {
	body, err := s.apiTest.ReadRows(methods, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.methods)
	if err != nil {
		return err
	}

	//seed payment methods
	for i, v := range s.methods {
		s.methods[i].ID = uuid.New()
		v.ID = s.methods[i].ID

		err = s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_methods",
			PrimaryKeyName: "id",
			Data:           v,
		})
		if err != nil {
			s.Instance.Logger.Error(context.Background(),
				"error unable to seed test payment methods", zap.Error(err))
			return err
		}
	}
	return nil
}
func (s *getPaymentMethodsTest) theUserSendsGetPaymentMethodsRequest() error {
	s.apiTest.URL = "/v2/payment-methods"
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SendRequest()
	return nil
}

func (s *getPaymentMethodsTest) theUserShouldGetTheListOfPaymentMethods() error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	methods := []dto.PaymentMethod{}
	err := s.apiTest.UnmarshalResponseBodyPath("data", &methods)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal payment method response")
		s.Instance.Logger.Error(context.Background(),
			"unable to unmarshal test user subscription response", zap.Error(er))
		return err
	}

	//assert customer information
	for _, v := range s.methods {
		var err error
		for _, re := range methods {
			if err = utils.StructEqual(v, re, []string{
				"Name",
				"Label",
				"Logo",
				"WebSupport",
				"BillSupport",
				"RecurringSupport",
				"PayoutSupport",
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
func (s *getPaymentMethodsTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		s.apiTest.Method = http.MethodGet
		s.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^there are a list of payment methods:$`,
		s.thereAreAListOfPaymentMethods)
	ctx.Step(`^the user sends get payment methods request$`, s.theUserSendsGetPaymentMethodsRequest)
	ctx.Step(`^the user should get the list of payment methods$`, s.theUserShouldGetTheListOfPaymentMethods)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := s.Instance.PersistDB.TruncateTable(context.Background(), s.Instance.Logger,
			[]string{"payment_methods"})
		if err != nil {
			s.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
