package createrole

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type createRole struct {
	test.Instance
	apiTest    src.ApiTest
	permission *opa.Permission
	result     struct {
		OK   bool     `json:"ok"`
		Data opa.Role `json:"data"`
	}
	role      opa.CreateRole
	dropDb    func() error
	pgxSeeder seed.DB
	user      map[string]any
	acc       string
	merchant  dto.Merchant
}

func TestCreateRole(t *testing.T) {
	c := &createRole{user: map[string]any{
		"id":     "7a628b40-8a65-4f6d-9a45-46b825feb4cb",
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	c.Instance, c.dropDb = test.Initiate("../../../../")
	c.pgxSeeder = &test.PgxSeeder{
		DB: c.Conn,
	}
	c.apiTest.InitializeServer(c.Server)
	c.apiTest.RunTest(t, "create role test", &src.TestOptions{
		Paths: []string{
			"feature/create_role.feature",
		},
	}, c.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := c.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}
func (c *createRole) aRegisteredPermission(permission *godog.Table) error {
	body, err := c.apiTest.ReadRow(permission, []src.Type{
		{
			Column: "name",
			Kind:   src.Any,
		},
		{
			Column: "description",
			Kind:   src.Any,
		},
		{
			WithName: "statement",
			Columns:  []string{"action", "resource", "effect", "fields"},
			Kind:     src.Object,
		},
		{
			Column: "fields",
			Kind:   src.Array,
		},
	},
		true)
	if err != nil {
		return err
	}

	p := opa.RegisterTenantPermission{}

	if err := c.apiTest.UnmarshalJSON([]byte(body), &p); err != nil {
		return err
	}

	c.permission, err = c.Platform.Opa.CreateTenantPermission(context.Background(), opa.Request{
		Tenant: c.merchant.ID.String(),
	}, p)

	return err
}

func (c *createRole) iWantToCreateARoleWithTheAbovePermissions(role *godog.Table) error {
	body, err := c.apiTest.ReadRow(role, nil, false)
	if err != nil {
		return err
	}
	if err := c.apiTest.UnmarshalJSON([]byte(body), &c.role); err != nil {
		return err
	}

	c.role.PermissionsID = []string{c.permission.ID}
	req, err := json.Marshal(&c.role)
	if err != nil {
		return err
	}
	c.apiTest.Body = string(req)
	return nil
}

func (c *createRole) theRoleShouldSuccessfullyBeCreated() error {
	return c.apiTest.AssertStatusCode(http.StatusCreated)
}

func (c *createRole) iSendTheRequest() error {
	c.apiTest.URL = "/v2/merchants/" + c.merchant.ID.String() + "/roles"
	c.apiTest.Method = http.MethodPost
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()
	return nil
}

func (c *createRole) iAmLoggedIn() error {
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

func (c *createRole) theDetailsOfTheCreatedRoleShouldBeReturned() error {
	if err := c.apiTest.UnmarshalJSON(c.apiTest.ResponseBody, &c.result); err != nil {
		return err
	}

	if err := c.apiTest.AssertEqual(c.result.OK, true); err != nil {
		return err
	}
	if err := c.apiTest.AssertEqual(c.result.Data.Name, c.role.Name); err != nil {
		return err
	}

	return c.apiTest.AssertEqual(c.result.Data.Permissions, c.role.PermissionsID)
}

func (c *createRole) myRequestShouldFailWith(message string) error {
	if err := c.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}
	return c.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
}

func (c *createRole) iWantToCreateARoleWithTheFollowingPermissions(roleData *godog.Table) error {
	body, err := c.apiTest.ReadRow(roleData, []src.Type{
		{
			Column: "name",
			Kind:   src.Any,
		},
		{
			Column: "permissions_id",
			Kind:   src.Array,
		},
	},
		true)
	if err != nil {
		return err
	}

	c.apiTest.Body = string(body)
	return nil
}
func (c *createRole) aRegisteredMerchant(merchant *godog.Table) error {
	body, err := c.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}
	err = json.Unmarshal([]byte(body), &c.merchant)
	if err != nil {
		return err
	}

	c.merchant.ID = uuid.New()
	if err := c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           c.merchant,
	}); err != nil {
		return err
	}
	return c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: c.merchant.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	})
}

func (c *createRole) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := c.pgxSeeder.Starve(test.PgxSeederTable{
			TableName:      "users",
			PrimaryKeyName: "id",
			Data:           c.user,
		})
		if err != nil {
			return nil, err
		}
		return ctx, nil
	})
	ctx.Step(`^a registered merchant$`, c.aRegisteredMerchant)
	ctx.Step(`^I am logged in$`, c.iAmLoggedIn)
	ctx.Step(`^a registered permission$`, c.aRegisteredPermission)
	ctx.Step(`^the role should successfully be created$`, c.theRoleShouldSuccessfullyBeCreated)
	ctx.Step(`^I send the request$`, c.iSendTheRequest)
	ctx.Step(`^I want to create a role with the above permissions$`, c.iWantToCreateARoleWithTheAbovePermissions)
	ctx.Step(`^the details of the created role should be returned$`, c.theDetailsOfTheCreatedRoleShouldBeReturned)
	ctx.Step(`^my request should fail with "([^"]*)"$`, c.myRequestShouldFailWith)
	ctx.Step(`^I want to create a role with the following permissions$`, c.iWantToCreateARoleWithTheFollowingPermissions)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := c.Instance.PersistDB.TruncateTable(context.Background(), c.Instance.Logger,
			[]string{"user_mandate", "transactions", "call_backs", "payment_intents",
				"user_subscription_payment_methods", "user_subscriptions",
				"prices", "currencies", "products", "branches",
				"customers", "merchant_keys", "merchants"})
		if err != nil {
			c.Instance.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
