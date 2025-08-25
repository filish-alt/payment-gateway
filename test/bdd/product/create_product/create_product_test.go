package createproduct

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type createProduct struct {
	test.Instance
	apiTest   src.ApiTest
	product   dto.Product
	dropDb    func() error
	pgxSeeder seed.DB
	merchant  dto.Merchant
	user      map[string]any
	acc       string
}

func TestCreateProduct(t *testing.T) {
	r := &createProduct{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	r.Instance, r.dropDb = test.Initiate("../../../../")
	r.pgxSeeder = &test.PgxSeeder{
		DB: r.Conn,
	}
	r.apiTest.InitializeServer(r.Server)
	r.apiTest.RunTest(t, "create product test", &src.TestOptions{
		Paths: []string{
			"feature/create_product.feature",
		},
	}, r.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := r.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}
func (c *createProduct) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := c.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &c.merchant)
	if err != nil {
		c.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))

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

func (c *createProduct) fillOutTheFollowingDetailsAboutTheProgram(product *godog.Table) error {
	body, err := c.apiTest.ReadRow(product, nil, true)
	if err != nil {
		return err
	}

	c.apiTest.Body = body

	return c.apiTest.UnmarshalJSON([]byte(body), &c.product)
}

func (c *createProduct) iSendARequestToCreateTheProduct() error {
	c.apiTest.URL = "/api/v2/merchants/" + c.merchant.ID.String() + "/products"
	c.apiTest.Method = http.MethodPost
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *createProduct) iWantToCreateAProgram() error {
	return nil
}

func (c *createProduct) productShouldBeCreatedSuccessfully() error {
	if err := c.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	if err := c.apiTest.AssertStringValueOnPathInResponse("data.name", c.product.Name); err != nil {
		return err
	}

	return c.apiTest.AssertStringValueOnPathInResponse("data.description", c.product.Description)
}
func (c *createProduct) programCreationShouldBeFailWithFieldErrorMessage(errMsg string) error {
	return c.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errMsg)
}

func (c *createProduct) productshouldbefail() error {
	if err := c.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return nil
}
func (c *createProduct) iAmLoggedInAsAMerchantUser() error {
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

func (c *createProduct) iHaveThePermission(perm string) error {
	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := c.merchant.ID.String()
	_, err := c.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (c *createProduct) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := c.PersistDB.TruncateTable(ctx, c.Logger.Named("create product test"), []string{
			"products", "merchants", "users",
		})
		if err != nil {
			return nil, err
		}

		return ctx, nil
	})
	ctx.Step(`^a merchant has been registered in the system$`, c.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^Fill out the following details about the program$`, c.fillOutTheFollowingDetailsAboutTheProgram)
	ctx.Step(`^I send a request to create the product$`, c.iSendARequestToCreateTheProduct)
	ctx.Step(`^I want to create a program$`, c.iWantToCreateAProgram)
	ctx.Step(`^product should be created successfully$`, c.productShouldBeCreatedSuccessfully)
	ctx.Step(`^product should be fail$`, c.productshouldbefail)
	ctx.Step(
		`^program creation should be fail with field error message "([^"]*)"$`,
		c.programCreationShouldBeFailWithFieldErrorMessage,
	)
	ctx.Step(`^I am logged in as a merchant user$`, c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, c.iHaveThePermission)
}
