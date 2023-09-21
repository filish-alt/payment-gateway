package deleteproduct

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

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type deleteProduct struct {
	test.Instance
	apiTest                       src.ApiTest
	product                       []dto.Product
	dropDb                        func() error
	pgxSeeder                     seed.DB
	merchant                      []dto.Merchant
	branch                        []dto.Branch
	price                         []dto.Price
	customer                      dto.Customer
	currency                      dto.Currency
	paymentMethod                 dto.PaymentMethod
	userSubscription              []dto.UserSubscription
	usermandate                   []dto.Mandate
	userSubscriptionPaymentMethod []dto.UserSubscriptionPaymentMethod
}

func TestDeleteProduct(t *testing.T) {
	r := &deleteProduct{}
	r.Instance, r.dropDb = test.Initiate("../../../../")
	r.pgxSeeder = &test.PgxSeeder{
		DB: r.Conn,
	}
	r.apiTest.InitializeServer(r.Server)
	r.apiTest.RunTest(t, "delete product test", &src.TestOptions{
		Paths: []string{
			"feature/delete_product.feature",
		},
	}, r.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := r.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}
func (d *deleteProduct) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := d.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	merchantDetail := dto.Merchant{}
	err = json.Unmarshal([]byte(body), &merchantDetail)
	if err != nil {
		d.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}

	merchantDetail.ID = uuid.New()
	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           merchantDetail,
	})
	if err != nil {
		d.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchants", zap.Error(err))
		return err
	}
	merchantDetail1 := dto.Merchant{
		ID:              uuid.New(),
		Name:            "ADIU",
		Email:           "test@test.com",
		PhoneNumber:     "0973108683",
		Address:         "bole",
		MerchantName:    "ADIU Communication Services",
		LicenseDocument: "test/.pdf",
		LicenseNumber:   "1234769ru0tjlvnjfnx",
		TINNumber:       "zbkxb750w048092592",
		Secret:          "iszbcvc cxkh ",
		Logo:            "@ADIU",
		Recurring:       "YES",
		Detail:          "ufzdvcksfvdfvjkd",
		ReturnURL:       "test/home",
		CallbackURL:     "test/callback",
		Status:          "ACTIVE",
		WalletID:        "1234567896543254657765456787654434467",
		CreatedAt:       time.Time{},
		UpdatedAt:       time.Time{},
	}
	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           merchantDetail1,
	})
	if err != nil {
		d.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchants", zap.Error(err))
		return err
	}
	d.merchant = append(d.merchant, merchantDetail, merchantDetail1)
	for i := 0; i < 2; i++ {
		//seed test branch data
		d.branch = append(d.branch, dto.Branch{
			ID:                 uuid.New(),
			MerchantID:         d.merchant[i].ID,
			MerchantBranchCode: "HQ0123",
			Name:               "HQ",
			Email:              "hq@twofcapital.com",
			Phone:              "0988888888",
			Address:            "Bole, Addis Ababa, Ethiopia",
			Website:            "www.twofcapital.com",
			IsDefault:          constant.StatusBoolYes,
			Status:             constant.StatusActive,
		})
		err := d.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "branches",
			PrimaryKeyName: "id",
			Data:           d.branch[i],
		})
		if err != nil {
			return err
		}
	}
	return nil

}

