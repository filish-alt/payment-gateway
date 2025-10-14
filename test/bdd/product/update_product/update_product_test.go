package updateproduct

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

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type updateProduct struct {
	test.Instance
	apiTest        src.ApiTest
	product        dto.Product
	updatedProduct dto.Product
	dropDb         func() error
	pgxSeeder      seed.DB
	merchant       dto.Merchant
	branch         dto.Branch
	user           map[string]any
	acc            string
}

func TestUpdateProduct(t *testing.T) {
	r := &updateProduct{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}
	r.Instance, r.dropDb = test.Initiate("../../../../")
	r.pgxSeeder = &test.PgxSeeder{
		DB: r.Conn,
	}
	r.apiTest.InitializeServer(r.Server)
	r.apiTest.RunTest(t, "update product test", &src.TestOptions{
		Paths: []string{
			"feature/update_product.feature",
		},
	}, r.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := r.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}
func (c *updateProduct) aProductHasBeenRegisteredInTheSystem(product *godog.Table) error {
	body, err := c.apiTest.ReadRow(product, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &c.product)
	if err != nil {
		c.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))

		return err
	}

	//seed test merchant data
	c.merchant = dto.Merchant{
		ID:              uuid.New(),
		Name:            "Twof Capital",
		Email:           "test@twofcapital.com",
		PhoneNumber:     "251988888888",
		Address:         "Bole, Addis Ababa, Ethiopia",
		MerchantName:    "test one merchant",
		LicenseDocument: "testmerchant.jpg",
		LicenseNumber:   "123456789",
		TINNumber:       "123456789",
		Secret:          "test12",
		Logo:            "test.merchant.jpg",
		Recurring:       "twofcapital.com",
		Detail:          "this is test merchant info",
		ReturnURL:       "https://twofcapital.com",
		Status:          constant.StatusActive,
	}

	err = c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           c.merchant,
	})
	if err != nil {
		c.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	if err := c.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: c.merchant.ID.String(),
		DomainID:   c.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}

	//seed test branch data
	c.branch = dto.Branch{
		ID:                 uuid.New(),
		MerchantID:         c.merchant.ID,
		MerchantBranchCode: "HQ0123",
		Name:               "HQ",
		Email:              "hq@twofcapital.com",
		Phone:              "251988888888",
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

	c.product.ID = uuid.New()
	c.product.MerchantID = c.merchant.ID
	c.product.BranchID = c.branch.ID

	return c.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "products",
		PrimaryKeyName: "id",
		Data: map[string]any{
			"id":          c.product.ID,
			"name":        c.product.Name,
			"status":      c.product.Status,
			"description": c.product.Description,
			"merchant_id": c.product.MerchantID,
		},
	})
}

func (c *updateProduct) iFillOutTheFollowingDetailsAboutTheProduct(product *godog.Table) error {
	body, err := c.apiTest.ReadRow(product, nil, true)
	if err != nil {
		return err
	}

	c.apiTest.Body = body

	return c.apiTest.UnmarshalJSON([]byte(body), &c.updatedProduct)
}

func (c *updateProduct) iSendARequestToUpdateTheProduct() error {
	c.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%s/products/%s",
		c.merchant.ID.String(), c.product.ID.String())
	c.apiTest.Method = http.MethodPatch
	c.apiTest.SetHeader("Content-Type", "application/json")
	c.apiTest.SetHeader("Authorization", "Bearer "+c.acc)
	c.apiTest.SendRequest()

	return nil
}

func (c *updateProduct) iAmLoggedInAsAMerchantUser() error {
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

func (c *updateProduct) iHaveThePermission(perm string) error {
	user, ok := c.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := c.merchant.ID.String()
	_, err := c.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}
func (c *updateProduct) productShouldBeUpdatedSuccessfully() error {
	if err := c.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	productResponse := dto.Product{}

	err := c.apiTest.UnmarshalResponseBodyPath("data", &productResponse)
	if err != nil {
		return err
	}
	//assert customer information
	err = utils.StructEqual(c.updatedProduct, productResponse, []string{
		"Description",
		"UpgradePolicy",
	})
	if err != nil {
		return err
	}

	return utils.StructEqual(c.product, productResponse, []string{
		"ID",
		"Name",
		"Status",
	})
}
func (c *updateProduct) TheSystemShouldReturnErrorMessage(errMsg string) error {
	return c.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errMsg)
}
func (c *updateProduct) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := c.PersistDB.TruncateTable(ctx, c.Logger.Named("create product test"), []string{
			"products", "branches", "merchants", "users",
		})
		if err != nil {
			return nil, err
		}

		return ctx, nil
	})
	ctx.Step(`^a product has been registered in the system$`, c.aProductHasBeenRegisteredInTheSystem)
	ctx.Step(`^I fill out the following details about the product$`, c.iFillOutTheFollowingDetailsAboutTheProduct)
	ctx.Step(`^I send a request to update the product$`, c.iSendARequestToUpdateTheProduct)
	ctx.Step(`product should be updated successfully$`, c.productShouldBeUpdatedSuccessfully)
	ctx.Step(`^I am logged in as a merchant user$`, c.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, c.iHaveThePermission)
	ctx.Step(
		`^the system should return error message "([^"]*)"$`,
		c.TheSystemShouldReturnErrorMessage,
	)
}
