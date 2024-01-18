package createusersubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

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

type getMerchantDetailTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	merchant  dto.Merchant
	user      map[string]any
	acc       string
}

func TestGetMerchantDetail(t *testing.T) {
	p := &getMerchantDetailTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("get-merchant-detail-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "get merchant detail",
		&src.TestOptions{
			Paths: []string{
				"features/get_merchant_detail.feature",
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

func (s *getMerchantDetailTest) iAmLoggedInAsAMerchantUser() error {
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

func (s *getMerchantDetailTest) iHaveThePermission(perm string) error {

	if err := s.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: "system",
		DomainID:   s.State.AuthDomains.System.ID,
	}); err != nil {
		s.Logger.Error(context.Background(), "unable to create tenant", zap.Error(err))
	}

	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	_, err := s.AssignRole(user, "system", "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}
	return nil
}
func (s *getMerchantDetailTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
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
func (s *getMerchantDetailTest) theUserSendsGetMerchantDetailRequest() error {

	s.apiTest.URL = fmt.Sprintf("/v2/system/merchants/%s", s.merchant.ID.String())
	s.apiTest.Method = http.MethodGet
	s.apiTest.SetHeader("Authorization", "Bearer "+s.acc)
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SendRequest()
	return nil
}

func (s *getMerchantDetailTest) theUserShouldGetTheMerchantDetailInformation() error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	merchant := dto.Merchant{}
	err := s.apiTest.UnmarshalResponseBodyPath("data", &merchant)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal merchant detail method response")
		s.Instance.Logger.Error(context.Background(),
			"unable to unmarshal test user subscription response", zap.Error(er))
		return err
	}

	//assert merchant information

	return utils.StructEqual(s.merchant, merchant, []string{
		"Name",
		"Email",
		"PhoneNumber",
		"Address",
		"MerchantName",
		"LicenseNumber",
		"TINNumber",
		"Status",
		"WalletID",
		"CallbackURL",
	})
}
func (s *getMerchantDetailTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		s.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^a merchant has been registered in the system:$`, s.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^the user sends get merchant detail request "([^"]*)"$`, s.theUserSendsGetMerchantDetailRequest)
	ctx.Step(`^the user should get the merchant detail information$`, s.theUserShouldGetTheMerchantDetailInformation)
	ctx.Step(`^I am logged in as a merchant user$`, s.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, s.iHaveThePermission)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := s.Instance.PersistDB.TruncateTable(context.Background(), s.Instance.Logger,
			[]string{"merchants", "users"})
		if err != nil {
			s.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
