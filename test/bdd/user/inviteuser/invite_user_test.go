package inviteuserbyphone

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

type inviteuserbyphone struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	user      map[string]any
	merchant  dto.Merchant
	acc       string
}

func TestInviteUserByPhone(t *testing.T) {
	l := &inviteuserbyphone{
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
		"invite user by phone test",
		&src.TestOptions{
			Paths: []string{"features/invite_user.feature"},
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
func (u *inviteuserbyphone) theMerchantIsRegisteredWithTheFollowingInformation(merchant *godog.Table) error {
	body, err := u.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &u.merchant)
	if err != nil {
		u.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))

		return err
	}

	u.merchant.ID = uuid.New()

	err = u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           u.merchant,
	})
	if err != nil {
		u.Instance.Logger.Named("Create user invite Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	return u.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: u.merchant.ID.String(),
		DomainID:   u.State.AuthDomains.Merchant.ID,
	})
}

func (u *inviteuserbyphone) iAmLoggedInAsAMerchantUser() error {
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

func (u *inviteuserbyphone) iHaveThePermission(perm string) error {
	user, ok := u.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	_, err := u.AssignRole(user, u.merchant.ID.String(), "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (u *inviteuserbyphone) iRequestInvitationToUserWithAndInvitationType(phone string, invitationType string) error {
	u.apiTest.URL = "/api/v2/merchants/" + u.merchant.ID.String() + "/users/invite-users"
	u.apiTest.SetHeader("Content-Type", "application/json")
	u.apiTest.Body = fmt.Sprintf(`{"phone_number": "%s", "invitation_type": "%s"}`, phone, invitationType)
	u.apiTest.Method = http.MethodPost
	u.apiTest.SetHeader("Authorization", "Bearer "+u.acc)
	u.apiTest.SendRequest()
	fmt.Println("Response Status:", u.apiTest.Response.Code)

	return nil
}

func (u *inviteuserbyphone) theResponseShouldBeOK() error {
	return u.apiTest.AssertStatusCode(http.StatusOK)
}

func (u *inviteuserbyphone) theRequestShouldFailWithMessage(message string) error {
	err := u.apiTest.AssertStatusCode(http.StatusBadRequest)
	if err != nil {
		return err
	}

	err = u.apiTest.AssertStringValueOnPathInResponse("error.message", message)
	if err != nil {
		err := u.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
		if err != nil {
			return err
		}
	}

	return nil
}
func (u *inviteuserbyphone) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^I am logged in as a merchant user$`, u.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, u.iHaveThePermission)
	ctx.Step(`^I request invitation to user with "([^"]*)" and invitation type "([^"]*)"$`,
		u.iRequestInvitationToUserWithAndInvitationType)
	ctx.Step(`^the merchant is registered with the following information:$`,
		u.theMerchantIsRegisteredWithTheFollowingInformation)
	ctx.Step(`^the response should be (\d+) OK$`, u.theResponseShouldBeOK)
	ctx.Step(`^the request should fail with message "([^"]*)"$`, u.theRequestShouldFailWithMessage)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := u.PersistDB.TruncateTable(ctx, u.Logger, []string{"merchants"}); err != nil {
			return ctx, err
		}

		err := u.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           u.user,
		})

		return ctx, err
	})
}
