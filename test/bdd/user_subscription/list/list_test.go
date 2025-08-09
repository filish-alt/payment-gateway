package getusersubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type listUserSubscriptionsTest struct {
	test.Instance
	apiTest                       src.ApiTest
	pgxSeeder                     seed.DB
	merchant                      dto.Merchant
	branch                        dto.Branch
	product                       dto.Product
	paymentMethod                 dto.PaymentMethod
	customer                      []dto.Customer
	currency                      dto.Currency
	userSubscription              []dto.CreateUserSubscription
	userSubscriptionPaymentMethod []dto.UserSubscriptionPaymentMethod
	user                          map[string]any
	acc                           string
}

func TestListUserSubscriptionsList(t *testing.T) {
	p := &listUserSubscriptionsTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("list-user-subscriptions-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "list user subscriptions test",
		&src.TestOptions{
			Paths: []string{
				"feature/list.feature",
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
func (s *listUserSubscriptionsTest) thereAreListOfRegisteredUserSubscriptions(subscriptions *godog.Table) error {
	body, err := s.apiTest.ReadRows(subscriptions, []src.Type{
		{
			Column: "id",
			Kind:   src.Any,
		},
		{
			Column: "price_id",
			Kind:   src.Any,
		},
		{
			Column: "last_paid",
			Kind:   src.Any,
		},
		{
			Column: "next_payment_expected",
			Kind:   src.Any,
		},
		{
			Column: "total_cycles_paid",
			Kind:   src.Number,
		},
		{
			Column: "remark",
			Kind:   src.String,
		},
		{
			Column: "processor_initiated",
			Kind:   src.String,
		},
		{
			Column: "trial_start",
			Kind:   src.Any,
		},
		{
			Column: "trial_end",
			Kind:   src.Any,
		},
		{
			Column: "current_period_start",
			Kind:   src.Any,
		},
		{
			Column: "current_period_end",
			Kind:   src.Any,
		},
		{
			Column: "third_party_id",
			Kind:   src.Any,
		},
		{
			Column: "cancel_at_period_end",
			Kind:   src.Any,
		},
		{
			Column: "require_payment_initiation",
			Kind:   src.Any,
		},
		{
			Column: "status",
			Kind:   src.Any,
		},
	}, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.userSubscription)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.customer)
	if err != nil {
		return err
	}
	//seed test merchant data
	s.merchant = dto.Merchant{
		ID:              uuid.New(),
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
		s.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}
	//test paymentMethod data
	s.paymentMethod = dto.PaymentMethod{
		ID:    uuid.New(),
		Label: "telebirrWallet",
		Name:  constant.Telebirr,
		Logo:  "tele",
		// Status: dto.StatusBoolYES,
	}

	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    s.paymentMethod.ID,
			"label": s.paymentMethod.Label,
			"name":  s.paymentMethod.Name,
			"logo":  s.paymentMethod.Logo,
		},
	})
	if err != nil {
		s.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))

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
		s.Logger.Error(context.Background(),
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
			"description": "Sewasew music stream",
			"merchant_id": s.product.MerchantID,
		},
	})
	if err != nil {
		s.Logger.Error(context.Background(),
			"error unable to seed test product", zap.Error(err))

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
		s.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}
	//seed test currency data
	for i, v := range s.userSubscription {
		phone := ""
		if i == 0 {
			phone = "251912121212"
		} else {
			phone = "2519" + utils.GenerateRandomDigits(8)
		}

		s.customer[i].MerchantID = s.merchant.ID
		s.customer[i].FullName = "abebe kebede"
		s.customer[i].PhoneNumber = phone
		s.customer[i].Email = "abebe@gmail.com"
		s.customer[i].Status = constant.StatusActive

		err = s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "customers",
			PrimaryKeyName: "id",
			Data:           &s.customer[i],
		})
		if err != nil {
			s.Logger.Error(context.Background(),
				"error unable to seed test customer", zap.Error(err))

			return err
		}

		err = s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                       v.PriceID,
				"name":                     "sewasew weekly subscription",
				"product_id":               s.product.ID,
				"currency_id":              s.currency.ID,
				"description":              "sewasew weekly subscription",
				"amount":                   "10",
				"frequency":                constant.FrequencyWeekly,
				"recurring_cycle":          "10",
				"grace_period":             "1 day 2 hour",
				"frequency_interval":       1,
				"immediate_cancel_require": constant.StatusBoolNO,
			},
		})
		if err != nil {
			s.Logger.Error(context.Background(),
				"error unable to seed test prices", zap.Error(err))

			return err
		}
	}

	for i, v := range s.userSubscription {
		s.userSubscription[i].ReturnURL = s.merchant.ReturnURL
		s.userSubscription[i].CallBackURL = s.merchant.CallbackURL
		userSubID := uuid.New()

		err = s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_subscriptions",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":             userSubID,
				"customer_id":    s.customer[i].ID,
				"price_id":       v.PriceID,
				"status":         constant.StatusActive,
				"third_party_id": v.ThirdPartyID,
				"call_back_url":  s.merchant.CallbackURL,
				"return_url":     s.merchant.ReturnURL,
			},
		})
		if err != nil {
			er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
			s.Logger.Named("Create User Subscription Mandate Test").Error(context.Background(),
				"unable to create user subscription", zap.Error(er))

			return err
		}

		s.userSubscriptionPaymentMethod = append(s.userSubscriptionPaymentMethod, dto.UserSubscriptionPaymentMethod{
			ID:                 uuid.New(),
			UserSubscriptionID: userSubID,
			PaymentMethodID:    s.paymentMethod.ID,
			Status:             constant.StatusProcessing,
		})

		err = s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_subscription_payment_methods",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                   s.userSubscriptionPaymentMethod[i].ID,
				"user_subscription_id": s.userSubscriptionPaymentMethod[i].UserSubscriptionID,
				"payment_method_id":    s.userSubscriptionPaymentMethod[i].PaymentMethodID,
				"status":               s.userSubscriptionPaymentMethod[i].Status,
			},
		})
		if err != nil {
			s.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test paymentMethod", zap.Error(err))

			return err
		}
	}

	return nil
}

