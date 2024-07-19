package getdiscountbyid__test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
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
)

type GetDiscountByID struct {
	test.Instance
	apiTest         src.ApiTest
	pgxSeeder       seed.DB
	merchant        dto.Merchant
	product         dto.Product
	price           []dto.Price
	currency        dto.Currency
	paymentMethod   dto.PaymentMethod
	discountCreated db.CreateMerchantDiscountnewRow
	Discount        dto.CreateDiscountParams
	user            map[string]any
	acc             string
}

func TestValidateDiscount(t *testing.T) {
	p := &GetDiscountByID{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("Get-discount-Detail-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "Get Discount Detail test",
		&src.TestOptions{
			Paths: []string{
				"feature/get-discount-by-id.feature",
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
func (g *GetDiscountByID) iHaveThePermission(perm string) error {
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := g.merchant.ID.String()
	_, err := g.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}
func (g *GetDiscountByID) iAmLoggedInAsAMerchantUser() error {
	g.user = map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}
	err := g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           g.user,
	})
	if err != nil {
		return err
	}
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	g.acc, err = sso.GetAccessTokenFor(user, &g.Platform.SSO)
	return err
}
func (g *GetDiscountByID) theMerchantHasDiscountsWithTheFollowingDetails(discount *godog.Table) error {
	body, err := g.apiTest.ReadRow(discount, []src.Type{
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

	err = json.Unmarshal([]byte(body), &g.Discount)
	if err != nil {
		return err
	}
	g.Discount.CurrencyID = g.currency.ID
	g.Discount.PriceAmount = []dto.PriceAmount{
		{
			PriceID: g.price[0].ID,
			Amount:  decimal.NewFromFloat(10),
		},
	}
	g.discountCreated, err = g.PersistDB.Queries.CreateMerchantDiscountnew(context.Background(),
		db.CreateMerchantDiscountnewParams{
			Code:                 g.Discount.DiscountCode,
			MerchantID:           g.merchant.ID,
			PaymentMethodIds:     nil,
			MaxBudget:            sql.Int64OrNull(g.Discount.MaxBudget),
			MaxRedemption:        sql.Int64OrNull(g.Discount.MaxRedemption),
			MaxRedemptionPerUser: g.Discount.MaxRedemptionPerUser,
			EffectiveTo:          g.Discount.EffectiveTo,
			EffectiveFrom:        g.Discount.EffectiveFrom,
			Duration:             db.DurationEnum(g.Discount.Duration),
			NumberOfCycles:       sql.Int64OrNull(g.Discount.NumberOfCycles),
			DiscountType:         db.DiscountType(g.Discount.DiscountType),
			CurrencyID:           g.Discount.CurrencyID,
			PaymentType:          string(constant.PaymentTypeRecurring),
		})
	if err != nil {
		return err
	}
	if err := g.Persistence.Discount.CreatePriceDiscountAmounts(context.Background(),
		dto.CreatePriceDiscountAmountsParams{
			DiscountID:  g.discountCreated.ID,
			PriceAmount: g.Discount.PriceAmount,
		}); err != nil {
		return err
	}
	g.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "telebirrWallet",
		Name:                     constant.Telebirr,
		Logo:                     "tele",
		RequirePaymentInitiation: constant.StatusBoolNO,
	}
	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    g.paymentMethod.ID,
			"label": g.paymentMethod.Label,
			"name":  g.paymentMethod.Name,
			"logo":  g.paymentMethod.Logo,
		},
	})
	if err != nil {
		return err
	}

	return nil
}

func (g *GetDiscountByID) theMerchantHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
	body, err := g.apiTest.ReadRows(plans, []src.Type{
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

	err = json.Unmarshal([]byte(body), &g.price)
	if err != nil {
		return err
	}
	g.merchant = dto.Merchant{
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
		WalletID:        "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
	}

	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           g.merchant,
	})
	if err != nil {
		return err
	}
	err = g.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: g.merchant.ID.String(),
		DomainID:   g.State.AuthDomains.Merchant.ID,
	})
	if err != nil {
		return err
	}
	g.product = dto.Product{
		ID:          uuid.New(),
		Name:        "1sewasew multi midea",
		Description: "1Sewasew music stream",
		MerchantID:  g.merchant.ID,
	}
	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":          g.product.ID,
			"name":        g.product.Name,
			"description": "Sewasew music stream" + g.product.Name,
			"merchant_id": g.product.MerchantID,
		},
	})
	if err != nil {
		return err
	}
	g.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           g.currency,
	})
	if err != nil {
		return err
	}
	for i := range g.price {
		g.price[i].CurrencyID = g.currency.ID
		g.price[i].ProductID = g.product.ID
		g.price[i].ID = uuid.New()
		g.price[i].ImmediateCancelRequire = constant.StatusBoolNO

		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                       g.price[i].ID,
				"name":                     g.price[i].Name,
				"product_id":               g.price[i].ProductID,
				"currency_id":              g.price[i].CurrencyID,
				"description":              g.price[i].Description,
				"amount":                   g.price[i].Amount,
				"expiration":               g.price[i].Expiration,
				"frequency":                g.price[i].Frequency,
				"frequency_interval":       1,
				"recurring_cycle":          g.price[i].RecurringCycle,
				"immediate_cancel_require": g.price[i].ImmediateCancelRequire,
			},
		})
		if err != nil {
			return err
		}
	}
	g.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "telebirrWallet",
		Name:                     constant.Telebirr,
		Logo:                     "tele",
		RequirePaymentInitiation: constant.StatusBoolNO,
	}
	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    g.paymentMethod.ID,
			"label": g.paymentMethod.Label,
			"name":  g.paymentMethod.Name,
			"logo":  g.paymentMethod.Logo,
		},
	})
	if err != nil {
		return err
	}
	return nil
}

