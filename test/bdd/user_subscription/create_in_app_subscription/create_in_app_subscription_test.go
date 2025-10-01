package createinappsubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type createInAppSubscriptionTest struct {
	test.Instance
	apiTest                     src.ApiTest
	pgxSeeder                   seed.DB
	merchant                    dto.Merchant
	branch                      dto.Branch
	product                     dto.Product
	prices                      []dto.Price
	currency                    dto.Currency
	user                        map[string]any
	accessToken                 string
	hasValidToken               bool
	deviceFingerprint           string
	ssoID                       string
	shouldHaveDeviceFingerprint bool
}

func TestCreateInAppSubscription(t *testing.T) {
	p := &createInAppSubscriptionTest{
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
	p.Logger.Named("create-in-app-subscription-test")
	p.pgxSeeder = &test.PgxSeeder{DB: p.Conn}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "create in-app subscription",
		&src.TestOptions{Paths: []string{"features/create_in_app_subscription.feature"}},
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
func (s *createInAppSubscriptionTest) iHaveAValidUserAccount() error {
	return s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           s.user,
	})
}

func (s *createInAppSubscriptionTest) iHaveAValidDeviceFingerprint(fingerprint string) error {
	s.shouldHaveDeviceFingerprint = true
	s.deviceFingerprint = fingerprint

	return nil
}

func (s *createInAppSubscriptionTest) iAmAuthenticatedWithAValidJWTToken() error {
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

func (s *createInAppSubscriptionTest) aMerchantHasBeenRegisteredInTheSystem() error {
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

	return s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           s.merchant})
}

func (s *createInAppSubscriptionTest) theProductHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
	body, err := s.apiTest.ReadRows(plans, []src.Type{
		{Column: "amount", Kind: src.Number},
		{Column: "expiration", Kind: src.Any},
		{Column: "recurring_cycle", Kind: src.Number},
		{Column: "frequency_interval", Kind: src.Number},
	}, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &s.prices); err != nil {
		return err
	}
	// optional: create a branch for completeness
	s.branch = dto.Branch{ID: uuid.New(), MerchantID: s.merchant.ID, Name: "HQ",
		IsDefault: constant.StatusBoolYes, Status: constant.StatusActive}
	if err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           s.branch}); err != nil {
		return err
	}
	// product
	s.product = dto.Product{ID: uuid.New(), Name: "Sewasew Music Stream", BranchID: s.branch.ID,
		MerchantID: s.merchant.ID, Description: "test product", Status: constant.StatusActive}
	if err := s.pgxSeeder.Feed(test.PgxSeederTable{TableName: "products", PrimaryKeyName: "id",
		Data: map[string]any{"id": s.product.ID, "name": s.product.Name, "branch_id": s.product.BranchID,
			"merchant_id": s.product.MerchantID, "description": s.product.Description, "status": s.product.Status,
		}}); err != nil {
		return err
	}
	// currency
	s.currency = dto.Currency{ID: uuid.New(), Name: "ETB", Code: "ETB", Status: constant.StatusActive}
	if err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName: "currencies", PrimaryKeyName: "id", Data: s.currency}); err != nil {
		return err
	}
	// prices
	for i := range s.prices {
		s.prices[i].ID = uuid.New()
		s.prices[i].ProductID = s.product.ID
		s.prices[i].CurrencyID = s.currency.ID
		s.prices[i].GracePeriod = "1 day"
		s.prices[i].ImmediateCancelRequire = constant.StatusBoolNO

		s.prices[i].Status = constant.StatusActive
		if err := s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                       s.prices[i].ID,
				"name":                     s.prices[i].Name,
				"product_id":               s.prices[i].ProductID,
				"currency_id":              s.prices[i].CurrencyID,
				"description":              s.prices[i].Description,
				"amount":                   s.prices[i].Amount,
				"expiration":               s.prices[i].Expiration,
				"frequency":                s.prices[i].Frequency,
				"frequency_interval":       s.prices[i].FrequencyInterval,
				"recurring_cycle":          s.prices[i].RecurringCycle,
				"grace_period":             s.prices[i].GracePeriod,
				"immediate_cancel_require": s.prices[i].ImmediateCancelRequire,
				"status":                   s.prices[i].Status,
			}}); err != nil {
			return err
		}
	}

	return nil
}

func (s *createInAppSubscriptionTest) theUserSendsCreateInAppSubscriptionRequestFor(plan string) error {
	// find price id by plan name
	var priceID uuid.UUID

	for _, v := range s.prices {
		if v.Name == plan {
			priceID = v.ID
			break
		}
	}

	if priceID == uuid.Nil {
		return fmt.Errorf("plan %s not found", plan)
	}

	payload := dto.CreateInAppSubscription{
		PriceID:    priceID,
		MerchantID: s.merchant.ID,
		// ReturnURL omitted to use merchant default
	}

	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	s.apiTest.URL = "/api/v2/subscriptions/in-app"
	s.apiTest.Method = http.MethodPost
	s.apiTest.Body = string(b)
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

func (s *createInAppSubscriptionTest) theInAppSubscriptionShouldBeCreatedSuccessfully() error {
	if err := s.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}
	// Optional: verify response contains expected price id
	resp := dto.UserSubscription{}
	if err := s.apiTest.UnmarshalResponseBodyPath("data", &resp); err != nil {
		er := errors.ErrInternalServerError.Wrap(err, "unable to unmarshal in-app subscription response")
		s.Logger.Error(context.Background(),
			"unable to unmarshal in-app subscription response", zap.Error(er))

		return err
	}
	// find selected price from seeded list
	var expected dto.Price
	for _, v := range s.prices {
		if v.ID == resp.Price.ID {
			expected = v
			break
		}
	}

	if expected.ID == uuid.Nil {
		return fmt.Errorf("response price not matching any seeded price")
	}

	return nil
}

func (s *createInAppSubscriptionTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.apiTest.Method = http.MethodPost
		s.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})
	// Background steps
	ctx.Step(`^a merchant has been registered in the system$`, s.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^I have a valid user account$`, s.iHaveAValidUserAccount)
	ctx.Step(`^I have a valid device fingerprint "([^"]*)"$`, s.iHaveAValidDeviceFingerprint)
	ctx.Step(`^I am authenticated with a valid JWT token$`, s.iAmAuthenticatedWithAValidJWTToken)
	ctx.Step(`^the product has the following subscription plans:$`,
		s.theProductHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the user sends create in-app subscription request for "([^"]*)"$`,
		s.theUserSendsCreateInAppSubscriptionRequestFor)
	ctx.Step(`^the in-app subscription should be created successfully$`,
		s.theInAppSubscriptionShouldBeCreatedSuccessfully)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := s.PersistDB.TruncateTable(context.Background(), s.Logger,
			[]string{
				"user_subscriptions",
				"prices", "currencies",
				"products", "branches",
				"users",
				"merchants"}); err != nil {
			s.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
