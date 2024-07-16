package upadatediscout

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type updateDiscount struct {
	test.Instance
	apiTest             src.ApiTest
	pgxSeeder           seed.DB
	merchant            dto.Merchant
	product             dto.Product
	customer            dto.Customer
	price               []dto.Price
	currency            dto.Currency
	paymentMethod       dto.PaymentMethod
	userSubscription    dto.UserSubscription
	discountCreated     db.CreateMerchantDiscountnewRow
	Discount            dto.CreateDiscountParams
	UpdateDiscountparam dto.UpdateDiscountParams
	user                map[string]any
	acc                 string
}

func TestUpdateDiscount(t *testing.T) {
	p := &updateDiscount{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("update-discount-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "Update Discount test",
		&src.TestOptions{
			Paths: []string{
				"feature/update_discount.feature",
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
func (u *updateDiscount) merchantSendUpdateDiscountRequest() error {
	u.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/discounts/%v", u.merchant.ID, u.discountCreated.ID)
	u.apiTest.Method = http.MethodPatch
	u.apiTest.SetHeader("Content-Type", "application/json")
	u.apiTest.SetHeader("Authorization", "Bearer "+u.acc)
	// send the request
	u.apiTest.SendRequest()
	return nil
}
func (u *updateDiscount) iHaveThePermission(perm string) error {
	user, ok := u.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := u.merchant.ID.String()
	_, err := u.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}
func (u *updateDiscount) iAmLoggedInAsAMerchantUser() error {
	u.user = map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}
	err := u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           u.user,
	})
	if err != nil {
		return err
	}
	user, ok := u.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	u.acc, err = sso.GetAccessTokenFor(user, &u.Platform.SSO)
	return err
}
func (u *updateDiscount) theDiscountMustBeUpdatedSuccessfully() error {
	if err := u.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	return u.apiTest.AssertBodyColumnsMatch()
}

func (u *updateDiscount) theMerchantHasDiscountsWithTheFollowingDetails(discount *godog.Table) error {
	body, err := u.apiTest.ReadRow(discount, []src.Type{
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

	err = json.Unmarshal([]byte(body), &u.Discount)
	if err != nil {
		return err
	}
	u.Discount.CurrencyID = u.currency.ID
	u.Discount.PriceAmount = []dto.PriceAmount{
		{
			PriceID: u.price[0].ID,
			Amount:  decimal.NewFromFloat(10),
		},
	}
	u.discountCreated, err = u.PersistDB.Queries.CreateMerchantDiscountnew(context.Background(),
		db.CreateMerchantDiscountnewParams{
			Code:                 u.Discount.DiscountCode,
			MerchantID:           u.merchant.ID,
			PaymentMethodIds:     nil,
			MaxBudget:            sql.Int64OrNull(u.Discount.MaxBudget),
			MaxRedemption:        sql.Int64OrNull(u.Discount.MaxRedemption),
			MaxRedemptionPerUser: u.Discount.MaxRedemptionPerUser,
			EffectiveTo:          u.Discount.EffectiveTo,
			EffectiveFrom:        u.Discount.EffectiveFrom,
			Duration:             db.DurationEnum(u.Discount.Duration),
			NumberOfCycles:       sql.Int64OrNull(u.Discount.NumberOfCycles),
			DiscountType:         db.DiscountType(u.Discount.DiscountType),
			CurrencyID:           u.Discount.CurrencyID,
			PaymentType:          string(constant.PaymentTypeRecurring),
		})
	if err != nil {
		u.Instance.Logger.Error(context.Background(),
			"error unable to seed discount_codes", zap.Error(err))
		return err
	}
	if err := u.Persistence.Discount.CreatePriceDiscountAmounts(context.Background(),
		dto.CreatePriceDiscountAmountsParams{
			DiscountID:  u.discountCreated.ID,
			PriceAmount: u.Discount.PriceAmount,
		}); err != nil {
		return err
	}
	//test currency data
	u.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "telebirrWallet",
		Name:                     constant.Telebirr,
		Logo:                     "tele",
		RequirePaymentInitiation: constant.StatusBoolNO,
		// Status: constant.StatusBoolYES,
	}
	err = u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    u.paymentMethod.ID,
			"label": u.paymentMethod.Label,
			"name":  u.paymentMethod.Name,
			"logo":  u.paymentMethod.Logo,
		},
	})
	if err != nil {
		u.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	u.userSubscription = dto.UserSubscription{
		ID:           uuid.New(),
		Price:        dto.Price{ID: u.price[0].ID},
		Customer:     dto.Customer{ID: u.customer.ID},
		Status:       constant.StatusPending,
		ThirdPartyID: uuid.NewString(),
	}
	err = u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "user_subscriptions",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":             u.userSubscription.ID,
			"customer_id":    u.userSubscription.Customer.ID,
			"price_id":       u.userSubscription.Price.ID,
			"status":         u.userSubscription.Status,
			"third_party_id": u.userSubscription.ThirdPartyID,
			"call_back_url":  u.merchant.CallbackURL,
			"return_url":     u.merchant.ReturnURL,
		},
	})

	if err != nil {
		er := errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		u.Instance.Logger.Named("Create User Subscription Mandate Test").Error(context.Background(),
			"unable to create user subscription", zap.Error(er))
		return err
	}
	return nil
}