func (g *GetDiscountByID) theMerchantRequestsADiscountInformationWithUnknownID() error {
	g.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/discount/%v",
		g.merchant.ID, uuid.New())
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SendRequest()
	return nil
}

func (g *GetDiscountByID) theMerchantSendsGetDiscountRequest() error {
	g.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/discount/%v",
		g.merchant.ID, g.discountCreated.ID)
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SendRequest()
	return nil
}

func (g *GetDiscountByID) theMerchantShouldGetTheDiscountInformation() error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	res := &dto.DiscountList{}
	err := g.apiTest.UnmarshalJSONAt(g.apiTest.ResponseBody, "data", res)
	if err != nil {
		return err
	}
	if err := g.apiTest.AssertEqual(res.Discount.MaxBudget, g.discountCreated.MaxBudget.Int64); err != nil {
		return err
	}
	if err := g.apiTest.AssertEqual(res.Discount.MaxRedemption, g.discountCreated.MaxRedemption.Int64); err != nil {
		return err
	}
	if err := g.apiTest.AssertEqual(res.Discount.MaxRedemptionPerUser,
		g.discountCreated.MaxRedemptionPerUser); err != nil {
		return err
	}
	if err := g.apiTest.AssertEqual(db.DurationEnum(res.Discount.Duration),
		g.discountCreated.Duration); err != nil {
		return err
	}
	if err := g.apiTest.AssertEqual(db.DiscountType(res.Discount.DiscountType),
		g.discountCreated.DiscountType); err != nil {
		return err
	}
	if err := g.apiTest.AssertEqual(res.Discount.CurrencyID.String(),
		g.discountCreated.CurrencyID.String()); err != nil {
		return err
	}
	if err := g.apiTest.AssertEqual(db.Status(res.Discount.Status),
		g.discountCreated.Status); err != nil {
		return err
	}
	if err := g.apiTest.AssertEqual(res.Discount.NumberOfCycles,
		g.discountCreated.NumberOfCycles.Int64); err != nil {
		return err
	}
	if !res.Discount.EffectiveFrom.Equal(g.discountCreated.EffectiveFrom) {
		return fmt.Errorf("mismatch effective from value")
	}
	if !res.Discount.EffectiveTo.Equal(g.discountCreated.EffectiveTo) {
		return fmt.Errorf("mismatch effective from value")
	}
	return nil
}

func (g *GetDiscountByID) theSystemShouldRespondStatusNotFound() error {
	return g.apiTest.AssertStatusCode(http.StatusNotFound)
}

func (g *GetDiscountByID) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^I am logged in as a merchant user$`,
		g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`,
		g.iHaveThePermission)
	ctx.Step(`^the merchant has discounts with the following details:$`,
		g.theMerchantHasDiscountsWithTheFollowingDetails)
	ctx.Step(`^the merchant has the following subscription plans:$`,
		g.theMerchantHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the merchant requests a discount information with unknown id$`,
		g.theMerchantRequestsADiscountInformationWithUnknownID)
	ctx.Step(`^the merchant sends get discount request$`,
		g.theMerchantSendsGetDiscountRequest)
	ctx.Step(`^the merchant should get the discount information$`,
		g.theMerchantShouldGetTheDiscountInformation)
	ctx.Step(`^the system should respond status Not Found$`,
		g.theSystemShouldRespondStatusNotFound)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := g.Instance.PersistDB.TruncateTable(context.Background(), g.Instance.Logger,
			[]string{"users", "discounts", "discount_codes", "user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			g.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		g.price = nil
		return ctx, nil
	})
}
