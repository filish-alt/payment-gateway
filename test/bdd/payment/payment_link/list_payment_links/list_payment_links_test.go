package listpaymentlinks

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

type listPaymentLinksTest struct {
	test.Instance
	apiTest       src.ApiTest
	pgxSeeder     seed.DB
	merchant      dto.Merchant
	currency      dto.Currency
	branch        dto.Branch
	wallet        dto.Wallet
	user          map[string]any
	acc           string
	paymentLinks  []dto.PaymentLink
	statusFilter  string
	page          int
	perPage       int
}

func TestListPaymentLinks(t *testing.T) {
	l := &listPaymentLinksTest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../../")
	l.Instance = instance
	l.Logger.Named("list-payment-links-test")
	l.pgxSeeder = &test.PgxSeeder{
		DB: l.Conn,
	}
	l.apiTest.InitializeServer(l.Server)
	l.apiTest.RunTest(t, "list payment links",
		&src.TestOptions{
			Paths: []string{
				"feature/list_payment_links.feature",
			},
		},
		l.InitializeScenario,
		func(ctx *godog.TestSuiteContext) {
			ctx.AfterSuite(func() {
				if err := cleanDB(); err != nil {
					t.Error(err)
				}
			})
		})
}

func (l *listPaymentLinksTest) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := l.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &l.merchant)
	if err != nil {
		l.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}

	l.merchant.ID = uuid.New()
	if err := l.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           l.merchant,
	}); err != nil {
		return err
	}

if _, err := l.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    "2000-3e8395e8-c554-45b2-b87c-0751507cd55b",
		MerchantID:  l.merchant.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	}); err != nil {
		return err
	}

	// Test currency data
	l.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = l.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           l.currency,
	})

	if err != nil {
		l.Logger.Error(context.Background(),
			"error unable to seed test currency", zap.Error(err))
		return err
	}

	if err := l.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: l.merchant.ID.String(),
		DomainID:   l.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}

	
	// Seed test branch data
	l.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         l.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}
	err = l.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           l.branch,
	})

	if err != nil {
		l.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))
		return err
	}

	return nil
}


func (l *listPaymentLinksTest) iAmLoggedInAsAMerchantUser() error {
	err := l.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           l.user,
	})
	if err != nil {
		return err
	}

	user, ok := l.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	l.acc, err = sso.GetAccessTokenFor(user, &l.Platform.SSO)

	return err
}

func (l *listPaymentLinksTest) iHaveThePermission(perm string) error {
	user, ok := l.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := l.merchant.ID.String()
	_, err := l.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (l *listPaymentLinksTest) multiplePaymentLinksExistInTheSystem(paymentLinksTable *godog.Table) error {
	body, err := l.apiTest.ReadRows(paymentLinksTable, []src.Type{
		{
			Column: "amount",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	var linkData []map[string]interface{}
	err = json.Unmarshal([]byte(body), &linkData)
	if err != nil {
		return err
	}

	l.paymentLinks = make([]dto.PaymentLink, len(linkData))

	for i, data := range linkData {
		paymentLink := dto.PaymentLink{
			ID:          uuid.New(),
			MerchantID:  l.merchant.ID,
			Title:       data["title"].(string),
			Description: data["description"].(string),
			Amount:      decimal.NewFromFloat(data["amount"].(float64)),
			Code:        data["code"].(string),
			Status:      constant.Status(data["status"].(string)),
			CurrencyID:  l.currency.ID,
			LinkURL:     fmt.Sprintf("https://example.com/pay/%s", data["code"].(string)),
			CreatedAt:   time.Now().Add(time.Duration(-i) * time.Hour), // Different creation times
			UpdatedAt:   time.Now(),
		}

		l.paymentLinks[i] = paymentLink

		err = l.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "payment_links",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":          paymentLink.ID,
				"merchant_id": paymentLink.MerchantID,
				"title":       paymentLink.Title,
				"description": paymentLink.Description,
				"amount":      paymentLink.Amount,
				"code":        paymentLink.Code,
				"status":      paymentLink.Status,
				"currency_id": paymentLink.CurrencyID,
				"link_url":    paymentLink.LinkURL,
				"created_at":  paymentLink.CreatedAt,
				"updated_at":  paymentLink.UpdatedAt,
			},
		})

		if err != nil {
			l.Logger.Error(context.Background(),
				"error unable to seed test payment link", zap.Error(err))
			return err
		}
	}

	return nil
}

func (l *listPaymentLinksTest) iSendARequestToListPaymentLinks() error {
	l.apiTest.URL = "/api/v2/merchants/" + l.merchant.ID.String() + "/payment-links"
	l.apiTest.Method = http.MethodGet
	l.apiTest.SetHeader("Content-Type", "application/json")
	l.apiTest.SetHeader("Authorization", "Bearer "+l.acc)
	l.apiTest.SendRequest()

	return nil
}

func (l *listPaymentLinksTest) iSendARequestToListPaymentLinksWithStatusFilter(status string) error {
	l.statusFilter = status
	l.apiTest.URL = "/api/v2/merchants/" + l.merchant.ID.String() + "/payment-links?status=" + status
	l.apiTest.Method = http.MethodGet
	l.apiTest.SetHeader("Content-Type", "application/json")
	l.apiTest.SetHeader("Authorization", "Bearer "+l.acc)
	l.apiTest.SendRequest()

	return nil
}



func (l *listPaymentLinksTest) thePaymentLinksShouldBeListedSuccessfully() error {
	return l.apiTest.AssertStatusCode(http.StatusOK)
}



func (l *listPaymentLinksTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := l.PersistDB.TruncateTable(ctx, l.Logger.Named("list payment links test"), []string{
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
		l.paymentLinks = nil
		l.statusFilter = ""
		l.page = 0
		l.perPage = 0

		return ctx, nil
	})

	ctx.Step(`^a merchant has been registered in the system$`, l.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, l.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, l.iHaveThePermission)
	ctx.Step(`^multiple payment links exist in the system$`, l.multiplePaymentLinksExistInTheSystem)
	ctx.Step(`^I send a request to list payment links$`, l.iSendARequestToListPaymentLinks)
	ctx.Step(`^I send a request to list payment links with status filter "([^"]*)"$`, l.iSendARequestToListPaymentLinksWithStatusFilter)
	ctx.Step(`^the payment links should be listed successfully$`, l.thePaymentLinksShouldBeListedSuccessfully)


}