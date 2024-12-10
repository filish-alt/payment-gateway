package createusersubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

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

type getCustomersTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	merchant  dto.Merchant
	customers []dto.Customer
	user      map[string]any
	acc       string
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
func (s *getCustomersTest) iAmLoggedInAsAMerchantUser() error {
	s.user = map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}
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

func (s *getCustomersTest) iHaveThePermission(perm string) error {
	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := s.merchant.ID.String()
	_, err := s.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}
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
	if err := s.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: s.merchant.ID.String(),
		DomainID:   s.State.AuthDomains.Merchant.ID,
	}); err != nil {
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
	s.apiTest.URL = fmt.Sprintf("/v2/merchants/%s/customers", s.merchant.ID.String())
	s.apiTest.Method = http.MethodGet
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SetHeader("Authorization", "Bearer "+s.acc)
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
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^I am logged in as a merchant user$`,
		s.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`,
		s.iHaveThePermission)
	ctx.Step(`^there are a list of registered customers:$`,
		s.thereAreAListOfRegisteredCustomers)
	ctx.Step(`^the user sends get customers list request$`, s.theUserSendsGetCustomersListRequest)
	ctx.Step(`^the user should get the list of customers$`, s.theUserShouldGetTheListOfCustomers)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := s.Instance.PersistDB.TruncateTable(context.Background(), s.Instance.Logger,
			[]string{"users", "customers", "merchants"})
		if err != nil {
			s.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		s.user = nil
		return ctx, nil
	})
}
