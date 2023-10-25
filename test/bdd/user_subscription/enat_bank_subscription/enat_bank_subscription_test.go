package enatbanksubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"

	"go.uber.org/zap"
)

type enatbankSubscriptionTest struct {
	test.Instance
	apiTest      src.ApiTest
	pgxSeeder    seed.DB
	merchant     dto.Merchant
	branch       dto.Branch
	product      dto.Product
	price        []dto.Price
	customer     dto.Customer
	method       dto.PaymentMethod
	currency     dto.Currency
	subscription dto.UserSubscription
	Discount     dto.CreateDiscountParams
	planName     string
}

func TestEnatBankSubscription(t *testing.T) {
	p := &enatbankSubscriptionTest{}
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
				"features/enat_bank_subscription.feature",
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

func (s *enatbankSubscriptionTest) theProductHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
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
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.price)
	if err != nil {
		return err
	}
	mID, err := uuid.Parse("40623a89-8f64-4312-95a9-5d67c120d123")
	if err != nil {
		return err
	}
	//seed test merchant data
	s.merchant = dto.Merchant{
		ID:              mID,
		Name:            "Twof Capital",
		Email:           "test@twofcapital.com",
		PhoneNumber:     "0988888888",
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
	//seed test branch data
	s.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         s.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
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
		PhoneNumber: "0910101010",
		Email:       "kebede@gmail.com",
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
	//seed test payment method data
	s.method = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "ENAT_BANK",
		Name:                     "ENAT_BANK",
		Status:                   constant.StatusActive,
		WebSupport:               constant.StatusBoolYes,
		BillSupport:              constant.StatusBoolYes,
		RecurringSupport:         constant.StatusBoolYes,
		RequirePaymentInitiation: constant.StatusBoolNO,
		PayoutSupport:            constant.StatusBoolYes,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data:           &s.method,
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
				"id":                        s.price[i].ID,
				"name":                      s.price[i].Name,
				"product_id":                s.price[i].ProductID,
				"currency_id":               s.price[i].CurrencyID,
				"description":               s.price[i].Description,
				"amount":                    s.price[i].Amount,
				"expiration":                s.price[i].Expiration,
				"frequency":                 s.price[i].Frequency,
				"recurring_cycle":           s.price[i].RecurringCycle,
				"grace_period":              s.price[i].GracePeriod,
				"immediate_cancell_require": s.price[i].ImmediateCancelRequire,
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

func (s *enatbankSubscriptionTest) theUserAlreadySubscribeFor(plan string) error {
	for i, v := range s.price {
		if v.Name == plan {
			s.planName = plan
			s.subscription.Customer = &s.customer
			s.subscription.Price = &s.price[i]
			s.subscription.ID = uuid.New()
			s.subscription.ThirdPartyID = uuid.New().String()

			err := s.pgxSeeder.Feed(test.PgxSeederTable{
				TableName:      "user_subscriptions",
				PrimaryKeyName: "id",
				Data: map[string]any{
					"id":             s.subscription.ID,
					"third_party_id": s.subscription.ThirdPartyID,
					"customer_id":    s.customer.ID,
					"price_id":       s.price[i].ID,
					"call_back_url":  s.merchant.CallbackURL,
					"return_url":     s.merchant.ReturnURL,
				},
			})
			if err != nil {
				s.Instance.Logger.Error(context.Background(),
					"error unable to seed user subscription prices", zap.Error(err))
				return err
			}
		}
	}
	return nil
}

func (s *enatbankSubscriptionTest) theUserSendsCheckoutSubscriptionRequestWithEnatbank() error {
	request := dto.CheckoutSubscription{
		PaymentMethod:   s.method.ID,
		PaymentPlatform: dto.PaymentPlatformWEB,
	}
	body, err := json.Marshal(&request)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "unable to marshal payment method data")
		s.Instance.Logger.Error(context.Background(),
			"unable to marshal payment method data", zap.Error(er))
		return err
	}
	s.apiTest.Body = string(body)
	s.apiTest.URL = fmt.Sprintf("%s/%s/%s", "/v2/subscriptions", s.subscription.ID.String(), "checkout")
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SendRequest()
	return nil
}

