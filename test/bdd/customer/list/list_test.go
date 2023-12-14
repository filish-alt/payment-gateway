package createusersubscription

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"paymentgateway/internal/constant"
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

type getCustomersTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	merchant  dto.Merchant
	customers []dto.Customer
}

func TestGetCustomers(t *testing.T) {
	p := &getCustomersTest{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("get-customers-list-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "get customers",
		&src.TestOptions{
			Paths: []string{
				"features/list.feature",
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
func (s *getCustomersTest) iAmLoggedInAndHaveAPermission() error {
	// TODO: to be implemented
	return nil
}

func (s *getCustomersTest) thereAreAListOfRegisteredCustomers(customers *godog.Table) error {
	body, err := s.apiTest.ReadRows(customers, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.customers)
	if err != nil {
		return err
	}

	//seed merchant
	//seed test merchant data
	s.merchant = dto.Merchant{
		ID:              uuid.New(),
		Name:            "Twof Capital",
		Email:           "test@twofcapital.com",
		PhoneNumber:     "251988888888",
		Address:         "Bole, Addis Ababa, Ethiopia",
		MerchantName:    "test one merchant",
		LicenseDocument: "testmerchant.jpg",
		LicenseNumber:   "123456789",
		TINNumber:       "123456789",
		Secret:          "test12",
		Logo:            "test.merchant.jpg",
		Recurring:       "twofcapital.com",
		Detail:          "this is test merchant info",
		ReturnURL:       "https://twofcapital.com",
		CallbackURL:     "https://twofcapital.com",
		Status:          constant.StatusActive,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           s.merchant,
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	//seed payment methods
	for _, v := range s.customers {

		v.MerchantID = s.merchant.ID
		v.ID = uuid.New()
		err = s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "customers",
			PrimaryKeyName: "id",
			Data:           v,
		})
		if err != nil {
			s.Instance.Logger.Error(context.Background(),
				"error unable to seed test products", zap.Error(err))
			return err
		}
	}
	return nil
}
func (s *getCustomersTest) theUserSendsGetCustomersListRequest() error {
	s.apiTest.URL = "/v2/system/customers"
	s.apiTest.Method = http.MethodGet
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SendRequest()
	return nil
}

func (s *getCustomersTest) theUserShouldGetTheListOfCustomers() error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	customers := []dto.Customer{}
	err := s.apiTest.UnmarshalResponseBodyPath("data", &customers)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal customers list response")
		s.Instance.Logger.Error(context.Background(),
			"unable to unmarshal customers list response", zap.Error(er))
		return err
	}

	//assert customer information
	for _, v := range s.customers {
		var err error
		for _, re := range customers {
			if err = utils.StructEqual(v, re, []string{
				"FullName",
				"Email",
				"PhoneNumber",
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
func (s *getCustomersTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		s.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^I am logged in and have a permission$`, s.iAmLoggedInAndHaveAPermission)
	ctx.Step(`^there are a list of registered customers:$`,
		s.thereAreAListOfRegisteredCustomers)
	ctx.Step(`^the user sends get customers list request$`, s.theUserSendsGetCustomersListRequest)
	ctx.Step(`^the user should get the list of customers$`, s.theUserShouldGetTheListOfCustomers)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := s.Instance.PersistDB.TruncateTable(context.Background(), s.Instance.Logger,
			[]string{"customers", "merchants"})
		if err != nil {
			s.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
