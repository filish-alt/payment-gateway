package getdiscountlist

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type GetDiscountList struct {
	test.Instance
	apiTest         src.ApiTest
	pgxSeeder       seed.DB
	merchant        []dto.Merchant
	product         []dto.Product
	price           []dto.Price
	currency        dto.Currency
	paymentMethod   dto.PaymentMethod
	discountCreated []db.CreateMerchantDiscountnewRow
	Discount        []dto.CreateDiscountParams
}

func TestGetDiscountList(t *testing.T) {
	p := &GetDiscountList{}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Instance.Logger.Named("get_discount_list-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "Get Discount List test",
		&src.TestOptions{
			Paths: []string{
				"feature/get_discount_list.feature",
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
func (g *GetDiscountList) merchantNeedsToGetTheDiscountList() error {
	g.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/discounts", g.merchant[0].ID)
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SendRequest()
	return nil
}

func (g *GetDiscountList) theMerchantHasDiscountsWithTheFollowingDetails(discount *godog.Table) error {
	body, err := g.apiTest.ReadRows(discount, []src.Type{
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

	err = json.Unmarshal([]byte(body), &g.Discount)
	if err != nil {
		return err
	}
	for i := range g.Discount {
		prid := g.price[0].ID
		if i%2 != 0 {
			prid = g.price[1].ID
		}
		g.Discount[i].CurrencyID = g.currency.ID
		g.Discount[i].PriceIds = append(g.Discount[i].PriceIds, prid)
	}
	for i, d := range g.Discount {
		mid := g.merchant[0].ID
		if i%2 != 0 {
			mid = g.merchant[1].ID
		}
		discount, err := g.PersistDB.Queries.CreateMerchantDiscountnew(context.Background(),
			db.CreateMerchantDiscountnewParams{
				Code:                 d.DiscountCode,
				MerchantID:           mid,
				PriceIds:             d.PriceIds,
				PaymentMethodIds:     nil,
				MaxBudget:            sql.Int64OrNull(d.MaxBudget),
				MaxRedemption:        sql.Int64OrNull(d.MaxRedemption),
				MaxRedemptionPerUser: d.MaxRedemptionPerUser,
				EffectiveTo:          d.EffectiveTo,
				EffectiveFrom:        d.EffectiveFrom,
				Duration:             db.DurationEnum(d.Duration),
				NumberOfCycles:       sql.Int64OrNull(d.NumberOfCycles),
				DiscountType:         db.DiscountType(d.DiscountType),
				Amount:               d.Amount,
				CurrencyID:           d.CurrencyID,
			})
		if err != nil {
			g.Instance.Logger.Error(context.Background(),
				"error unable to seed discount_codes", zap.Error(err))
			return err
		}
		g.discountCreated = append(g.discountCreated, discount)
	}
	//test currency data
	g.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "telebirrWallet",
		Name:                     constant.Telebirr,
		Logo:                     "tele",
		RequirePaymentInitiation: constant.StatusBoolNO,
		// Status: constant.StatusBoolYES,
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
		g.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}

	return nil
}

func (g *GetDiscountList) theMerchantHasTheFollowingSubscriptionPlans(plans *godog.Table) error {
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
	merchant2 := dto.Merchant{
		ID:              uuid.New(),
		Name:            "1Twof Capital",
		Email:           "1test@twofcapital.com",
		PhoneNumber:     "251983888888",
		Address:         "1Bole, Addis Ababa, Ethiopia",
		MerchantName:    "1test one merchant",
		LicenseDocument: "1testmerchant.jpg",
		LicenseNumber:   "1123456789",
		TINNumber:       "123456789",
		Secret:          "1test12",
		Logo:            "1test.merchant.jpg",
		Recurring:       "1twofcapital.com",
		Detail:          "1this is test merchant info",
		ReturnURL:       "https://google.com",
		CallbackURL:     "https://google.com",
		Status:          constant.StatusActive,
		WalletID:        "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
	}
	g.merchant = append(g.merchant, dto.Merchant{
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
	}, merchant2)
	//seed test merchant data
	for _, m := range g.merchant {
		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		})
		if err != nil {
			g.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test merchant", zap.Error(err))
			return err
		}
		if err != nil {
			g.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test branch", zap.Error(err))
			return err
		}
	}

	product2 := dto.Product{
		ID:          uuid.New(),
		Name:        "sewasew multi midea",
		Description: "Sewasew music stream",
		MerchantID:  g.merchant[1].ID,
	}
	//seed test product data
	g.product = append(g.product, dto.Product{
		ID:          uuid.New(),
		Name:        "1sewasew multi midea",
		Description: "1Sewasew music stream",
		MerchantID:  g.merchant[0].ID,
	}, product2)
	for _, v := range g.product {
		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "products",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":          v.ID,
				"name":        v.Name,
				"description": "Sewasew music stream" + v.Name,
				"merchant_id": v.MerchantID,
			},
		})
	}
	if err != nil {
		g.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
		return err
	}
	//test currency data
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
		g.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	//add test  prices
	for i := range g.price {
		n := i
		if i >= 2 {
			n = 0
		}
		g.price[i].CurrencyID = g.currency.ID
		g.price[i].ProductID = g.product[n].ID
		g.price[i].ID = uuid.New()
		g.price[i].ImmediateCancelRequire = constant.StatusBoolNO

		err = g.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "prices",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                        g.price[i].ID,
				"name":                      g.price[i].Name,
				"product_id":                g.price[i].ProductID,
				"currency_id":               g.price[i].CurrencyID,
				"description":               g.price[i].Description,
				"amount":                    g.price[i].Amount,
				"expiration":                g.price[i].Expiration,
				"frequency":                 g.price[i].Frequency,
				"recurring_cycle":           g.price[i].RecurringCycle,
				"immediate_cancell_require": g.price[i].ImmediateCancelRequire,
			},
		})
		if err != nil {
			g.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
				"error unable to seed test prices", zap.Error(err))
			return err
		}
	}
	//test currency data
	g.paymentMethod = dto.PaymentMethod{
		ID:                       uuid.New(),
		Label:                    "telebirrWallet",
		Name:                     constant.Telebirr,
		Logo:                     "tele",
		RequirePaymentInitiation: constant.StatusBoolNO,
		// Status: constant.StatusBoolYES,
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
		g.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test paymentMethod", zap.Error(err))
		return err
	}
	return nil
}

func (g *GetDiscountList) theSystemShouldRespondAllDiscountsOfTheMerchant() error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	//discount := []db.CreateMerchantDiscountnewRow{}
	count := 0
	for i := range g.discountCreated {
		if i%2 == 0 {
			count++
			//	discount = append(discount, d)
		}
	}
	discountList := &[]dto.Discount{}
	if err := g.apiTest.UnmarshalJSONAt(g.apiTest.ResponseBody, "data", discountList); err != nil {
		return err
	}
	if count != len(*discountList) {
		return fmt.Errorf("some price data is missing")
	}
	return nil
}

func (g *GetDiscountList) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^merchant needs to get the discount list$`,
		g.merchantNeedsToGetTheDiscountList)
	ctx.Step(`^the merchant has discounts with the following details:$`,
		g.theMerchantHasDiscountsWithTheFollowingDetails)
	ctx.Step(`^the merchant has the following subscription plans:$`,
		g.theMerchantHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the system should respond all discounts of the merchant$`,
		g.theSystemShouldRespondAllDiscountsOfTheMerchant)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := g.Instance.PersistDB.TruncateTable(context.Background(), g.Instance.Logger,
			[]string{"discounts", "discount_codes", "user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			g.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
