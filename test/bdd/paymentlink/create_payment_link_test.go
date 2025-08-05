package createpaynentlink

import (
	"context"
	"encoding/json"
	"fmt"

	"net/http"
	"strconv"
	"testing"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"go.uber.org/zap"
)

type createPaymentLink struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	products  []dto.Product
	productID uuid.UUID
	currency  dto.Currency
	merchant  dto.Merchant
	user      map[string]any
	acc       string
}

func TestGetProducts(t *testing.T) {
	p := &createPaymentLink{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../")
	p.Instance = instance
	p.Logger.Named("create-payment-link-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "create payment link",
		&src.TestOptions{
			Paths: []string{
				"features/create_payment_link.feature",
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

func (s *createPaymentLink) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := s.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.merchant)
	if err != nil {
		s.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))

		return err
	}

	s.merchant.ID = uuid.New()
	if err := s.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           s.merchant,
	}); err != nil {
		return err
	}

	return s.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: s.merchant.ID.String(),
		DomainID:   s.State.AuthDomains.Merchant.ID,
	})
}

func (s *createPaymentLink) iAmLoggedInAsAMerchantUser() error {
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

	return err
}

func (s *createPaymentLink) iHaveThePermission(perm string) error {
	user, ok := s.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := s.merchant.ID.String()
	_, err := s.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (s *createPaymentLink) thereAreAListOfRegisteredProducts(products *godog.Table) error {
	body, err := s.apiTest.ReadRows(products, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &s.products)
	if err != nil {
		return err
	}

	for i, v := range s.products {
		v.ID = uuid.New()
		s.products[i].ID = v.ID
		v.MerchantID = s.merchant.ID

		// Set amount to 0 if recurring
		if v.PaymentType == constant.PaymentTypeRecurring {
			v.Amount = decimal.NewFromInt(0)
		}
		s.productID = v.ID
		err = s.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "products",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":          v.ID,
				"name":        v.Name,
				"status":      v.Status,
				"description": v.Description,
				"amount":      v.Amount,
				"type":        v.PaymentType,
				"merchant_id": v.MerchantID,
			},
		})
		fmt.Println("products in test", s.productID)
		if err != nil {
			s.Logger.Error(context.Background(),
				"error unable to seed test products", zap.Error(err))

			return err
		}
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
			"error unable to seed test currency data", zap.Error(err))
		return err
	}

	// Only seed prices for recurring products
	for _, v := range s.products {
		if v.PaymentType == constant.PaymentTypeRecurring {
			err = s.pgxSeeder.Feed(test.PgxSeederTable{
				TableName:      "prices",
				PrimaryKeyName: "id",
				Data: map[string]any{
					"id":                 uuid.New(),
					"name":               "Sewasew Music Monthly Subscription",
					"product_id":         v.ID,
					"currency_id":        s.currency.ID,
					"description":        "Sewasew Music Monthly Subscription",
					"amount":             1000,
					"expiration":         time.Now().AddDate(1, 1, 1),
					"frequency":          constant.FrequencyMonthly,
					"frequency_interval": 2,
					"recurring_cycle":    2,
				},
			})
			if err != nil {
				s.Logger.Error(context.Background(),
					"error unable to seed test prices", zap.Error(err))
				return err
			}
		}
	}

	return nil
}

func (s *createPaymentLink) merchantWantToCreatePaymentLinkWithTheFollowingDetail(products *godog.Table) error {
	body, err := s.apiTest.ReadRows(products, nil, true)
	if err != nil {
		return err
	}

	var rows []map[string]any
	err = json.Unmarshal([]byte(body), &rows)
	if err != nil {
		return err
	}

	linkId := uuid.New()
	items := make([]dto.PaymentLinkItemInput, 0, len(rows))
	for _, row := range rows {
		quantity, err := strconv.Atoi(fmt.Sprintf("%v", row["quantity"]))
		if err != nil {
			return fmt.Errorf("invalid quantity: %w", err)
		}

		minQuantity, err := strconv.Atoi(fmt.Sprintf("%v", row["min_quantity"]))
		if err != nil {
			return fmt.Errorf("invalid min_quantity: %w", err)
		}

		maxQuantity, err := strconv.Atoi(fmt.Sprintf("%v", row["max_quantity"]))
		if err != nil {
			return fmt.Errorf("invalid max_quantity: %w", err)
		}

		customerCanAdjust, err := strconv.ParseBool(fmt.Sprintf("%v", row["customer_can_adjust"]))
		if err != nil {
			return fmt.Errorf("invalid customer_can_adjust: %w", err)
		}
		var matchedProductID uuid.UUID
		for _, v := range s.products {
			if v.Name == row["product_name"] {
				matchedProductID = v.ID
				break
			}

		}
		fmt.Println("matchedProductID link id", matchedProductID)
		pLink := uuid.New()
		items = append(items, dto.PaymentLinkItemInput{
			ID:                pLink,
			ProductID:         matchedProductID,
			Quantity:          int32(quantity),
			CustomerCanAdjust: customerCanAdjust,
			MinQuantity:       int64(minQuantity),
			MaxQuantity:       int64(maxQuantity),
		})
		

	}
	input := dto.CreatePaymentLinkInput{
		ID:         linkId,
		MerchantID: s.merchant.ID,
		Title:      "Sewasew Pay Link",
		ExpiresAt:  time.Date(2025, 8, 30, 23, 59, 59, 0, time.UTC),
		Items:      items,
	}

	jsonBody, err := json.Marshal(input)
	if err != nil {
		return err
	}

	url := fmt.Sprintf("/api/v2/merchants/%v/paymentlink", s.merchant.ID)
	s.apiTest.Body = string(jsonBody)
	s.apiTest.URL = url
	s.apiTest.Method = http.MethodPost
	s.apiTest.SetHeader("Content-Type", "application/json")
	s.apiTest.SetHeader("Authorization", "Bearer "+s.acc)
	s.apiTest.SendRequest()

	return nil

}

func (c *createPaymentLink) paymentlinkShouldBeCreatedSuccessfully() error {
	if err := c.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}
	return nil
}
func (s *createPaymentLink) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		s.apiTest.Method = http.MethodGet
		s.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})
	ctx.Step(`^a merchant has been registered in the system$`, s.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^there are a list of registered products:$`,
		s.thereAreAListOfRegisteredProducts)
	ctx.Step(`^^merchant want to create payment link with the following detail:$`, s.merchantWantToCreatePaymentLinkWithTheFollowingDetail)
	ctx.Step(`^payment link should be created successfully$`, s.paymentlinkShouldBeCreatedSuccessfully)
	ctx.Step(`^I am logged in as a merchant user$`, s.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, s.iHaveThePermission)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := s.PersistDB.TruncateTable(context.Background(), s.Logger,
			[]string{"prices", "currencies", "products", "merchants", "users"})
		if err != nil {
			s.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
