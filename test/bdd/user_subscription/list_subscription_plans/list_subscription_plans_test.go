package listsubscriptionplans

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
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type listSubscriptionPlansTest struct {
	test.Instance
	apiTest                     src.ApiTest
	pgxSeeder                   seed.DB
	products                    []dto.Product
	currency                    dto.Currency
	merchant                    dto.Merchant
	user                        map[string]any
	accessToken                 string
	hasValidToken               bool
	deviceFingerprint           string
	ssoID                       string
	shouldHaveDeviceFingerprint bool
}

func TestListSubscriptionPlans(t *testing.T) {
	p := &listSubscriptionPlansTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}

	var ok bool

	p.ssoID, ok = p.user["sso_id"].(string)
	if !ok {
		t.Fatalf("sso_id is not a string")
	}

	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("list-subscription-plans-test")
	p.pgxSeeder = &test.PgxSeeder{DB: p.Conn}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "list subscription plans",
		&src.TestOptions{Paths: []string{"features/list_subscription_plans.feature"}},
		p.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

// Background step implementations
func (s *listSubscriptionPlansTest) iHaveAValidUserAccount() error {
	return s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           s.user,
	})
}

func (s *listSubscriptionPlansTest) iHaveAValidDeviceFingerprint(fingerprint string) error {
	s.shouldHaveDeviceFingerprint = true
	s.deviceFingerprint = fingerprint

	return nil
}

func (s *listSubscriptionPlansTest) iAmAuthenticatedWithAValidJWTToken() error {
	accessToken, err := sso.GetAccessTokenFor(s.ssoID, &s.Platform.SSO)
	if err != nil {
		return err
	}

	s.accessToken = accessToken
	s.hasValidToken = true

	_, err = s.Module.Auth.HandleSession(context.Background(), s.ssoID, dto.ClientInfo{
		DeviceFingerprint: s.deviceFingerprint,
	})

	return err
}

func (s *listSubscriptionPlansTest) thereAreAListOfSubscriptionProducts(products *godog.Table) error {
	body, err := s.apiTest.ReadRows(products, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &s.products); err != nil {
		return err
	}
	// seed a merchant for product foreign key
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
	if err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           s.merchant}); err != nil {
		s.Logger.Error(context.Background(), "error unable to seed merchant", zap.Error(err))
		return err
	}
	// seed products
	for i := range s.products {
		s.products[i].ID = uuid.New()

		s.products[i].MerchantID = s.merchant.ID
		if err := s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "products",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":          s.products[i].ID,
				"name":        s.products[i].Name,
				"description": s.products[i].Description,
				"status":      s.products[i].Status,
				"merchant_id": s.products[i].MerchantID,
			},
		}); err != nil {
			s.Logger.Error(context.Background(), "error unable to seed test products", zap.Error(err))
			return err
		}
	}
	// currency and one price to make first product a plan-bearing product
	s.currency = dto.Currency{ID: uuid.New(), Name: "ETB", Code: "ETB", Status: constant.StatusActive}
	if err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           s.currency}); err != nil {
		return err
	}

	if len(s.products) > 0 {
		if err := s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                 uuid.New(),
				"name":               "Sample Plan",
				"product_id":         s.products[0].ID,
				"currency_id":        s.currency.ID,
				"description":        "sample plan",
				"amount":             "100",
				"expiration":         time.Now().AddDate(1, 0, 0),
				"frequency":          constant.FrequencyMonthly,
				"frequency_interval": 1,
				"recurring_cycle":    1,
				"status":             constant.StatusActive,
			},
		}); err != nil {
			return err
		}
	}

	return nil
}

func (s *listSubscriptionPlansTest) theUserSendsListSubscriptionPlansRequest() error {
	s.apiTest.URL = "/api/v2/subscriptions/plans"
	s.apiTest.SetHeader("Content-Type", "application/json")

	if s.shouldHaveDeviceFingerprint {
		s.apiTest.SetHeader("X-Device-Fingerprint", s.deviceFingerprint)
	} else {
		s.apiTest.SetHeader("X-Device-Fingerprint", "")
	}

	if s.hasValidToken {
		s.apiTest.SetHeader("Authorization", "Bearer "+s.accessToken)
	}

	s.apiTest.SendRequest()

	return nil
}

func (s *listSubscriptionPlansTest) theUserShouldGetTheListOfSubscriptionProducts() error {
	if err := s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	var got []dto.Product
	if err := s.apiTest.UnmarshalResponseBodyPath("data", &got); err != nil {
		er := errors.ErrInternalServerError.Wrap(err, "unable to unmarshal products response")
		s.Logger.Error(context.Background(), "unable to unmarshal products response", zap.Error(er))

		return err
	}
	// ensure each seeded product exists by matching Name and Status
	for _, want := range s.products {
		var matched = fmt.Errorf("not found")

		for _, g := range got {
			if err := utils.StructEqual(want, g, []string{"Name", "Status"}); err == nil {
				matched = nil
				break
			}
		}

		if matched != nil {
			return matched
		}
	}

	return nil
}

func (s *listSubscriptionPlansTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.apiTest.Method = http.MethodGet
		s.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})
	// Background steps
	ctx.Step(`^I have a valid user account$`, s.iHaveAValidUserAccount)
	ctx.Step(`^I have a valid device fingerprint "([^"]*)"$`, s.iHaveAValidDeviceFingerprint)
	ctx.Step(`^I am authenticated with a valid JWT token$`, s.iAmAuthenticatedWithAValidJWTToken)
	ctx.Step(`^there are a list of subscription products:$`, s.thereAreAListOfSubscriptionProducts)
	ctx.Step(`^the user sends list subscription plans request$`, s.theUserSendsListSubscriptionPlansRequest)
	ctx.Step(`^the user should get the list of subscription products$`,
		s.theUserShouldGetTheListOfSubscriptionProducts)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := s.PersistDB.TruncateTable(context.Background(), s.Logger,
			[]string{
				"prices",
				"currencies",
				"products",
				"merchants",
				"users"}); err != nil {
			s.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
