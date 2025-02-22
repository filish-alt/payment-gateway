package revokemerchantkey

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type revokeMerchantKeyTest struct {
	test.Instance
	apiTest     src.ApiTest
	merchant    dto.Merchant
	merchantKey map[string]any
	pgxSeeder   seed.DB
	user        map[string]any
	acc         string
	role        *opa.Role
}

func TestRevokeMerchantKey(t *testing.T) {
	r := &revokeMerchantKeyTest{user: map[string]any{
		"id":     "7a628b40-8a65-4f6d-9a45-46b825feb4cb",
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	r.Instance = instance
	r.Instance.Logger.Named("revoke-merchantkey-test")
	r.pgxSeeder = &test.PgxSeeder{
		DB: r.Instance.Conn,
	}
	r.apiTest.InitializeServer(r.Instance.Server)

	r.apiTest.RunTest(t, "revoke merchant key test",
		&src.TestOptions{
			Paths: []string{
				"feature/revoke_merchant_key.feature",
			},
		},
		r.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		},
	)

}
func (r *revokeMerchantKeyTest) theMerchantRegistersWithTheFollowingInformation(merchant *godog.Table) error {
	body, err := r.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &r.merchant)
	if err != nil {
		r.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}
	r.merchant.ID = uuid.New()
	err = r.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           r.merchant,
	})
	if err != nil {
		r.Instance.Logger.Named("Create User Subscription Test").Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))
		return err
	}

	return r.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: r.merchant.ID.String(),
		DomainID:   r.State.AuthDomains.Merchant.ID,
	})
}

func (r *revokeMerchantKeyTest) iAmLoggedInAsAMerchantUser() error {
	err := r.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           r.user,
	})
	if err != nil {
		return err
	}
	user, ok := r.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	r.acc, err = sso.GetAccessTokenFor(user, &r.Platform.SSO)
	return err
}

func (r *revokeMerchantKeyTest) iHaveThePermission(perm string) error {
	user, ok := r.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}
	var err error

	tenant := r.merchant.ID.String()
	r.role, err = r.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}
	return nil
}
func (r *revokeMerchantKeyTest) aMerchantKeyExists() error {

	_, tokenID, err := r.Platform.Token.CreatePasetoToken(r.merchant.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}
	webHookSecret := r.Platform.Token.GenerateRandomKey()

	r.merchantKey = map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webHookSecret,
		"merchant_id":    r.merchant.ID,
		"status":         constant.StatusActive,
	}

	return r.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           r.merchantKey,
	})
}

func (r *revokeMerchantKeyTest) iSendARequestToRevokeTheAPIKey() error {
	r.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/revoke-key", r.merchant.ID)
	r.apiTest.Method = http.MethodDelete
	r.apiTest.SetHeader("Content-Type", "application/json")
	r.apiTest.SetHeader("Authorization", "Bearer "+r.acc)
	r.apiTest.SendRequest()
	return nil
}

func (r *revokeMerchantKeyTest) theSystemShouldRevokeTheAPIKey() error {
	if err := r.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	query := `
    SELECT 1
    FROM merchant_keys
    WHERE merchant_id = $1 AND status = $2
`
	if _, err := r.Conn.Exec(context.Background(), query,
		r.merchantKey["merchant_id"], "INACTIVE"); err != nil {
		return fmt.Errorf("failed to verify key revocation in database: %v", err)
	}

	return nil
}

func (r *revokeMerchantKeyTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^the merchant registers with the following information:$`, r.theMerchantRegistersWithTheFollowingInformation)
	ctx.Step(`^I am logged in as a merchant user$`, r.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, r.iHaveThePermission)
	ctx.Step(`^a merchant key exists`, r.aMerchantKeyExists)
	ctx.Step(`^I send a request to revoke the API key$`, r.iSendARequestToRevokeTheAPIKey)
	ctx.Step(`^the system should revoke the API key$`, r.theSystemShouldRevokeTheAPIKey)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {

		err := r.Instance.PersistDB.TruncateTable(context.Background(), r.Instance.Logger,
			[]string{
				"merchant_keys", "merchants", "users",
			})
		if err != nil {
			r.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
