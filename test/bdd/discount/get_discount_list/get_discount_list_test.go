package getdiscountlist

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
	"go.uber.org/zap"
)

type GetDiscountList struct {
	test.Instance
	apiTest         src.ApiTest
	pgxSeeder       seed.DB
	merchant        dto.Merchant
	product         dto.Product
	price           []dto.Price
	currency        dto.Currency
	paymentMethod   dto.PaymentMethod
	discountCreated []db.CreateMerchantDiscountnewRow
	Discount        []dto.CreateDiscountParams
	user            map[string]any
	acc             string
	permissions     []opa.Permission
	role            *opa.Role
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
func (g *GetDiscountList) aRegisteredPermission(prms *godog.Table) error {
	body, err := g.apiTest.ReadRows(prms, []src.Type{
		{
			Column: "name",
			Kind:   src.Any,
		},
		{
			Column: "description",
			Kind:   src.Any,
		},
		{
			WithName: "statement",
			Columns:  []string{"action", "resource", "effect", "fields"},
			Kind:     src.Object,
		},
		{
			Column: "fields",
			Kind:   src.Array,
		},
	},
		true)
	if err != nil {
		return err
	}

	permissions := []opa.RegisterTenantPermission{}
	err = json.Unmarshal([]byte(body), &permissions)
	if err != nil {
		return err
	}

	for i := range permissions {
		p, err := g.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
			Tenant: g.merchant.ID.String(),
		}, permissions[i])
		if err != nil {
			return err
		}
		g.permissions = append(g.permissions, *p)
	}

	return nil
}
func (g *GetDiscountList) aRoleWithTheAbovePermission(role *godog.Table) error {
	name, err := g.apiTest.ReadCellString(role, "name")
	if err != nil {
		return err
	}

	tenant := g.merchant.ID.String()

	permissions := []string{}
	for _, p := range g.permissions {
		permissions = append(permissions, p.ID)
	}
	g.role, err = g.Platform.Opa.CreateRole(context.Background(), opa.Request{
		Tenant: tenant,
	}, opa.CreateRole{
		Name:          name,
		PermissionsID: permissions,
	})

	return err
}
func (g *GetDiscountList) iHaveThePermission(perm string) error {
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := g.merchant.ID.String()
	_, err := g.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}
func (g *GetDiscountList) iAmLoggedInAsAMerchantUser() error {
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
func (g *GetDiscountList) merchantNeedsToGetTheDiscountList() error {
	g.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/discounts/%v",
		g.merchant.ID, g.Discount[0].DiscountCode)
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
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
		mid := g.merchant.ID
		if i%2 != 0 {
			mid = g.merchant.ID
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
		g.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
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
		g.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test product", zap.Error(err))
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
		g.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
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
	discountList := &[]dto.Discount{}
	if err := g.apiTest.UnmarshalJSONAt(g.apiTest.ResponseBody, "data", discountList); err != nil {
		return err
	}
	count := 0
	for _, d := range g.discountCreated {
		if d.MerchantDiscountCode == g.Discount[0].DiscountCode {
			count++
		}
	}
	if count != len(*discountList) {
		return fmt.Errorf("some price data is missing")
	}
	return nil
}
func (g *GetDiscountList) theSystemShouldRespondAllDiscountcodesOfTheMerchant() error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	discountList := &[]dto.Discount{}
	if err := g.apiTest.UnmarshalJSONAt(g.apiTest.ResponseBody, "data", discountList); err != nil {
		return err
	}
	if len(g.discountCreated) != len(*discountList) {
		return fmt.Errorf("some price data is missing")
	}
	return nil
}

func (g *GetDiscountList) merchantNeedsToGetTheDiscountcodesList() error {
	g.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/discount_codes",
		g.merchant.ID)
	g.apiTest.Method = http.MethodGet
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SendRequest()
	return nil
}
func (g *GetDiscountList) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^A registered permission$`,
		g.aRegisteredPermission)
	ctx.Step(`^A role with the above permission$`,
		g.aRoleWithTheAbovePermission)
	ctx.Step(`^I am logged in as a merchant user$`,
		g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`,
		g.iHaveThePermission)
	ctx.Step(`^merchant needs to get the discount list$`,
		g.merchantNeedsToGetTheDiscountList)
	ctx.Step(`^the merchant has discounts with the following details:$`,
		g.theMerchantHasDiscountsWithTheFollowingDetails)
	ctx.Step(`^the merchant has the following subscription plans:$`,
		g.theMerchantHasTheFollowingSubscriptionPlans)
	ctx.Step(`^the system should respond all discounts of the merchant$`,
		g.theSystemShouldRespondAllDiscountsOfTheMerchant)
	ctx.Step(`^merchant needs to get the discount_codes list$`,
		g.merchantNeedsToGetTheDiscountcodesList)
	ctx.Step(`^the system should respond all discount_codes of the merchant$`,
		g.theSystemShouldRespondAllDiscountcodesOfTheMerchant)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := g.Instance.PersistDB.TruncateTable(context.Background(), g.Instance.Logger,
			[]string{"users", "discounts", "discount_codes", "user_subscriptions", "prices",
				"currencies", "products", "branches", "customers", "merchants"})
		if err != nil {
			g.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		g.discountCreated = nil
		g.price = nil
		g.Discount = nil
		g.permissions = nil
		return ctx, nil
	})
}
