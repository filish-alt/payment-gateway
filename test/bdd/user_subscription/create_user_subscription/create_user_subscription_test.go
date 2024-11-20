package createusersubscription

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	util "paymentgateway/platform/utils"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"

	"go.uber.org/zap"
)

type createUserSubscriptionTest struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	merchant      dto.Merchant
	branch        dto.Branch
	product       dto.Product
	price         []dto.Price
	customer      dto.Customer
	currency      dto.Currency
	paymentMethod dto.PaymentMethod
	merchantKey   map[string]any
	token         string
	planName      string
}

func TestCreateUserSubscription(t *testing.T) {
	p := &createUserSubscriptionTest{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("create-user-subscription-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "create user subscription test",
		&src.TestOptions{
			Paths: []string{
				"features/create_user_subscription.feature",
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
func (s *createUserSubscriptionTest) theProductHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
	body, err := s.apiTest.ReadRows(plans, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
		{
			Column: "expiration",
			Kind:   src.Any,
		},
		{
			Column: "recurring_cycle",
			Kind:   src.Number,
		},
		{
			Column: "frequency_interval",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.price)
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

	token, tokenID, err := s.Platform.Token.CreatePasetoToken(s.merchant.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}
	webHookSecret := s.Platform.Token.GenerateRandomKey()

	s.merchantKey = map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webHookSecret,
		"merchant_id":    s.merchant.ID,
		"status":         constant.StatusActive,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           s.merchantKey,
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	s.token = token
	//seed test branch data
	s.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         s.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "251988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           s.branch,
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}
	//seed test product data
	s.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		BranchID:    s.branch.ID,
		Description: "Sewasew music stream",
		MerchantID:  s.merchant.ID,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          s.product.ID,
			"name":        s.product.Name,
			"branch_id":   s.branch.ID,
			"merchant_id": s.product.MerchantID,

			"description": "Sewasew music stream",
		},
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
		return err
	}

	//seed test currency data
	s.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  s.merchant.ID,
		FullName:    "abebe kebede",
		PhoneNumber: "251999999999",
		Email:       "abebe@gmail.com",
		Status:      constant.StatusActive,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &s.customer,
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))
		return err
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
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	s.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "ENAT_BANK",
		Name:                     "ENAT_BANK",
		Status:                   constant.StatusActive,
		WebSupport:               constant.StatusBoolYes,
		BillSupport:              constant.StatusBoolYes,
		RecurringSupport:         constant.StatusBoolYes,
		RequirePaymentInitiation: constant.StatusBoolNO,
		PayoutSupport:            constant.StatusBoolYes,
		RequireAccount:           constant.StatusBoolYes,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data:           &s.paymentMethod,
	})
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))
		return err
	}
	//add test  prices
	for i := 0; i < len(s.price); i++ {

		s.price[i].CurrencyID = s.currency.ID
		s.price[i].ProductID = s.product.ID
		s.price[i].ID = uuid.New()
		s.price[i].GracePeriod = "1 day 2 hour"
		s.price[i].ImmediateCancelRequire = constant.StatusBoolNO

		err = s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                       s.price[i].ID,
				"name":                     s.price[i].Name,
				"product_id":               s.price[i].ProductID,
				"currency_id":              s.price[i].CurrencyID,
				"description":              s.price[i].Description,
				"amount":                   s.price[i].Amount,
				"expiration":               s.price[i].Expiration,
				"frequency":                s.price[i].Frequency,
				"frequency_interval":       s.price[i].FrequencyInterval,
				"recurring_cycle":          s.price[i].RecurringCycle,
				"grace_period":             s.price[i].GracePeriod,
				"immediate_cancel_require": s.price[i].ImmediateCancelRequire,
			},
		})
		if err != nil {
			s.Instance.Logger.Error(context.Background(),
				"error unable to seed test prices", zap.Error(err))
			return err
		}
	}

	return nil
}

func (s *createUserSubscriptionTest) theCustomerSelectsASubscriptionPlanFromTheListOfPlans(plan string) error {
	hash, err := util.GenerateHash(uuid.NewString(), 8)
	if err != nil {
		return err
	}
	userSubscription := dto.CreateUserSubscription{
		ThirdPartyID: hash,
	}
	for i, v := range s.price {
		if v.Name == plan {
			s.planName = plan
			userSubscription.PriceID = s.price[i].ID
		}
	}
	userSubscription.Customer = dto.Customer{
		ID:          s.customer.ID,
		FullName:    s.customer.FullName,
		Email:       s.customer.Email,
		PhoneNumber: s.customer.PhoneNumber,
	}
	userSubscription.PaymentMethodList = []uuid.UUID{s.paymentMethod.ID}
	body, err := json.Marshal(&userSubscription)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "unable to marshal user subscription data")
		s.Instance.Logger.Error(context.Background(),
			"unable to marshal test user subscription data", zap.Error(er))
		return err
	}
	s.apiTest.Body = string(body)
	return nil
}

func (s *createUserSubscriptionTest) theUserSendsCreateUserSubscriptionRequest() error {
	s.apiTest.URL = "/v2/subscriptions"
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SetHeader("Authorization", "Bearer "+s.token)
	s.apiTest.SendRequest()
	return nil
}

func (s *createUserSubscriptionTest) theSubscriptionShouldBeCreatedSuccessfully() error {
	var err error
	if err = s.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	userSubscriptionResponse := dto.UserSubscription{}
	err = s.apiTest.UnmarshalResponseBodyPath("data", &userSubscriptionResponse)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal user subscription response")
		s.Instance.Logger.Error(context.Background(),
			"unable to unmarshal test user subscription response", zap.Error(er))
		return err
	}

	//assert customer information
	if err := utils.StructEqual(s.customer, dto.Customer{
		FullName:    userSubscriptionResponse.Customer.FullName,
		PhoneNumber: userSubscriptionResponse.Customer.PhoneNumber,
		Email:       userSubscriptionResponse.Customer.Email,
	}, []string{
		"FullName",
		"PhoneNumber",
		"Email",
	}); err != nil {
		return err
	}

	// assert price information
	for _, v := range s.price {
		if v.Name == userSubscriptionResponse.Price.Name {
			if err := utils.StructEqual(s.price[0], dto.Price{
				Amount:     userSubscriptionResponse.Price.Amount,
				Name:       userSubscriptionResponse.Price.Name,
				ID:         userSubscriptionResponse.Price.ID,
				ProductID:  userSubscriptionResponse.Price.ProductID,
				CurrencyID: userSubscriptionResponse.Price.CurrencyID,
			}, []string{
				"Amount",
				"Name",
				"ID",
				"ProductID",
				"CurrencyID",
			}); err != nil {
				return err
			}
		}
	}

	return nil
}
func (s *createUserSubscriptionTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.apiTest.Method = http.MethodPost
		s.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^the customer selects a subscription plan from the list of plans "([^"]*)"$`,
		s.theCustomerSelectsASubscriptionPlanFromTheListOfPlans)
	ctx.Step(`^the product has the following subscription plans:$`, s.theProductHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the subscription should be created successfully$`, s.theSubscriptionShouldBeCreatedSuccessfully)
	ctx.Step(`^the user sends create user subscription request$`, s.theUserSendsCreateUserSubscriptionRequest)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := s.Instance.PersistDB.TruncateTable(context.Background(), s.Instance.Logger,
			[]string{"user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchant_keys", "merchants"})
		if err != nil {
			s.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
