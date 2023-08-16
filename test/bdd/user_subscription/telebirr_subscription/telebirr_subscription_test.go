package createmandate

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type TelebirrSubscription struct {
	test.Instance
	apiTest          src.ApiTest
	pgxSeeder        seed.DB
	merchant         dto.Merchant
	branch           dto.Branch
	product          dto.Product
	price            []dto.Price
	customer         dto.Customer
	currency         dto.Currency
	paymentMethod    dto.PaymentMethod
	userSubscription dto.UserSubscription
}

func TestCreateSubscriptionPriceConfig(t *testing.T) {
	p := &TelebirrSubscription{}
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
				"feature/create_price.feature",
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
func (t *TelebirrSubscription) aCompanyHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
	body, err := t.apiTest.ReadRows(plans, []src.Type{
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

	err = json.Unmarshal([]byte(body), &t.price)
	if err != nil {
		return err
	}
	//seed test merchant data
	t.merchant = dto.Merchant{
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
		Status:          dto.StatusActive,
	}

	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           t.merchant,
	})
	if err != nil {
		t.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	//seed test branch data
	t.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         t.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          dto.StatusBoolYes,
		Status:             dto.StatusActive,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           t.branch,
	})
	if err != nil {
		t.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}
	//seed test product data
	t.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		BranchID:    t.branch.ID,
		Description: "Sewasew music stream",
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":          t.product.ID,
			"name":        t.product.Name,
			"branch_id":   t.branch.ID,
			"description": "Sewasew music stream",
		},
	})
	if err != nil {
		t.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
		return err
	}

	//seed test currency data
	t.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  t.merchant.ID,
		FullName:    "abebe kebede",
		PhoneNumber: "0999999999",
		Email:       "abebe@gmail.com",
		Status:      dto.StatusActive,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &t.customer,
	})

	if err != nil {
		t.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))
		return err
	}

	//test currency data
	t.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: dto.StatusActive,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           t.currency,
	})
	if err != nil {
		t.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	//add test  prices
	for i := range t.price {
		t.price[i].CurrencyID = t.currency.ID
		t.price[i].ProductID = t.product.ID
		t.price[i].ID = uuid.New()

		err = t.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":              t.price[i].ID,
				"name":            t.price[i].Name,
				"product_id":      t.price[i].ProductID,
				"currency_id":     t.price[i].CurrencyID,
				"description":     t.price[i].Description,
				"amount":          t.price[i].Amount,
				"expiration":      t.price[i].Expiration,
				"frequency":       t.price[i].Frequency,
				"recurring_cycle": t.price[i].RecurringCycle,
			},
		})
		if err != nil {
			t.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test prices", zap.Error(err))
			return err
		}
	}
	//test currency data
	t.paymentMethod = dto.PaymentMethod{
		ID:    uuid.New(),
		Label: "telebirrWallet",
		Name:  "TELEBIRR",
		Logo:  "tele",
		// Status: dto.StatusBoolYES,
	}
	err = t.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    t.paymentMethod.ID,
			"label": t.paymentMethod.Label,
			"name":  t.paymentMethod.Name,
			"logo":  t.paymentMethod.Logo,
		},
	})
	if err != nil {
		t.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	userSubscription, err := t.Instance.PersistDB.Queries.CreateUserSubscription(context.Background(),
		db.CreateUserSubscriptionParams{
			PriceID:    t.price[0].ID,
			CustomerID: t.customer.ID,
		})
	if err != nil {
		er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		t.Logger.Named("Create User Subscription Mandate Test").Error(context.Background(),
			"unable to create user subscription", zap.Error(er))
		return err
	}
	t.userSubscription.ID = userSubscription.ID
	return nil
}

func (t *TelebirrSubscription) theUserChoosesToPayWithTelebirr() error {
	checkout := dto.CheckoutRequest{
		PaymentMethodID: t.paymentMethod.ID.String(),
		PaymentType:     "subscription",
	}
	body, err := json.Marshal(checkout)
	if err != nil {
		t.Logger.Error(context.Background(), "Error marshalling checkout")
		return errors.ErrTelebirrParsingError.Wrap(err, "Error marshalling checkout request")
	}
	t.apiTest.Body = string(body)

	t.apiTest.URL = fmt.Sprintf("/v2/subscriptions/telebirrddm/callbacks/%v/create", t.userSubscription.ID)
	t.apiTest.Method = http.MethodPost
	t.apiTest.SetHeader("Content-Type", "application/json")

	// send the request
	t.apiTest.SendRequest()
	return nil
}

func (t *TelebirrSubscription) theUserShouldCompleteTheMandateCorrectlyAndTheMandateStatusShouldBeProcessing() error {
	return godog.ErrPending
}

func (t *TelebirrSubscription) theUserSubscriptionStatusShouldBePending() error {
	return godog.ErrPending
}

func (t *TelebirrSubscription) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a company has the following subscription plans:$`, t.aCompanyHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the user chooses to pay with Telebirr$`, t.theUserChoosesToPayWithTelebirr)
	ctx.Step(`^the user should complete the mandate correctly and the mandate status should be processing$`,
		t.theUserShouldCompleteTheMandateCorrectlyAndTheMandateStatusShouldBeProcessing)
	ctx.Step(`^the user subscription status should be pending$`, t.theUserSubscriptionStatusShouldBePending)
}
