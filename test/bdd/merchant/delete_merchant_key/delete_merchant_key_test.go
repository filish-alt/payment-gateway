package deletemerchantkey

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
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

type deleteMerchantKey struct {
	test.Instance
	apiTest     src.ApiTest
	pgxSeeder   seed.DB
	merchant    dto.Merchant
	user        map[string]any
	merchantKey dto.MerchantKey
	acc         string
}

func TestGetListOfMerchantKeys(t *testing.T) {
	d := &deleteMerchantKey{user: map[string]any{
		"id":     "7a628b40-8a65-4f6d-9a45-46b825feb4cb",
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	d.Instance = instance
	d.Instance.Logger.Named("delete-merchant-key")
	d.pgxSeeder = &test.PgxSeeder{
		DB: d.Conn,
	}
	d.apiTest.InitializeServer(d.Instance.Server)
	d.apiTest.RunTest(t, "delete merchant key",
		&src.TestOptions{
			Paths: []string{
				"features/delete_merchant_key.feature",
			},
		},
		d.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		},
	)
}

func (d *deleteMerchantKey) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := d.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &d.merchant)
	if err != nil {
		d.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}

	d.merchant.ID = uuid.New()
	if err := d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           d.merchant,
	}); err != nil {
		return err
	}
	return d.Platform.Opa.CreateTenant(context.Background(),
		opa.CreateTenant{
			TenantName: d.merchant.ID.String(),
			DomainID:   d.State.AuthDomains.Merchant.ID,
		})
}

func (d *deleteMerchantKey) iAmLoggedInAsAMerchantUser() error {
	err := d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           d.user,
	})
	if err != nil {
		return err
	}

	user, ok := d.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	d.acc, err = sso.GetAccessTokenFor(user, &d.Platform.SSO)

	return err
}

func (d *deleteMerchantKey) iHaveThePermission(perm string) error {
	user, ok := d.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := d.merchant.ID.String()
	_, err := d.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}
	return nil
}

func (d *deleteMerchantKey) iHaveMerchantKeyWithTheFollowingDetails(key *godog.Table) error {
	data, err := d.apiTest.ReadRow(key, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(data), &d.merchantKey); err != nil {
		d.Logger.Error(context.Background(),
			"unable to unmarshal merchant key feature file", zap.Error(err))
		return err
	}

	d.merchantKey.ID = uuid.New()
	d.merchantKey.TokenID = uuid.New()

	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":             d.merchantKey.ID,
			"token_id":       d.merchantKey.TokenID,
			"webhook_secret": d.merchantKey.WebhookSecret,
			"status":         d.merchantKey.Status,
			"merchant_id":    d.merchant.ID,
		},
	})
	if err != nil {
		return err
	}
	return nil
}

func (d *deleteMerchantKey) iSendARequestToDeleteTheMerchantKey() error {
	d.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/merchant_keys/%v", d.merchant.ID, d.merchantKey.ID)
	d.apiTest.Method = http.MethodDelete
	d.apiTest.SetHeader("Authorization", "Bearer "+d.acc)
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SendRequest()
	return nil
}

func (d *deleteMerchantKey) theMerchantKeyShouldBeDeletedSuccessfully() error {
	if err := d.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	response := dto.DeleteMerchantKeyConfirmation{}
	if err := d.apiTest.UnmarshalResponseBodyPath("data", &response); err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal merchant key delete response")
		d.Instance.Logger.Error(context.Background(),
			"unable to unmarshal merchant key delete response", zap.Error(er))
		return err
	}

	if err := d.apiTest.AssertEqual(response.Status, "INACTIVE"); err != nil {
		return err
	}

	var deletedAt time.Time
	query := "SELECT deleted_at FROM merchant_keys WHERE id = $1"
	if err := d.Conn.QueryRow(context.Background(), query, d.merchantKey.ID).Scan(&deletedAt); err != nil {
		d.Logger.Error(context.Background(),
			"unable to get deleted_at in the merchant_keys table", zap.Error(err))
		return err
	}

	if deletedAt.IsZero() {
		return fmt.Errorf("expected to get deleted_at is not null, but got null")
	}
	return nil
}
func (d *deleteMerchantKey) merchantLogsShouldBeRegisteredSuccessful() error {
	perm := "list-activity-logs"
	user, ok := d.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := d.merchant.ID.String()
	_, err := d.AssignRole(user, tenant, "mod1", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}
	d.apiTest.URL = fmt.Sprintf("/v2/merchants/%s/activity-log",
		d.merchant.ID.String())
	d.apiTest.Method = http.MethodGet
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SetHeader("Authorization", "Bearer "+d.acc)
	d.apiTest.SendRequest()
	if err := d.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	activityLog := []dto.ActivityLog{}
	err = d.apiTest.UnmarshalResponseBodyPath("data", &activityLog)
	if err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal activity log list response")
		d.Instance.Logger.Error(context.Background(),
			"unable to unmarshal activity log list response", zap.Error(er))
		return err
	}
	if len(activityLog) != 1 {
		d.Logger.Error(context.Background(), "invalid activity log")
		return fmt.Errorf("%v activity log found, expected 1", len(activityLog))
	}
	return nil
}
func (d *deleteMerchantKey) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant has been registered in the system:$`, d.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, d.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, d.iHaveThePermission)
	ctx.Step(`^I have merchant key with the following details:$`, d.iHaveMerchantKeyWithTheFollowingDetails)
	ctx.Step(`^I send a request to delete the merchant key$`, d.iSendARequestToDeleteTheMerchantKey)
	ctx.Step(`^The merchant key should be deleted successfully$`, d.theMerchantKeyShouldBeDeletedSuccessfully)
	ctx.Step(`^merchant logs should be registered successfully$`, d.merchantLogsShouldBeRegisteredSuccessful)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := d.Instance.PersistDB.TruncateTable(context.Background(), d.Logger,
			[]string{"activity_logs", "merchant_keys", "users", "merchants"})
		if err != nil {
			d.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
