package updatemerchantdetail

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type merchantUpdateTest struct {
	test.Instance
	apiTest              src.ApiTest
	pgxSeeder            seed.DB
	merchant             dto.Merchant
	updateMerchantparams dto.UpdateMerchantParams
	user                 map[string]any
	acc                  string
	role                 *opa.Role
}

func TestMerchantUpdate(t *testing.T) {
	m := &merchantUpdateTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}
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

func (m *merchantUpdateTest) iAmLoggedInAsAMerchantUser() error {
	err := m.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           m.user,
	})
	if err != nil {
		return err
	}
	user, ok := m.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	m.acc, err = sso.GetAccessTokenFor(user, &m.Platform.SSO)
	return err
}

func (m *merchantUpdateTest) iHaveThePermission(perm string) error {
	user, ok := m.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}
	var err error
	m.role, err = m.AssignRole(user, m.merchant.ID.String(), "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}
	return nil
}
func (m *merchantUpdateTest) theUserWantsToUpdateTheMerchantDetailsWithTheFollowingData(merchant *godog.Table) error {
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

func (m *merchantUpdateTest) theUserRequestsToUpdateTheMerchantDetails() error {
	m.apiTest.URL = "/v2/merchants/" + m.merchant.ID.String()
	m.apiTest.SetHeader("Content-Type", "application/json")
	m.apiTest.Method = http.MethodPatch
	m.apiTest.SetHeader("Authorization", "Bearer "+m.acc)
	m.apiTest.SendRequest()
	return nil
}

func (m *merchantUpdateTest) theUpdatedMerchantInformationShouldBeTheSameAsTheGivenInformation() error {
	if err := m.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	return m.apiTest.AssertBodyColumnsMatch()
}

func (m *merchantUpdateTest) theMerchantRegistersWithTheFollowingInformation(merchant *godog.Table) error {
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
	m.merchant.ID = uuid.New()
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

	return m.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.merchant.ID.String(),
		DomainID:   m.State.AuthDomains.Merchant.ID,
	})
}
func (m *merchantUpdateTest) theSystemShouldDisplayErrorIfTheInputIsInvalid(message string) error {
	if err := m.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}
	return m.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
}
func (m *merchantUpdateTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^the user wants to update the merchant details with the following data:$`,
		m.theUserWantsToUpdateTheMerchantDetailsWithTheFollowingData)
	ctx.Step(`^the user requests to update the merchant details$`, m.theUserRequestsToUpdateTheMerchantDetails)
	ctx.Step(`^the updated merchant information should be the same as the given information$`,
		m.theUpdatedMerchantInformationShouldBeTheSameAsTheGivenInformation)
	ctx.Step(`^I am logged in as a merchant user$`, m.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, m.iHaveThePermission)
	ctx.Step(`^the merchant registers with the following information:$`, m.theMerchantRegistersWithTheFollowingInformation)
	ctx.Step(`^the system should display error "([^"]*)" if the input is invalid$`,
		m.theSystemShouldDisplayErrorIfTheInputIsInvalid)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := m.Instance.PersistDB.TruncateTable(context.Background(), m.Instance.Logger,
			[]string{"merchant_keys", "users", "merchants"})
		if err != nil {
			m.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}
		if m.role != nil {
			if err := m.Platform.Opa.DeleteRole(ctx, opa.Request{
				Tenant: m.merchant.ID.String(),
			}, m.role.ID); err != nil {
				return ctx, err
			}
		}

		return ctx, nil
	})
}
