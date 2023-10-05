package userauthentication_test

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type userAuthenticationTest struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	user      dto.Users
}

func TestMerchantRegistration(t *testing.T) {
	m := &userAuthenticationTest{}
	instance, cleanDB := test.Initiate("../../../")
	m.Instance = instance
	m.Instance.Logger.Named("user-authentication-test")
	m.pgxSeeder = &test.PgxSeeder{
		DB: m.Instance.Conn,
	}
	m.apiTest.InitializeServer(m.Instance.Server)
	m.apiTest.RunTest(t, "merchant registration test",
		&src.TestOptions{
			Paths: []string{
				"feature/user_authentication.feature",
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
func (u *userAuthenticationTest) iShouldSuccessfullyLoginWithANewAccount() error {
	if err := u.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}
	accessToken, err := sso.GetAccessTokenFor(u.user.SsoID, &u.Platform.SSO)
	if err != nil {
		return err
	}
	if err := u.apiTest.AssertStringValueOnPathInResponse("data.access_token", accessToken); err != nil {
		return err
	}
	if err := u.apiTest.AssertStringValueOnPathInResponse("data.refresh_token", "refresh-token-for-user-1"); err != nil {
		return err
	}

	idToken, err := sso.GetIDTokenFor(u.user.SsoID, &u.Platform.SSO)
	if err != nil {
		return err
	}
	if err := u.apiTest.AssertStringValueOnPathInResponse("data.id_token", idToken); err != nil {
		return err
	}
	return nil
}

func (u *userAuthenticationTest) iShouldSuccessfullyLoginWithMyExistingAccount() error {
	if err := u.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}
	accessToken, err := sso.GetAccessTokenFor(u.user.SsoID, &u.Platform.SSO)
	if err != nil {
		return err
	}
	if err := u.apiTest.AssertStringValueOnPathInResponse("data.access_token", accessToken); err != nil {
		return err
	}
	if err := u.apiTest.AssertStringValueOnPathInResponse("data.refresh_token", "refresh-token-for-user-1"); err != nil {
		return err
	}

	idToken, err := sso.GetIDTokenFor(u.user.SsoID, &u.Platform.SSO)
	if err != nil {
		return err
	}
	if err := u.apiTest.AssertStringValueOnPathInResponse("data.id_token", idToken); err != nil {
		return err
	}
	return nil
}

func (u *userAuthenticationTest) iTryToLoginWithMySsoAccount() error {
	// submit code in exchange for an access token
	u.apiTest.SetBodyMap(map[string]interface{}{
		"code":         "code-for-user-1",
		"redirect_uri": "redirect-uri-for-user-1",
		"grant_type":   "authorization_code",
	})
	u.apiTest.Method = http.MethodPost
	u.apiTest.URL = "/v2/auth/token"
	u.apiTest.SetHeader("Content-Type", "application/json")
	u.apiTest.SendRequest()
	return nil
}

func (u *userAuthenticationTest) myAccountDoesNotExistOnPaymentGateway() error {
	return nil
}

func (u *userAuthenticationTest) myAccountExistsOnPaymentGatewayWithSsoID(arg1 string) error {
	u.user = dto.Users{
		ID:        uuid.New(),
		SsoID:     "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		Status:    "ACTIVE",
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}
	if err := u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           u.user,
	}); err != nil {
		return err
	}
	return nil
}

func (u *userAuthenticationTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^I should successfully login with a new account$`, u.iShouldSuccessfullyLoginWithANewAccount)
	ctx.Step(`^I should successfully login with my existing account$`, u.iShouldSuccessfullyLoginWithMyExistingAccount)
	ctx.Step(`^I try to login with my sso account$`, u.iTryToLoginWithMySsoAccount)
	ctx.Step(`^my account does not exist on payment gateway$`, u.myAccountDoesNotExistOnPaymentGateway)
	ctx.Step(`^My account exists on payment gateway with ssoID <"([^"]*)">$`, u.myAccountExistsOnPaymentGatewayWithSsoID)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := u.Instance.PersistDB.TruncateTable(context.Background(), u.Instance.Logger,
			[]string{"users"})
		if err != nil {
			u.Instance.Logger.Warn(ctx, "error while truncating tables")
			return ctx, err
		}
		return ctx, nil
	})
}
