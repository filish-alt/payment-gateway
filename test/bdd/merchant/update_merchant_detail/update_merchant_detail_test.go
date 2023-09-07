package updatemerchantdetail

import (
	"context"
	"encoding/json"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"go.uber.org/zap"
)

type merchantUpdateTest struct {
	test.Instance
	apiTest              src.ApiTest
	pgxSeeder            seed.DB
	merchant             dto.Merchant
	updateMerchantparams dto.UpdateMerchantParams
}

func TestMerchantUpdate(t *testing.T) {
	m := &merchantUpdateTest{}
	instance, cleanDB := test.Initiate("../../../../")
	m.Instance = instance
	m.Instance.Logger.Named("merchant-registration-test")
	m.pgxSeeder = &test.PgxSeeder{
		DB: m.Instance.Conn,
	}
	m.apiTest.InitializeServer(m.Instance.Server)
	m.apiTest.RunTest(t, "merchant registration test",
		&src.TestOptions{
			Paths: []string{
				"feature/update_merchant_detail.feature",
			},
		},
		m.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})

}
func (m *merchantUpdateTest) theMerchantUpdatesTheFollowingDetail(merchant *godog.Table) error {
	body, err := m.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}
	m.apiTest.Body = body
	err = json.Unmarshal([]byte(body), &m.updateMerchantparams)
	if err != nil {
		m.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}
	return nil
}

func (m *merchantUpdateTest) theSystemShouldUpdateAMerchantDetailWithTheProvidedInformation() error {
	m.apiTest.URL = "/v2/merchants/" + m.merchant.ID.String() + "/merchants"
	m.apiTest.SetHeader("Content-Type", "application/json")
	m.apiTest.Method = http.MethodPatch
	m.apiTest.SendRequest()
	return nil
}

func (m *merchantUpdateTest) theUpdatedMerchantInformationShouldBeTheSameAsTheGivenInformation() error {
	if err := m.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	return m.apiTest.AssertBodyColumnsMatch()
}

func (m *merchantUpdateTest) theUserRegistersWithFollowingInformation(merchant *godog.Table) error {
	body, err := m.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &m.merchant)
	if err != nil {
		m.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}

	err = m.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           m.merchant,
	})
	if err != nil {
		m.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}
	return nil
}
func (m *merchantUpdateTest) theSystemShouldDisplayError(message string) error {
	if err := m.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}
	return m.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
}
func (m *merchantUpdateTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^the merchant updates the following detail:$`, m.theMerchantUpdatesTheFollowingDetail)
	ctx.Step(`^the system should update a merchant Detail with the provided information$`,
		m.theSystemShouldUpdateAMerchantDetailWithTheProvidedInformation)
	ctx.Step(`^the Updated merchant information should be the same as the given information$`,
		m.theUpdatedMerchantInformationShouldBeTheSameAsTheGivenInformation)
	ctx.Step(`^the user registers with following information:$`, m.theUserRegistersWithFollowingInformation)
	ctx.Step(`^the system should display error "([^"]*)"$`, m.theSystemShouldDisplayError)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := m.Instance.PersistDB.TruncateTable(context.Background(), m.Instance.Logger,
			[]string{"merchant_keys", "merchants"})
		if err != nil {
			m.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