func (d *deleteProduct,
) iHaveAPermissionAndHaveExistingRegisteredProductWithTheFollowingSubscriptionPlan(
	arg1 *godog.Table) error {
	body, err := d.apiTest.ReadRows(arg1, []src.Type{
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

	err = json.Unmarshal([]byte(body), &d.price)
	if err != nil {
		return err
	}
	//seed test product data
	for i := 0; i < 2; i++ {
		d.product = append(d.product, dto.Product{
			ID:          uuid.New(),
			Name:        "sewasew multi midea",
			BranchID:    d.branch[i].ID,
			Description: "Sewasew music stream",
			MerchantID:  d.merchant[i].ID,
		})
		err := d.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "products",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":          d.product[i].ID,
				"name":        d.product[i].Name,
				"branch_id":   d.branch[i].ID,
				"merchant_id": d.product[i].MerchantID,
				"description": "Sewasew music stream",
			},
		})
		if err != nil {
			return err
		}
	}
	//seed test currency data
	d.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  d.merchant[0].ID,
		FullName:    "abebe kebede",
		PhoneNumber: "0999999999",
		Email:       "abebe@gmail.com",
		Status:      constant.StatusActive,
	}
	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &d.customer,
	})

	if err != nil {
		d.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))
		return err
	}

	//test currency data
	d.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           d.currency,
	})
	if err != nil {
		d.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	//add test  prices
	for i := range d.price {
		d.price[i].CurrencyID = d.currency.ID
		d.price[i].ProductID = d.product[0].ID
		d.price[i].ID = uuid.New()
		d.price[i].GracePeriod = "1 day 2 hour"

		err = d.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                        d.price[i].ID,
				"name":                      d.price[i].Name,
				"product_id":                d.price[i].ProductID,
				"currency_id":               d.price[i].CurrencyID,
				"description":               d.price[i].Description,
				"amount":                    d.price[i].Amount,
				"expiration":                d.price[i].Expiration,
				"frequency":                 d.price[i].Frequency,
				"recurring_cycle":           d.price[i].RecurringCycle,
				"grace_period":              d.price[i].GracePeriod,
				"immediate_cancell_require": d.price[i].ImmediateCancelRequire,
			},
		})
		if err != nil {
			d.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test prices", zap.Error(err))
			return err
		}
	}
	//test currency data
	d.paymentMethod = dto.PaymentMethod{
		ID:    uuid.New(),
		Label: "telebirrWallet",
		Name:  constant.Telebirr,
		Logo:  "tele",
		// Status: dto.StatusBoolYES,
	}
	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    d.paymentMethod.ID,
			"label": d.paymentMethod.Label,
			"name":  d.paymentMethod.Name,
			"logo":  d.paymentMethod.Logo,
		},
	})
	if err != nil {
		d.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	for i := 0; i < 2; i++ {
		d.userSubscription = append(d.userSubscription, dto.UserSubscription{
			ID:           uuid.New(),
			Price:        &dto.Price{ID: d.price[i].ID},
			Customer:     &dto.Customer{ID: d.customer.ID},
			Status:       constant.StatusActive,
			ThirdPartyID: uuid.NewString(),
		})
		err = d.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_subscriptions",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":             d.userSubscription[i].ID,
				"customer_id":    d.userSubscription[i].Customer.ID,
				"price_id":       d.userSubscription[i].Price.ID,
				"status":         d.userSubscription[i].Status,
				"third_party_id": d.userSubscription[i].ThirdPartyID,
				"call_back_url":  d.merchant[i].CallbackURL,
				"return_url":     d.merchant[i].ReturnURL,
			},
		})

		if err != nil {
			er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
			d.Instance.Logger.Named("Create User Subscription Mandate Test").Error(
				context.Background(), "unable to create user subscription", zap.Error(er))
			return err
		}
		d.userSubscriptionPaymentMethod = append(d.userSubscriptionPaymentMethod,
			dto.UserSubscriptionPaymentMethod{
				ID:                 uuid.New(),
				UserSubscriptionID: d.userSubscription[i].ID,
				PaymentMethodID:    d.paymentMethod.ID,
				Status:             constant.StatusActive,
			})
		err = d.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_subscription_payment_methods",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                   d.userSubscriptionPaymentMethod[i].ID,
				"user_subscription_id": d.userSubscriptionPaymentMethod[i].UserSubscriptionID,
				"payment_method_id":    d.userSubscriptionPaymentMethod[i].PaymentMethodID,
				"status":               d.userSubscriptionPaymentMethod[i].Status,
			},
		})
		if err != nil {
			d.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test paymentMethod", zap.Error(err))
			return err
		}
		d.usermandate = append(d.usermandate, dto.Mandate{
			ID:              uuid.New(),
			PaymentMethodID: d.userSubscriptionPaymentMethod[i].ID,
			Status:          constant.StatusActive,
		})
		err = d.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "user_mandate",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                d.usermandate[i].ID,
				"payment_method_id": d.usermandate[i].PaymentMethodID,
				"status":            d.usermandate[i].Status,
			},
		})
		if err != nil {
			d.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test paymentMethod", zap.Error(err))
			return err
		}
	}
	return nil
}

func (d *deleteProduct) iSendARequestToDeleteTheProduct() error {
	d.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/products/%v/delete", d.merchant[0].ID, d.product[0].ID)
	d.apiTest.Method = http.MethodPatch
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SendRequest()
	return nil
}

func (d *deleteProduct) iSendARequestToDeleteTheProductOfOthereMerchant() error {
	d.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/products/%v/delete", d.merchant[0].ID, d.product[1].ID)
	d.apiTest.Method = http.MethodPatch
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SendRequest()
	return nil
}

func (d *deleteProduct) productAndEvryDataRelattedToThisProductShouldBeDeletedSuccessfully() error {
	if err := d.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	for i := 0; i < 2; i++ {
		subscriptionquery := `
    SELECT 1
    FROM user_subscriptions
    WHERE id = $1 AND status = $2
`
		uspmquery := `
SELECT 1
FROM user_subscription_payment_methods
WHERE id = $1 AND status = $2
`
		if _, err := d.Conn.Exec(context.Background(), subscriptionquery,
			d.userSubscription[i].ID, "CANCELLING"); err != nil {
			return err
		}
		if _, err := d.Conn.Exec(context.Background(), uspmquery,
			d.userSubscriptionPaymentMethod[i].ID, "CANCELLING"); err != nil {
			return err
		}
	}
	return nil
}

func (d *deleteProduct) productShouldNotBeDeletedWithFieldErrorMessage(_ string) error {
	return d.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

func (d *deleteProduct) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant has been registered in the system$`, d.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^I have a permission and have existing registered product with the following subscription plan:$`,
		d.iHaveAPermissionAndHaveExistingRegisteredProductWithTheFollowingSubscriptionPlan)
	ctx.Step(`^I send a request to delete the product$`, d.iSendARequestToDeleteTheProduct)
	ctx.Step(`^I send a request to delete the product of othere merchant$`,
		d.iSendARequestToDeleteTheProductOfOthereMerchant)
	ctx.Step(`^product and evry data relatted to this product should be deleted successfully$`,
		d.productAndEvryDataRelattedToThisProductShouldBeDeletedSuccessfully)
	ctx.Step(`^product should not be deleted with field error message "([^"]*)"$`,
		d.productShouldNotBeDeletedWithFieldErrorMessage)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := d.Instance.PersistDB.TruncateTable(context.Background(), d.Instance.Logger,
			[]string{"user_mandate", "transactions", "payment_intents",
				"user_subscription_payment_methods", "user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			d.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		d.merchant = nil
		d.branch = nil
		d.product = nil
		d.price = nil
		d.userSubscription = nil
		d.usermandate = nil
		d.userSubscriptionPaymentMethod = nil
		return ctx, nil
	})

}
