package partnershipapproval

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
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

type partnershipApproval struct {
	test.Instance
	apiTest        src.ApiTest
	pgxSeeder      seed.DB
	merchant       dto.Merchant
	merchantKey    map[string]any
	token          string
	branch         dto.Branch
	currency       dto.Currency
	user           map[string]any
	acc            string
	parentMerchant dto.Merchant
	partnershipID  uuid.UUID
}

func TestPartnershipApproval(t *testing.T) {
	p := &partnershipApproval{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	instance, cleanDB := test.Initiate("../../../../")
	p.Instance = instance
	p.Logger.Named("init-partnership-approval-test")
	p.pgxSeeder = &test.PgxSeeder{
		DB: p.Conn,
	}
	p.apiTest.InitializeServer(p.Server)
	p.apiTest.RunTest(t, "partnership approval",
		&src.TestOptions{
			Paths: []string{
				"feature/partnership_approval.feature",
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

func (c *partnershipApproval) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := c.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           m,
	})
	if err != nil {
		return err
	}

	c.merchant = m

	token, tokenID, err := c.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	webHookSecret := c.Platform.Token.GenerateRandomKey()

	c.merchantKey = map[string]any{
		"id":             uuid.New(),
		"token_id":       tokenID,
		"webhook_secret": webHookSecret,
		"merchant_id":    m.ID,
		"status":         constant.StatusActive,
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_keys",
		PrimaryKeyName: "id",
		Data:           c.merchantKey,
	})
	if err != nil {
		c.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	c.token = token

	// seed branch and currency
	//seed test branch data
	c.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         c.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "0988888888",
		Address:            "Bole, Addis Ababa, Ethiopia",
		Website:            "www.twofcapital.com",
		IsDefault:          constant.StatusBoolYes,
		Status:             constant.StatusActive,
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "branches",
		PrimaryKeyName: "id",
		Data:           c.branch,
	})
	if err != nil {
		c.Logger.Error(context.Background(),
			"error unable to seed test branch", zap.Error(err))

		return err
	}
	//test currency data
	c.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           c.currency,
	})
	if err != nil {
		c.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	return c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	})
}
func (c *partnershipApproval) iAmLoggedInAsAMerchantUser() error {
	c.user = map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}

	err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           c.user,
	})
	if err != nil {
		return err
	}

	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	c.acc, err = sso.GetAccessTokenFor(user, &c.Platform.SSO)

	return err
}

func (c *partnershipApproval) iHaveThePermission(perm string) error {
	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := c.merchant.ID.String()

	_, err := c.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})
	if err != nil {
		return err
	}

	return nil
}

func (c *partnershipApproval) iHaveParentMerchant(parentMerchant *godog.Table) error {
	body, err := c.apiTest.ReadRow(parentMerchant, nil, true)
	if err != nil {
		return err
	}

	pm := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &pm)
	if err != nil {
		return err
	}

	pm.ID = uuid.New()

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           pm,
	})
	if err != nil {
		return err
	}

	c.parentMerchant = pm

	return nil
}

func (c *partnershipApproval) parentMerchantCreatesPartnershipWithMe(partnership *godog.Table) error {
	body, err := c.apiTest.ReadRow(partnership, nil, true)
	if err != nil {
		return err
	}

	input := dto.CreatePartnerMerchantParams{}

	err = json.Unmarshal([]byte(body), &input)
	if err != nil {
		return err
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "partner_merchants",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":                     uuid.New(),
			"third_party_id":         input.ThirdPartyID,
			"partner_id":             c.merchant.ID,
			"parent_id":              c.parentMerchant.ID,
			"amount_type":            input.AmountType,
			"amount":                 input.Amount,
			"payment_delay_interval": input.PaymentDelayInterval,
		},
	})
	if err != nil {
		return err
	}

	pData, err := c.PersistDB.GetPartnerMerchantByPartnerAndParent(
		context.Background(), db.GetPartnerMerchantByPartnerAndParentParams{
			PartnerID: c.merchant.ID,
			ParentID:  c.parentMerchant.ID,
		})
	if err != nil {
		return err
	}

	c.partnershipID = pData.ID

	return nil
}

func (c *partnershipApproval) iRequestToApprovePartnershipWithParentMerchant() error {
	c.apiTest.URL = "/api/v2/merchants/" + c.merchant.ID.String() + "/approve_partnership/" + c.partnershipID.String()
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.Method = http.MethodPatch
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *partnershipApproval) thePartnershipShouldBeApproved() error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	return nil
}

func (c *partnershipApproval) iRequestToApprovePartnershipWithParentMerchantTwoTimes() error {
	c.apiTest.URL = "/api/v2/merchants/" + c.merchant.ID.String() + "/approve_partnership/" + c.partnershipID.String()
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.Method = http.MethodPatch
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()
	c.apiTest.SendRequest()

	return nil
}

func (c *partnershipApproval) theSystemShouldDisplayError(message string) error {
	if err := c.apiTest.AssertStatusCode(http.StatusConflict); err != nil {
		return err
	}

	return c.apiTest.AssertStringValueOnPathInResponse("error.message", message)
}

func (c *partnershipApproval) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Before(func(ctx context.Context, _ *godog.Scenario) (context.Context, error) {
		c.apiTest.Method = http.MethodPatch
		c.apiTest.SetHeader("Content-Type", "application/json")

		return ctx, nil
	})
	ctx.Step(`^A merchant is registered in the system$`, c.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I have the "([^"]*)" permission$`, c.iHaveThePermission)
	ctx.Step(`^I am logged in as a merchant user$`, c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have parent merchant$`, c.iHaveParentMerchant)
	ctx.Step(`^Parent merchant creates partnership with me$`, c.parentMerchantCreatesPartnershipWithMe)

	ctx.Step(`^I request to approve partnership with parent merchant$`,
		c.iRequestToApprovePartnershipWithParentMerchant)
	ctx.Step(`^the partnership should be approved$`, c.thePartnershipShouldBeApproved)

	ctx.Step(`^I request to approve partnership with parent merchant two times$`,
		c.iRequestToApprovePartnershipWithParentMerchantTwoTimes)
	ctx.Step(`^The system should display error "([^"]*)"$`, c.theSystemShouldDisplayError)

	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		if err := c.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           c.user,
		}); err != nil {
			return ctx, err
		}

		err := c.PersistDB.TruncateTable(
			context.Background(),
			c.Logger,
			[]string{
				"payment_intents",
				"currencies",
				"branches",
				"merchant_keys",
				"customers",
				"partner_merchants",
				"merchants",
			},
		)
		if err != nil {
			c.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