func (u *updateDiscount) theMerchantHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
	body, err := u.apiTest.ReadRows(plans, []src.Type{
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

	err = json.Unmarshal([]byte(body), &u.price)
	if err != nil {
		return err
	}
	//seed test merchant data
	u.merchant = dto.Merchant{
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
	err = u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           u.merchant,
	})
	if err != nil {
		u.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	err = u.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: u.merchant.ID.String(),
		DomainID:   u.State.AuthDomains.Merchant.ID,
	})
	if err != nil {
		return err
	}
	//seed test product data
	u.product = dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		Description: "Sewasew music stream",
		MerchantID:  u.merchant.ID,
	}
	err = u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          u.product.ID,
			"name":        u.product.Name,
			"merchant_id": u.product.MerchantID,

			"description": "Sewasew music stream",
		},
	})
	if err != nil {
		u.Instance.Logger.Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
		return err
	}

	//seed test currency data
	u.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  u.merchant.ID,
		FullName:    "abebe kebede",
		PhoneNumber: "251999999999",
		Email:       "abebe@gmail.com",
		Status:      constant.StatusActive,
	}
	err = u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &u.customer,
	})
	if err != nil {
		u.Instance.Logger.Error(context.Background(),
			"error unable to seed test customer", zap.Error(err))
		return err
	}

	//test currency data
	u.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           u.currency,
	})
	if err != nil {
		u.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	//add test  prices
	for i := 0; i < len(u.price); i++ {

		u.price[i].CurrencyID = u.currency.ID
		u.price[i].ProductID = u.product.ID
		u.price[i].ID = uuid.New()
		u.price[i].GracePeriod = "1 day 2 hour"
		u.price[i].ImmediateCancelRequire = constant.StatusBoolNO

		err = u.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":                       u.price[i].ID,
				"name":                     u.price[i].Name,
				"product_id":               u.price[i].ProductID,
				"currency_id":              u.price[i].CurrencyID,
				"description":              u.price[i].Description,
				"amount":                   u.price[i].Amount,
				"expiration":               u.price[i].Expiration,
				"frequency":                u.price[i].Frequency,
				"frequency_interval":       1,
				"recurring_cycle":          u.price[i].RecurringCycle,
				"grace_period":             u.price[i].GracePeriod,
				"immediate_cancel_require": u.price[i].ImmediateCancelRequire,
			},
		})
		if err != nil {
			u.Instance.Logger.Error(context.Background(),
				"error unable to seed test prices", zap.Error(err))
			return err
		}
	}

	return nil
}

func (u *updateDiscount) theMerchantNeedsToUpdateDiscountWithTheFollowingDetails(discount *godog.Table) error {
	body, err := u.apiTest.ReadRow(discount, []src.Type{
		{
			Column: "max_redemption",
			Kind:   src.Number,
		},
		{
			Column: "max_redemption_per_user",
			Kind:   src.Number,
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
	err = json.Unmarshal([]byte(body), &u.UpdateDiscountparam)
	if err != nil {
		return err
	}
	reqbody, err := json.Marshal(u.UpdateDiscountparam)
	if err != nil {
		return err
	}
	u.apiTest.Body = string(reqbody)
	return nil
}
func (u *updateDiscount) theDiscountFailedToUpdateWithErrorMessage(message string) error {
	err := u.apiTest.AssertStatusCode(http.StatusBadRequest)
	if err != nil {
		return err
	}
	fmt.Println(string(u.apiTest.ResponseBody))
	err = u.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
	if err != nil {
		return err
	}
	return nil
}
func (u *updateDiscount) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^I am logged in as a merchant user$`,
		u.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`,
		u.iHaveThePermission)
	ctx.Step(`^merchant send update discount request$`,
		u.merchantSendUpdateDiscountRequest)
	ctx.Step(`^the discount must be updated successfully$`,
		u.theDiscountMustBeUpdatedSuccessfully)
	ctx.Step(`^the merchant has discounts with the following details:$`,
		u.theMerchantHasDiscountsWithTheFollowingDetails)
	ctx.Step(`^the merchant has the following subscription plans:$`,
		u.theMerchantHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the merchant needs to update discount with the following details:$`,
		u.theMerchantNeedsToUpdateDiscountWithTheFollowingDetails)
	ctx.Step(`^the discount failed to update with error message "([^"]*)"$`,
		u.theDiscountFailedToUpdateWithErrorMessage)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := u.Instance.PersistDB.TruncateTable(context.Background(), u.Instance.Logger,
			[]string{"users", "discounts", "discount_codes", "user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			u.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		u.UpdateDiscountparam.PaymentMethodIDs = nil
		u.price = nil
		u.Discount = dto.CreateDiscountParams{}
		return ctx, nil
	})
}
