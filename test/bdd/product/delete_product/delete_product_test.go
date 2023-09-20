package deleteproduct

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
)

type deleteProduct struct {
	test.Instance
	apiTest   src.ApiTest
	product   dto.Product
	dropDb    func() error
	pgxSeeder seed.DB
	merchant  dto.Merchant
}

func TestDeleteProduct(t *testing.T) {
	r := &deleteProduct{}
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
func (d *deleteProduct) aMerchantHasBeenRegisteredInTheSystem(arg1 *godog.Table) error {
	return godog.ErrPending
}

func (d *deleteProduct) iAmLoggedInAndHaveAPermissionAndHaveExistingRegisteredProduct() error {
	return godog.ErrPending
}

func (d *deleteProduct) iSendARequestToDeleteTheProduct() error {
	return godog.ErrPending
}

func (d *deleteProduct) iWantToDeleteAProduct() error {
	return godog.ErrPending
}

func (d *deleteProduct) iWantToDeleteAProductOfOthereMerchant() error {
	return godog.ErrPending
}

func (d *deleteProduct) productAndEvryDataRelattedToThisProductShouldBeDeletedSuccessfully() error {
	return godog.ErrPending
}

func (d *deleteProduct) productShouldNotBeDeletedWithFieldErrorMessage(arg1 string) error {
	return godog.ErrPending
}

func (d *deleteProduct) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := d.PersistDB.TruncateTable(ctx, d.Logger.Named("create product test"), []string{
			"products", "merchants",
		})
		if err != nil {
			return nil, err
		}
		return ctx, nil
	})
	ctx.Step(`^a merchant has been registered in the system$`, d.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^I am logged in and have a permission and have existing registered product$`,
		d.iAmLoggedInAndHaveAPermissionAndHaveExistingRegisteredProduct)
	ctx.Step(`^I send a request to delete the product$`, d.iSendARequestToDeleteTheProduct)
	ctx.Step(`^I want to delete a product$`, d.iWantToDeleteAProduct)
	ctx.Step(`^I want to delete a product of othere merchant$`,
		d.iWantToDeleteAProductOfOthereMerchant)
	ctx.Step(`^product and evry data relatted to this product should be deleted successfully$`,
		d.productAndEvryDataRelattedToThisProductShouldBeDeletedSuccessfully)
	ctx.Step(`^product should not be deleted with field error message "([^"]*)"$`,
		d.productShouldNotBeDeletedWithFieldErrorMessage)
}