func (s *listUserSubscriptionsTest) theSystemShouldReturnUserSubscriptionsList() error {
	var err error
	if err = s.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	response := []dto.UserSubscriptionDetail{}
	if err = s.apiTest.UnmarshalResponseBodyPath("data", &response); err != nil {
		return err
	}
	//assert customer information
	for _, v := range s.userSubscription {
		var err error
		for _, re := range response {
			if err = utils.StructEqual(v, re, []string{
				"ThirdPartyID",
				"ReturnURL",
				"CallBackURL",
			}); err == nil {
				break
			}
		}

		if err != nil {
			return err
		}
	}

	return s.apiTest.AssertEqual(len(response), len(s.userSubscription))
}
func (s *listUserSubscriptionsTest) theResponseStatusCodeShouldBe(arg1 int) error {
	return s.apiTest.AssertStatusCode(arg1)
}
func (s *listUserSubscriptionsTest) theUserSendGetListOfUserSubscriptionsRequest() error {
	s.apiTest.URL = "/api/v2/merchants/" + s.merchant.ID.String() + "/subscriptions"
	s.apiTest.Method = http.MethodGet
	s.apiTest.SetHeader("Content-Type", "application/json")
	// send the request
	s.apiTest.SendRequest()

	return nil
}
func (s *listUserSubscriptionsTest) iAmLoggedInAsACustomerUser() error {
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
	if err != nil {
		return err
	}

	_, err = s.Module.Auth.HandleSession(context.Background(), user, dto.ClientInfo{
		DeviceFingerprint: "test-device-fingerprint",
	})

	return err
}
func (s *listUserSubscriptionsTest) theUserSendGetListOfCustomerSubscriptionsRequest() error {
	s.apiTest.URL = "/api/v2/subscriptions"
	s.apiTest.Method = http.MethodGet
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SetHeader("Authorization", "Bearer "+s.acc)
	s.apiTest.SetHeader("X-Device-Fingerprint", "test-device-fingerprint")
	// send the request
	s.apiTest.SendRequest()

	return nil
}
func (s *listUserSubscriptionsTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^there are list of registered user subscriptions:$`, s.thereAreListOfRegisteredUserSubscriptions)
	ctx.Step(`^the system should return User subscriptions list$`, s.theSystemShouldReturnUserSubscriptionsList)
	ctx.Step(`^the response status code should be (\d+)$`, s.theResponseStatusCodeShouldBe)
	ctx.Step(`^the user send get list of user subscriptions request$`, s.theUserSendGetListOfUserSubscriptionsRequest)
	ctx.Step(`^I am logged in as a customer user$`, s.iAmLoggedInAsACustomerUser)
	ctx.Step(`^the user send get list of customer subscriptions request$`,
		s.theUserSendGetListOfCustomerSubscriptionsRequest)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		s.userSubscriptionPaymentMethod = nil
		err := s.PersistDB.TruncateTable(context.Background(), s.Logger,
			[]string{
				"user_subscription_payment_methods",
				"user_subscriptions",
				"prices",
				"currencies",
				"products",
				"branches",
				"customers",
				"payment_methods",
				"merchants",
				"users",
			})

		if err != nil {
			s.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
