package currency

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type getListofCurrencies struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	currency  []dto.Currency
}

func TestGetAllCurrencies(t *testing.T) {
	p := &getListofCurrencies{}
	instance, cleanDB := test.Initiate("../../../")
	p.Instance = instance
	p.Instance.Logger.Named("create-user-subscription-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Instance.Conn,
	}
	p.apiTest.InitializeServer(p.Instance.Server)
	p.apiTest.RunTest(t, "create user subscription test",
		&src.TestOptions{
			Paths: []string{
				"feature/get_all_currencies.feature",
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
func (c *getListofCurrencies) theOnlyCurrenciesWithStatusActiveCouldBeSelected() error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	currency := []dto.Currency{}
	if err := c.apiTest.UnmarshalResponseBodyPath("data", &currency); err != nil {
		return err
	}
	if len(currency) != len(c.currency) {
		return fmt.Errorf("length must be equal with the number of currency registered")
	}
	return nil
}

func (c *getListofCurrencies) thereAreCurrencyWithTheFollowingDetails(currencies *godog.Table) error {
	body, err := c.apiTest.ReadRows(currencies, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &c.currency)
	if err != nil {
		return err
	}
	for _, cr := range c.currency {
		cr.ID = uuid.New()
		err := c.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "currencies",
			PrimaryKeyName: "id",
			Data:           cr,
		})
		if err != nil {
			c.Instance.Logger.Error(context.Background(),
				"error unable to seed test merchant", zap.Error(err))
			return err
		}
	}
	return nil
}

func (c *getListofCurrencies) theUserOrMerchantSendRequestToGetAllCurrencies() error {
	c.apiTest.URL = "/v2/currencies"
	c.apiTest.Method = http.MethodGet
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SendRequest()
	return nil
}
func (c *getListofCurrencies) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^the only currencies with status Active could be selected$`,
		c.theOnlyCurrenciesWithStatusActiveCouldBeSelected)
	ctx.Step(`^the user or merchant send request to get all currencies$`,
		c.theUserOrMerchantSendRequestToGetAllCurrencies)
	ctx.Step(`^there are currency with the following details:$`, c.thereAreCurrencyWithTheFollowingDetails)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := c.Instance.PersistDB.TruncateTable(context.Background(), c.Instance.Logger,
			[]string{"currencies"})
		if err != nil {
			c.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
