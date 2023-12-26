package getusersubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/nexus.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/gorilla/websocket"
	"github.com/posener/wstest"
	"go.uber.org/zap"
)

type createUserSubscriptionTest struct {
	test.Instance
	apiTest          src.ApiTest
	pgxSeeder        seed.DB
	merchant         dto.Merchant
	branch           dto.Branch
	product          dto.Product
	price            []dto.Price
	customer         dto.Customer
	currency         dto.Currency
	userSubscription dto.UserSubscription
	webConn          *websocket.Conn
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
				"feature/get_user_subscription.feature",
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
			"description": "Sewasew music stream",
			"merchant_id": s.product.MerchantID,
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
		PhoneNumber: "0999999999",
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
				"frequency_interval":        1,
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
	s.userSubscription = dto.UserSubscription{
		ID:           uuid.New(),
		ThirdPartyID: uuid.NewString(),
		Price:        dto.Price{ID: s.price[0].ID},
		Customer:     dto.Customer{ID: s.customer.ID},
		Status:       constant.StatusProcessing,
	}
	err = s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":             s.userSubscription.ID,
			"customer_id":    s.userSubscription.Customer.ID,
			"price_id":       s.userSubscription.Price.ID,
			"status":         s.userSubscription.Status,
			"third_party_id": s.userSubscription.ThirdPartyID,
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
	return nil
}

func (s *createUserSubscriptionTest) theSystemShouldReturnTheSubscriptionDetails() error {
	return nil
}
func (s *createUserSubscriptionTest) CheckWebsocketFunction() error {
	req := dto.PaymentVerification{
		ID:          s.userSubscription.ID.String(),
		PaymentType: constant.PaymentTypeRecurring,
	}
	data, err := json.Marshal(req)
	if err != nil {
		return err
	}
	err = s.webConn.WriteJSON(nexus.Message{
		ID:   uuid.Nil,
		Type: "checkout:payment_verifier",
		Data: data,
	})
	if err != nil {
		return err
	}
	time.Sleep(time.Second * 10)
	_, res, err := s.webConn.ReadMessage()
	if err != nil {
		return err
	}
	response := dto.PaymentVerificationRespnse{}
	err = s.apiTest.UnmarshalJSONAt(res, "data.data", &response)
	if err != nil {
		return err
	}
	if response.Status != constant.StatusProcessing {
		return fmt.Errorf("status should be: %v",
			constant.StatusProcessing)
	}
	// Query := fmt.Sprintf("update user_subscriptions set status='ACTIVE' where id='%v'", s.userSubscription.ID.String())
	// _, err = s.Conn.Exec(context.Background(), Query)
	// // _, err = s.Instance.PersistDB.Queries.UpdateUserSubscription(context.Background(), db.UpdateUserSubscriptionParams{
	// // 	ID: s.userSubscription.ID,
	// // 	Status: db.NullSubscriptionStatus{
	// // 		SubscriptionStatus: db.SubscriptionStatusACTIVE,
	// // 		Valid:              true,
	// // 	},
	// // })
	// if err != nil {
	// 	return err
	// }
	// _, res, err = s.webConn.ReadMessage()
	// if err != nil {
	// 	return err
	// }
	// response = dto.PaymentVerificationRespnse{}
	// err = s.apiTest.UnmarshalJSONAt(res, "data.data", &response)
	// if err != nil {
	// 	return err
	// }
	// if response.Status != constant.StatusActive {
	// 	return fmt.Errorf("status should be: %v",
	// 		constant.StatusActive)
	// }
	return nil
}
func (s *createUserSubscriptionTest) theUserRequestsTheirSubscriptionWithTheValidID() error {
	url := "ws://localhost:8000/v2/payment_verification"
	d := wstest.NewDialer(s.Instance.Server)
	c, resp, err := d.Dial(url, nil)
	if err != nil {
		return err
	}
	defer c.Close()
	if got, want := resp.StatusCode, http.StatusSwitchingProtocols; got != want {
		return fmt.Errorf("resp.StatusCode = %q, want %q", got, want)
	}
	s.webConn = c
	err = s.CheckWebsocketFunction()
	if err != nil {
		return err
	}
	return nil
}
func (s *createUserSubscriptionTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^the product has the following subscription plans:$`, s.theProductHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the system should return the subscription details$`, s.theSystemShouldReturnTheSubscriptionDetails)
	ctx.Step(`^the user requests their subscription with the valid ID$`, s.theUserRequestsTheirSubscriptionWithTheValidID)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := s.Instance.PersistDB.TruncateTable(context.Background(), s.Instance.Logger,
			[]string{"user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			s.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
