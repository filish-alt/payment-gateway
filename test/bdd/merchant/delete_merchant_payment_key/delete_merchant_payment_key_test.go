package deletemerchantpaymentkey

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

type deleteMerchantPaymentKey struct {
	test.Instance
	apiTest            src.ApiTest
	pgxSeeder          seed.DB
	merchant           dto.Merchant
	user               map[string]any
	merchantPaymentKey dto.MerchantPaymentKey
	paymentMethods     []dto.PaymentMethod
	acc                string
}

func TestGetListOfMerchantKeys(t *testing.T) {
	d := &deleteMerchantPaymentKey{user: map[string]any{
		"id":     "7a628b40-8a65-4f6d-9a45-46b825feb4cb",
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	d.Instance = instance
	d.Instance.Logger.Named("delete-merchant-payment-key")
	d.pgxSeeder = &test.PgxSeeder{
		DB: d.Conn,
	}
	d.apiTest.InitializeServer(d.Instance.Server)
	d.apiTest.RunTest(t, "delete merchant payment key",
		&src.TestOptions{
			Paths: []string{
				"features/delete_merchant_payment_key.feature",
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

func (d *deleteMerchantPaymentKey) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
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

func (d *deleteMerchantPaymentKey) thereAreAListOfPaymentMethods(methods *godog.Table) error {
	body, err := d.apiTest.ReadRows(methods, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &d.paymentMethods)
	if err != nil {
		return err
	}

	//seed payment methods
	for i, v := range d.paymentMethods {
		d.paymentMethods[i].ID = uuid.New()
		v.ID = d.paymentMethods[i].ID

		err = d.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_methods",
			PrimaryKeyName: "id",
			Data:           v,
		})
		if err != nil {
			d.Instance.Logger.Error(context.Background(),
				"error unable to seed test payment methods", zap.Error(err))
			return err
		}
	}
	return nil
}

func (d *deleteMerchantPaymentKey) iAmLoggedInAsAMerchantUser() error {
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

func (d *deleteMerchantPaymentKey) iHaveThePermission(perm string) error {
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

func (d *deleteMerchantPaymentKey) iHaveMerchantPaymentKeyWithTheFollowingDetails(key *godog.Table) error {
	data, err := d.apiTest.ReadRow(key, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(data), &d.merchantPaymentKey); err != nil {
		d.Logger.Error(context.Background(),
			"unable to unmarshal merchant payment key feature file", zap.Error(err))
		return err
	}

	d.merchantPaymentKey.ID = uuid.New()
	d.merchantPaymentKey.TokenID = uuid.New()
	d.merchantPaymentKey.PaymentMethodID = d.paymentMethods[0].ID

	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_payment_keys",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                d.merchantPaymentKey.ID,
			"token_id":          d.merchantPaymentKey.TokenID,
			"client_id":         d.merchantPaymentKey.ClientID,
			"status":            d.merchantPaymentKey.Status,
			"merchant_id":       d.merchant.ID,
			"payment_method_id": d.merchantPaymentKey.PaymentMethodID,
		},
	})
	if err != nil {
		return err
	}
	return nil
}

func (d *deleteMerchantPaymentKey) iSendARequestToDeleteTheMerchantPaymentKey() error {
	d.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/merchant_payment_keys/%v", d.merchant.ID, d.merchantPaymentKey.ID)
	d.apiTest.Method = http.MethodDelete
	d.apiTest.SetHeader("Authorization", "Bearer "+d.acc)
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SendRequest()
	return nil
}

func (d *deleteMerchantPaymentKey) theMerchantPaymentKeyShouldBeDeletedSuccessfully() error {
	if err := d.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	response := dto.DeleteMerchantKeyConfirmation{}
	if err := d.apiTest.UnmarshalResponseBodyPath("data", &response); err != nil {
		er := errors.ErrInternalServerError.Wrap(err,
			"unable to unmarshal merchant payment key delete response")
		d.Instance.Logger.Error(context.Background(),
			"unable to unmarshal merchant payment key delete response", zap.Error(er))
		return err
	}

	if err := d.apiTest.AssertEqual(response.Status, "INACTIVE"); err != nil {
		return err
	}

	var deletedAt time.Time
	query := "SELECT deleted_at FROM merchant_payment_keys WHERE id = $1"
	if err := d.Conn.QueryRow(context.Background(), query, d.merchantPaymentKey.ID).Scan(&deletedAt); err != nil {
		d.Logger.Error(context.Background(),
			"unable to get deleted_at in the merchant_payment_keys table", zap.Error(err))
		return err
	}

	if deletedAt.IsZero() {
		return fmt.Errorf("expected to get deleted_at is not null, but got null")
	}
	return nil
}

func (d *deleteMerchantPaymentKey) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant has been registered in the system:$`, d.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^there are a list of payment methods:$`, d.thereAreAListOfPaymentMethods)
	ctx.Step(`^I am logged in as a merchant user$`, d.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, d.iHaveThePermission)
	ctx.Step(`^I have merchant payment key with the following details:$`,
		d.iHaveMerchantPaymentKeyWithTheFollowingDetails)
	ctx.Step(`^I send a request to delete the merchant payment key$`, d.iSendARequestToDeleteTheMerchantPaymentKey)
	ctx.Step(`^The merchant payment key should be deleted successfully$`,
		d.theMerchantPaymentKeyShouldBeDeletedSuccessfully)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := d.Instance.PersistDB.TruncateTable(context.Background(), d.Logger,
			[]string{"merchant_payment_keys", "users", "merchants"})
		if err != nil {
			d.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
