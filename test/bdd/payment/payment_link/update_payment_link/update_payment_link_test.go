package updatepaymentlink

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type updatePaymentLinkTest struct {
	test.Instance
	apiTest             src.ApiTest
	pgxSeeder           seed.DB
	merchant            dto.Merchant
	currency            dto.Currency
	branch              dto.Branch
	wallet              dto.Wallet
	user                map[string]any
	acc                 string
	paymentLink         dto.PaymentLink
	updateData          dto.UpdatePaymentLink
	targetPaymentLinkID string
	hasPermission       bool
}

func TestUpdatePaymentLink(t *testing.T) {
	u := &updatePaymentLinkTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../../")
	u.Instance = instance
	u.Logger.Named("update-payment-link-test")
	u.pgxSeeder = &test.PgxSeeder{
		DB: u.Conn,
	}
	u.apiTest.InitializeServer(u.Server)
	u.apiTest.RunTest(t, "update payment link",
		&src.TestOptions{
			Paths: []string{
				"feature/update_payment_link.feature",
			},
		},
		u.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (u *updatePaymentLinkTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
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
	if err := u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           u.merchant,
	}); err != nil {
		return err
	}

	if _, err := u.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  u.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	if err := u.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: u.merchant.ID.String(),
		DomainID:   u.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}
	

	// Test currency data
	u.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           u.currency,
	})

	if err != nil {
		u.Logger.Error(context.Background(),
			"error unable to seed test currency", zap.Error(err))
		return err
	}

	// Seed test branch data
	u.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         u.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           u.branch,
	})

	if err != nil {
		u.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}

	return nil
}


func (u *updatePaymentLinkTest) aPaymentLinkExistsInTheSystem(paymentLinkTable *godog.Table) error {
	body, err := u.apiTest.ReadRow(paymentLinkTable, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	var linkData map[string]interface{}
	err = json.Unmarshal([]byte(body), &linkData)
	if err != nil {
		return err
	}

	u.paymentLink = dto.PaymentLink{
		ID:          uuid.New(),
		MerchantID:  u.merchant.ID,
		Title:       linkData["title"].(string),
		Description: linkData["description"].(string),
		Amount:      decimal.NewFromFloat(linkData["amount"].(float64)),
		Code:   linkData["short_code"].(string),
		Status:      constant.Status(linkData["status"].(string)),
		CurrencyID:  u.currency.ID,
		LinkURL:     fmt.Sprintf("https://example.com/pay/%s", linkData["short_code"].(string)),
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	err = u.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_links",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          u.paymentLink.ID,
			"merchant_id": u.paymentLink.MerchantID,
			"title":       u.paymentLink.Title,
			"description": u.paymentLink.Description,
			"amount":      u.paymentLink.Amount,
			"code":        u.paymentLink.Code,
			"status":      u.paymentLink.Status,
			"currency_id": u.paymentLink.CurrencyID,
			"link_url":    u.paymentLink.LinkURL,
			"created_at":  u.paymentLink.CreatedAt,
			"updated_at":  u.paymentLink.UpdatedAt,
		},
	})

	if err != nil {
		u.Logger.Error(context.Background(),
			"error unable to seed test payment link", zap.Error(err))
		return err
	}

	return nil
}

func (u *updatePaymentLinkTest) iAmLoggedInAsAMerchantUser() error {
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

func (u *updatePaymentLinkTest) iHaveThePermission(perm string) error {
	user, ok := u.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := u.merchant.ID.String()
	_, err := u.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	
	if err == nil {
		u.hasPermission = true
	}

	return err
}


func (u *updatePaymentLinkTest) iUpdateThePaymentLinkWithTheFollowingDetails(updateTable *godog.Table) error {
	body, err := u.apiTest.ReadRow(updateTable, nil, true)
	if err != nil {
		return err
	}

	var updateData map[string]interface{}
	err = json.Unmarshal([]byte(body), &updateData)
	if err != nil {
		return err
	}

	// Build update payload
	updatePayload := dto.UpdatePaymentLink{}
	
	if title, exists := updateData["title"]; exists && title != nil {
		titleStr := title.(string)
		updatePayload.Title = titleStr
	}
	
	if description, exists := updateData["description"]; exists && description != nil {
		descStr := description.(string)
		updatePayload.Description = descStr
	}
	
	if status, exists := updateData["status"]; exists && status != nil {
		statusVal := constant.Status(status.(string))
		updatePayload.Status = statusVal
	}
	
	if expiresAt, exists := updateData["expires_at"]; exists && expiresAt != nil {
		expiresAtTime, err := time.Parse(time.RFC3339, expiresAt.(string))
		if err != nil {
			return fmt.Errorf("invalid expires_at format: %w", err)
		}
		updatePayload.ExpiresAt = expiresAtTime
	}

	u.updateData = updatePayload

	reqBody, err := json.Marshal(updatePayload)
	if err != nil {
		return err
	}

	u.apiTest.Body = string(reqBody)
	u.apiTest.URL = "/api/v2/merchants/" + u.merchant.ID.String() + "/payment-links/" + u.paymentLink.ID.String()
	u.apiTest.Method = http.MethodPut
	u.apiTest.SetHeader("Content-Type", "application/json")
	u.apiTest.SetHeader("Authorization", "Bearer "+u.acc)
	u.apiTest.SendRequest()

	return nil
}

func (u *updatePaymentLinkTest) iTryToUpdateAPaymentLinkWithID(paymentLinkID string) error {
	u.targetPaymentLinkID = paymentLinkID
	
	updatePayload := dto.UpdatePaymentLink{
		Title: "Test Update",
	}

	reqBody, err := json.Marshal(updatePayload)
	if err != nil {
		return err
	}

	u.apiTest.Body = string(reqBody)
	u.apiTest.URL = "/api/v2/merchants/" + u.merchant.ID.String() + "/payment-links/" + paymentLinkID
	u.apiTest.Method = http.MethodPut
	u.apiTest.SetHeader("Content-Type", "application/json")
	u.apiTest.SetHeader("Authorization", "Bearer "+u.acc)
	u.apiTest.SendRequest()

	return nil
}

func (u *updatePaymentLinkTest) thePaymentLinkShouldBeUpdatedSuccessfully() error {
	return u.apiTest.AssertStatusCode(http.StatusOK)
}






func (u *updatePaymentLinkTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := u.PersistDB.TruncateTable(ctx, u.Logger.Named("update payment link test"), []string{
			"payment_links",
			"wallets",
			"merchants",
			"currencies",
			"users",
			"branches",
		})
		if err != nil {
			return nil, err
		}

		// Reset test data
		u.paymentLink = dto.PaymentLink{}
		u.updateData = dto.UpdatePaymentLink{}
		u.targetPaymentLinkID = ""
		u.hasPermission = false

		return ctx, nil
	})

	ctx.Step(`^a merchant has been registered in the system$`, u.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^a payment link exists in the system$`, u.aPaymentLinkExistsInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, u.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, u.iHaveThePermission)
	ctx.Step(`^I update the payment link with the following details$`, u.iUpdateThePaymentLinkWithTheFollowingDetails)
	ctx.Step(`^I try to update a payment link with ID "([^"]*)"$`, u.iTryToUpdateAPaymentLinkWithID)
	ctx.Step(`^the payment link should be updated successfully$`, u.thePaymentLinkShouldBeUpdatedSuccessfully)
	
	
}
