package get_merchant_detail_by_code

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type getMerchantByCodeTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	merchant  dto.Merchant
	user      map[string]any
	acc       string
}

func TestGetMerchantDetailByCode(t *testing.T) {
	p := &getMerchantByCodeTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("get-merchant-detail-by-code-test")
	p.pgxSeeder = &test.PgxSeeder{DB: p.Conn}
	p.apiTest.InitializeServer(p.Server)

	p.apiTest.RunTest(t, "get-merchant-detail-by-code",
		&src.TestOptions{Paths: []string{"features/get_merchant_detail_by_code.feature"}},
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

func (s *getMerchantByCodeTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := s.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &s.merchant); err != nil {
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

func (s *getMerchantByCodeTest) iAmLoggedInAsAUser() error {
	if err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           s.user,
	}); err != nil {
		return err
	}

	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	acc, err := sso.GetAccessTokenFor(user, &s.Platform.SSO)
	if err != nil {
		return err
	}

	s.acc = acc

	_, err = s.Module.Auth.HandleSession(context.Background(), user, dto.ClientInfo{
		DeviceFingerprint: "test-device-fingerprint",
	})
	if err != nil {
		return err
	}

	return nil
}

func (s *getMerchantByCodeTest) iRequestToGetMerchantDetailByCode(code string) error {
	s.apiTest.URL = fmt.Sprintf("/api/v2/merchants/code/%s", code)
	s.apiTest.Method = http.MethodGet
	s.apiTest.SetHeader("Authorization", "Bearer "+s.acc)
	s.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SendRequest()

	return nil
}

func (s *getMerchantByCodeTest) iShouldGetTheMerchantDetailInformationByCode() error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	merchant := dto.Merchant{}
	if err := s.apiTest.UnmarshalResponseBodyPath("data", &merchant); err != nil {
		er := errors.ErrInternalServerError.Wrap(err, "unable to unmarshal merchant by code method response")
		s.Logger.Error(context.Background(), "unable to unmarshal response", zap.Error(er))

		return err
	}

	// Check expected fields match and code is set
	if merchant.MerchantCode != s.merchant.MerchantCode {
		return fmt.Errorf("expected merchant_code %s, got %s", s.merchant.MerchantCode, merchant.MerchantCode)
	}

	return nil
}

func (s *getMerchantByCodeTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})

	ctx.Step(`^a merchant has been registered in the system:$`, s.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a user$`, s.iAmLoggedInAsAUser)
	ctx.Step(`^I request to get merchant detail by code "([^"]*)"$`, s.iRequestToGetMerchantDetailByCode)
	ctx.Step(`^I should get the merchant detail information by code$`, s.iShouldGetTheMerchantDetailInformationByCode)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := s.PersistDB.TruncateTable(context.Background(), s.Logger, []string{"merchants", "users"}); err != nil {
			return ctx, err
		}

		return ctx, nil
	})
}
