package generatechallenge

import (
	"context"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type generateChallengeTest struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	user          map[string]any
	accessToken   string
	hasValidToken bool
	ssoID         string
	deviceID      string
	response      dto.BiometricChallenge
}

func TestGenerateLoginChallenge(t *testing.T) {
	g := &generateChallengeTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	var ok bool

	g.ssoID, ok = g.user["sso_id"].(string)
	if !ok {
		t.Fatalf("sso_id is not a string")
	}

	instance, cleanDB := test.Initiate("../../../../")
	g.Instance = instance
	g.Logger.Named("generate-login-challenge-test")
	g.pgxSeeder = &test.PgxSeeder{
		DB: g.Conn,
	}
	g.apiTest.InitializeServer(g.Server)
	g.apiTest.RunTest(t, "generate login challenge test",
		&src.TestOptions{
			Paths: []string{
				"feature/generate_challenge.feature",
			},
		},
		g.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (g *generateChallengeTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^I have a valid user account$`, g.iHaveAValidUserAccount)
	ctx.Step(`^I am authenticated with a valid JWT token$`, g.iAmAuthenticatedWithAValidJWTToken)
	ctx.Step(`^I set a device ID "([^"]*)" in the request header$`, g.iSetADeviceIDInTheRequestHeader)
	ctx.Step(`^I send a login challenge request$`, g.iSendALoginChallengeRequest)
	ctx.Step(`^the login challenge should be generated successfully$`,
		g.theLoginChallengeShouldBeGeneratedSuccessfully)
	ctx.Step(`^I should receive a success response with challenge data$`,
		g.iShouldReceiveASuccessResponseWithChallengeData)
	ctx.Step(`^I do not have a valid JWT token$`, g.iDoNotHaveAValidJWTToken)
	ctx.Step(`^I should receive an unauthorized error$`, g.iShouldReceiveAnUnauthorizedError)
	ctx.Step(`^I should receive a bad request error with message "([^"]*)"$`,
		g.iShouldReceiveABadRequestErrorWithMessage)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := g.PersistDB.TruncateTable(context.Background(), g.Logger,
			[]string{"users"})
		if err != nil {
			g.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		g.accessToken = ""
		g.response = dto.BiometricChallenge{}
		g.deviceID = ""
		challengeKey := fmt.Sprintf(constant.UserBiometricChallenge, g.ssoID)
		g.RedisClient.Del(context.Background(), challengeKey)

		return ctx, nil
	})
}

func (g *generateChallengeTest) iHaveAValidUserAccount() error {
	return g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           g.user,
	})
}

func (g *generateChallengeTest) iAmAuthenticatedWithAValidJWTToken() error {
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	g.hasValidToken = true

	accessToken, err := sso.GetAccessTokenFor(user, &g.Platform.SSO)
	if err != nil {
		return err
	}

	g.accessToken = accessToken

	return nil
}

func (g *generateChallengeTest) iSetADeviceIDInTheRequestHeader(deviceID string) error {
	g.deviceID = deviceID

	return nil
}

func (g *generateChallengeTest) iSendALoginChallengeRequest() error {
	g.apiTest.Method = http.MethodPost
	g.apiTest.URL = "/api/v2/auth/biometric/challenge"
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("X-Device-Fingerprint", g.deviceID)
	g.apiTest.SetHeader("Authorization", "Bearer "+g.accessToken)

	g.apiTest.SendRequest()

	return nil
}

func (g *generateChallengeTest) theLoginChallengeShouldBeGeneratedSuccessfully() error {
	if err := g.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	res := response.Response{}
	if err := g.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	return g.apiTest.AssertEqual(res.OK, true)
}

func (g *generateChallengeTest) iShouldReceiveASuccessResponseWithChallengeData() error {
	if err := g.apiTest.UnmarshalResponseBodyPath("data", &g.response); err != nil {
		return err
	}

	if err := g.apiTest.AssertEqual(g.response.ClientInfo.DeviceFingerprint, g.deviceID); err != nil {
		return err
	}

	if g.response.Challenge == "" {
		return fmt.Errorf("expected a generated challenge, but received an empty value")
	}

	return nil
}

func (g *generateChallengeTest) iDoNotHaveAValidJWTToken() error {
	g.accessToken = ""
	return nil
}

func (g *generateChallengeTest) iShouldReceiveAnUnauthorizedError() error {
	if err := g.apiTest.AssertStatusCode(http.StatusUnauthorized); err != nil {
		return err
	}

	res := response.Response{}
	if err := g.apiTest.UnmarshalResponseBody(&res); err != nil {
		return err
	}

	return g.apiTest.AssertEqual(res.OK, false)
}

func (g *generateChallengeTest) iShouldReceiveABadRequestErrorWithMessage(errMsg string) error {
	if err := g.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	if err := g.apiTest.AssertStringValueOnPathInResponse("error.message", errMsg); err != nil {
		return err
	}

	return nil
}
