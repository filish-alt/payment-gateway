package login

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type auth struct {
	test.Instance
	apiTest   src.ApiTest
	pgxSeeder seed.DB
	user      map[string]any
}

func TestSSOLogin(t *testing.T) {
	p := &auth{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("sso-login-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "sso-login-test",
		&src.TestOptions{
			Paths: []string{
				"feature/auth.feature",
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
func (c *auth) aUserExistsInTheSSOSystem() error {
	c.user = map[string]any{
		"id":           uuid.NewString(),
		"sso_id":       "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		"code":         "code-for-user-1",
		"redirect_uri": "redirect-uri-for-user-1",
		"access_token": "access-token-for-user-1",
	}

	return nil
}
func (c *auth) iAuthenticateWithValidCredentials() error {
	code, ok := c.user["code"].(string)
	if !ok || code == "" {
		return fmt.Errorf("user code is not set or is not a string")
	}

	redirectURI, ok := c.user["redirect_uri"].(string)
	if !ok || redirectURI == "" {
		return fmt.Errorf("user redirect_uri is not set or is not a string")
	}

	authRequest := dto.SSOTokenRequest{
		Code:        code,
		RedirectURI: redirectURI,
		GrantType:   "authorization_code",
	}

	body, err := json.Marshal(&authRequest)
	if err != nil {
		return fmt.Errorf("failed to marshal auth request: %w", err)
	}

	c.apiTest.Body = string(body)
	c.apiTest.URL = "/api/v2/auth/token"
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.Method = http.MethodPost
	c.apiTest.SendRequest()

	return nil
}
func (c *auth) iShouldBeLoggedInSuccessfully() error {
	time.Sleep(2 * time.Second) // wait for the async job to complete

	if c.apiTest.Response.Code != http.StatusCreated {
		return fmt.Errorf("expected status code 201 OK, got %v",
			c.apiTest.Response.Code)
	}

	userID, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("user sso_id is not a string")
	}

	_, err := c.PersistDB.GetAccounts(context.Background(), db.GetAccountsParams{
		UserID: sql.StringOrNull(userID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			return fmt.Errorf("user wallet not found for user ID %s: %w",
				userID, sqlcerr.ErrNoRows)
		}

		return fmt.Errorf("error fetching user wallet: %w", err)
	}

	user, err := c.PersistDB.GetUsersBySSOID(context.Background(), userID)
	if err != nil {
		return err
	}

	if user.WalletID.String == "" {
		return fmt.Errorf("wallet id expected, but got empty for user %s", userID)
	}

	return nil
}
func (c *auth) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^A user exists in the SSO system$`,
		c.aUserExistsInTheSSOSystem)
	ctx.Step(`^I authenticate with valid user credentials$`,
		c.iAuthenticateWithValidCredentials)
	ctx.Step(`^I should be logged in successfully and should receive a valid authentication token$`,
		c.iShouldBeLoggedInSuccessfully)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := c.PersistDB.TruncateTable(context.Background(), c.Logger,
			[]string{"accounts", "users"})
		if err != nil {
			c.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		c.user = nil

		return ctx, nil
	})
}