func (s *enatbankSubscriptionTest) theSystemShouldReturnTopayURLForTheUser() error {

	if err := s.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	subscriptionResponse := enatbank.EBSubscriptionRespone{}
	err := s.apiTest.UnmarshalResponseBodyPath("data", &subscriptionResponse)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal user subscription response")
		s.Instance.Logger.Error(context.Background(),
			"unable to unmarshal test user subscription response", zap.Error(er))
		return err
	}
	err = s.apiTest.AssertEqual(subscriptionResponse.ErrorCode, 0)
	if err != nil {
		return err
	}
	userSub, err := s.Instance.PersistDB.Queries.GetUserSubscriptionByID(context.Background(),
		db.GetUserSubscriptionByIDParams{
			ID: s.subscription.ID,
		})
	if err != nil {
		return err
	}
	if s.Discount.DiscountCode != "" {
		if userSub.DiscountID.UUID == uuid.Nil {
			return fmt.Errorf("User Should have Discount")
		}
	} else {
		if userSub.DiscountID.UUID != uuid.Nil {
			return fmt.Errorf("User Should not have Discount")
		}
	}
	return nil
}
func (s *enatbankSubscriptionTest) theMerchantHasDiscountsWithTheFollowingDetails(discount *godog.Table) error {
	body, err := s.apiTest.ReadRow(discount, []src.Type{
		{
			Column: "max_redemption",
			Kind:   src.Number,
		},
		{
			Column: "max_redemption_per_user",
			Kind:   src.Number,
		},
		{
			Column: "number_of_cycles",
			Kind:   src.Number,
		},
		{
			Column: "amount",
			Kind:   src.Number,
		},
		{
			Column: "discount_code",
			Kind:   src.String,
		},
		{
			Column: "currency",
			Kind:   src.String,
		},
		{
			Column: "effective_to",
			Kind:   src.Any,
		},
		{
			Column: "effective_from",
			Kind:   src.Any,
		},
		{
			Column: "max_budget",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.Discount)
	if err != nil {
		return err
	}
	s.Discount.CurrencyID = s.currency.ID
	for _, p := range s.price {
		s.Discount.PriceIds = append(s.Discount.PriceIds, p.ID)
	}
	_, err = s.Conn.Exec(context.Background(), createMerchantDiscountnew,
		s.Discount.DiscountCode,
		s.merchant.ID,
		s.Discount.PriceIds,
		nil,
		sql.Int64OrNull(s.Discount.MaxBudget),
		sql.Int64OrNull(s.Discount.MaxRedemption),
		s.Discount.MaxRedemptionPerUser,
		s.Discount.EffectiveTo,
		s.Discount.EffectiveFrom,
		db.DurationEnum(s.Discount.Duration),
		sql.Int64OrNull(s.Discount.NumberOfCycles),
		db.DiscountType(s.Discount.DiscountType),
		s.Discount.Amount,
		s.Discount.CurrencyID,
	)
	if err != nil {
		s.Instance.Logger.Error(context.Background(),
			"error unable to seed discount_codes", zap.Error(err))
		return err
	}
	return nil
}

func (s *enatbankSubscriptionTest) theUserSendsCheckoutSubscriptionRequestWithEnatbankIncludingDiscountCode() error {
	request := dto.CheckoutSubscription{
		PaymentMethod:   s.method.ID,
		PaymentPlatform: dto.PaymentPlatformWEB,
		DiscountCode:    s.Discount.DiscountCode,
	}
	body, err := json.Marshal(&request)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "unable to marshal payment method data")
		s.Instance.Logger.Error(context.Background(),
			"unable to marshal payment method data", zap.Error(er))
		return err
	}
	s.apiTest.Body = string(body)
	s.apiTest.URL = fmt.Sprintf("%s/%s/%s", "/v2/subscriptions", s.subscription.ID.String(), "checkout")
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SendRequest()
	return nil
}
func (s *enatbankSubscriptionTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, sc *godog.Scenario) (context.Context, error) {
		s.apiTest.Method = http.MethodPost
		s.apiTest.SetHeader("Content-Type", "application/json")
		return ctx, nil
	})
	ctx.Step(`^the user already subscribe for "([^"]*)"$`, s.theUserAlreadySubscribeFor)
	ctx.Step(`^the product has the following subscription plans:$`, s.theProductHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the system should return topay url for the user$`, s.theSystemShouldReturnTopayURLForTheUser)
	ctx.Step(`^the user sends checkout subscription request with enatbank$`,
		s.theUserSendsCheckoutSubscriptionRequestWithEnatbank)
	ctx.Step(`^the merchant has discounts with the following details:$`,
		s.theMerchantHasDiscountsWithTheFollowingDetails)
	ctx.Step(`^the user sends checkout subscription request with enatbank including discountCode$`,
		s.theUserSendsCheckoutSubscriptionRequestWithEnatbankIncludingDiscountCode)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := s.Instance.PersistDB.TruncateTable(context.Background(), s.Instance.Logger,
			[]string{"user_subscription_payment_methods", "payment_intents",
				"user_subscriptions", "discounts", "discount_codes", "prices",
				"currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			s.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}

const (
	createMerchantDiscountnew = `-- name: CreateMerchantDiscountnew :one
	WITH inserted_discount_codes AS (
	  INSERT INTO "discount_codes" ("code", "merchant_id")
	  VALUES ($1, $2) ON CONFLICT ("code", "merchant_id") where (deleted_at is null)
	  DO
	  UPDATE SET "updated_at" = now() RETURNING id, code, merchant_id, status, created_at, updated_at, deleted_at
	),
	inserted_discount AS (
	  INSERT INTO "discounts" ("discount_codes_id","price_ids","payment_method_ids",
	  "max_budget","max_redemption","max_redemption_per_user","effective_to",
	  "effective_from","duration","number_of_cycles","discount_type","amount","currency_id")
	  VALUES (
		(SELECT id FROM inserted_discount_codes),
		$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,$13,$14
	  ) 
	  RETURNING 
	  "id","discount_codes_id","price_ids","payment_method_ids",
	  "max_budget","max_redemption","max_redemption_per_user","effective_to",
	  "effective_from","duration","number_of_cycles","discount_type","amount",
	  "currency_id","status","created_at","updated_at"
	)
	SELECT 1
	FROM inserted_discount AS d
	INNER JOIN inserted_discount_codes AS md ON d.discount_codes_id = md.id
	`
)
