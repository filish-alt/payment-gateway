package getuserbyphone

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
	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type getUserByPhone struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	user      map[string]any
	phone     string
	merchant  dto.Merchant
	acc       string
}

func TestGetUserByPhone(t *testing.T) {
	l := &getUserByPhone{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}
	instance, dbCleanUp := test.Initiate("../../../../")
	l.Instance = instance
	l.pgxSeeder = &test.PgxSeeder{
		DB: l.Conn,
	}
	l.apiTest.InitializeServer(l.Server)
	l.apiTest.Method = http.MethodGet
	l.apiTest.SetHeader("Content-Type", "application/json")
	l.apiTest.RunTest(t,
		"get user by phone test",
		&src.TestOptions{
			Paths: []string{"features/get_user_by_phone.feature"},
		},
		l.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := dbCleanUp(); err != nil {
					t.Error(err)
				}
			})
		},
	)
}

func (g *getUserByPhone) theMerchantIsRegistersWithTheFollowingInformation(merchant *godog.Table) error {
	body, err := g.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &g.merchant)
	if err != nil {
		g.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}

	g.merchant.ID = uuid.New()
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

	return g.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: g.merchant.ID.String(),
		DomainID:   g.State.AuthDomains.Merchant.ID,
	})
}

func (g *getUserByPhone) iRequestToGetTheUserWithPhone(phone string) error {
	g.apiTest.URL = "/v2/merchants/" + g.merchant.ID.String() + "/users/phone/" + phone
	g.phone = phone
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SendRequest()

	return nil
}

func (g *getUserByPhone) iShouldGetTheUserDetails() error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	want, err := g.Platform.SSO.GetUserByPhone(context.Background(), g.phone)
	if err != nil {
		return err
	}

	var got dto.UserInfo
	if err := g.apiTest.UnmarshalResponseBodyPath("data", &got); err != nil {
		return err
	}

	if err := utils.StructEqual(*want, got, []string{
		"ID",
		"FirstName",
		"MiddleName",
		"LastName",
		"Email",
		"Phone",
		"Gender",
		"ProfilePicture"}); err != nil {
		return err
	}

	return nil
}

func (g *getUserByPhone) myRequestShouldFailWithMessage(message string) error {
	// check error message or field error
	err := g.apiTest.AssertStatusCode(http.StatusBadRequest)
	if err != nil {
		err := g.apiTest.AssertStatusCode(http.StatusNotFound)
		if err != nil {
			return err
		}
	}

	err = g.apiTest.AssertStringValueOnPathInResponse("error.message", message)
	if err != nil {
		err := g.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
		if err != nil {
			return err
		}
	}

	return nil
}

func (g *getUserByPhone) iAmLoggedInAsAMerchantUser() error {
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

func (g *getUserByPhone) iHaveThePermission(perm string) error {
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	_, err := g.AssignRole(user, g.merchant.ID.String(), "mod", []permission.Permissions{permission.Permissions(perm)})
	return err
}

func (g *getUserByPhone) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^I am logged in as a merchant user$`, g.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, g.iHaveThePermission)
	ctx.Step(`^I request to get the user with phone "([^"]*)"$`, g.iRequestToGetTheUserWithPhone)
	ctx.Step(`^I should get the user details$`, g.iShouldGetTheUserDetails)
	ctx.Step(`^My request should fail with message "([^"]*)"$`, g.myRequestShouldFailWithMessage)
	ctx.Step(`^the merchant is registered with the following information:$`,
		g.theMerchantIsRegistersWithTheFollowingInformation)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := g.PersistDB.TruncateTable(ctx, g.Logger, []string{"merchants"}); err != nil {
			return ctx, err
		}

		err := g.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           g.user,
		})
		return ctx, err
	})
}
