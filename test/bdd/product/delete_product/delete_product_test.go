package deleteproduct

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/test"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type deleteProduct struct {
	test.Instance
	apiTest   src.ApiTest
	product   []dto.Product
	dropDb    func() error
	pgxSeeder seed.DB
	merchant  []dto.Merchant
	branch    []dto.Branch
}

func TestDeleteProduct(t *testing.T) {
	r := &deleteProduct{}
	r.Instance, r.dropDb = test.Initiate("../../../../")
	r.pgxSeeder = &test.PgxSeeder{
		DB: r.Conn,
	}
	r.apiTest.InitializeServer(r.Server)
	r.apiTest.RunTest(t, "delete product test", &src.TestOptions{
		Paths: []string{
			"feature/delete_product.feature",
		},
	}, r.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := r.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}
func (d *deleteProduct) aMerchantHasBeenRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := d.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	merchantDetail := dto.Merchant{}
	err = json.Unmarshal([]byte(body), &merchantDetail)
	if err != nil {
		d.Logger.Error(context.Background(),
			"unable to unmarshal feature file data to merchant model", zap.Error(err))
		return err
	}

	merchantDetail.ID = uuid.New()
	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           merchantDetail,
	})
	if err != nil {
		d.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchants", zap.Error(err))
		return err
	}
	merchantDetail1 := dto.Merchant{
		ID:              uuid.New(),
		Name:            "ADIU",
		Email:           "test@test.com",
		PhoneNumber:     "0973108683",
		Address:         "bole",
		MerchantName:    "ADIU Communication Services",
		LicenseDocument: "test/.pdf",
		LicenseNumber:   "1234769ru0tjlvnjfnx",
		TINNumber:       "zbkxb750w048092592",
		Secret:          "iszbcvc cxkh ",
		Logo:            "@ADIU",
		Recurring:       "YES",
		Detail:          "ufzdvcksfvdfvjkd",
		ReturnURL:       "test/home",
		CallbackURL:     "test/callback",
		Status:          "ACTIVE",
		WalletID:        "1234567896543254657765456787654434467",
		CreatedAt:       time.Time{},
		UpdatedAt:       time.Time{},
	}
	err = d.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           merchantDetail1,
	})
	if err != nil {
		d.Instance.Logger.Error(context.Background(),
			"error unable to seed test merchants", zap.Error(err))
		return err
	}
	d.merchant = append(d.merchant, merchantDetail, merchantDetail1)
	for i := 0; i < 2; i++ {
		//seed test branch data
		d.branch = append(d.branch, dto.Branch{
			ID:                 uuid.New(),
			MerchantID:         d.merchant[i].ID,
			MerchantBranchCode: "HQ0123",
			Name:               "HQ",
			Email:              "hq@twofcapital.com",
			Phone:              "0988888888",
			Address:            "Bole, Addis Ababa, Ethiopia",
			Website:            "www.twofcapital.com",
			IsDefault:          constant.StatusBoolYes,
			Status:             constant.StatusActive,
		})
		err := d.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "branches",
			PrimaryKeyName: "id",
			Data:           d.branch[i],
		})
		if err != nil {
			return err
		}
	}
	return nil

}

func (d *deleteProduct) iAmLoggedInAndHaveAPermissionAndHaveExistingRegisteredProduct() error {
	//seed test product data
	for i := 0; i < 2; i++ {
		d.product = append(d.product, dto.Product{
			ID:          uuid.New(),
			Name:        "sewasew multi midea",
			BranchID:    d.branch[i].ID,
			Description: "Sewasew music stream",
			MerchantID:  d.merchant[i].ID,
		})
		err := d.pgxSeeder.Feed(test.PgxSeederTable{
			TableName:      "products",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":          d.product[i].ID,
				"name":        d.product[i].Name,
				"branch_id":   d.branch[i].ID,
				"merchant_id": d.product[i].MerchantID,
				"description": "Sewasew music stream",
			},
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func (d *deleteProduct) iSendARequestToDeleteTheProduct() error {
	d.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/products/%v/delete", d.merchant[0].ID, d.product[0].ID)
	d.apiTest.Method = http.MethodPatch
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SendRequest()
	return nil
}

func (d *deleteProduct) iSendARequestToDeleteTheProductOfOthereMerchant() error {
	d.apiTest.URL = fmt.Sprintf("/v2/merchants/%v/products/%v/delete", d.merchant[0].ID, d.product[1].ID)
	d.apiTest.Method = http.MethodPatch
	d.apiTest.SetHeader("Content-Type", "application/json")
	d.apiTest.SendRequest()
	return nil
}

func (d *deleteProduct) productAndEvryDataRelattedToThisProductShouldBeDeletedSuccessfully() error {
	return d.apiTest.AssertStatusCode(http.StatusOK)
}

func (d *deleteProduct) productShouldNotBeDeletedWithFieldErrorMessage(arg1 string) error {
	return d.apiTest.AssertStatusCode(http.StatusUnauthorized)
}

func (d *deleteProduct) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^a merchant has been registered in the system$`, d.aMerchantHasBeenRegisteredInTheSystem)
	ctx.Step(`^I am logged in and have a permission and have existing registered product$`, d.iAmLoggedInAndHaveAPermissionAndHaveExistingRegisteredProduct)
	ctx.Step(`^I send a request to delete the product$`, d.iSendARequestToDeleteTheProduct)
	ctx.Step(`^I send a request to delete the product of othere merchant$`, d.iSendARequestToDeleteTheProductOfOthereMerchant)
	ctx.Step(`^product and evry data relatted to this product should be deleted successfully$`, d.productAndEvryDataRelattedToThisProductShouldBeDeletedSuccessfully)
	ctx.Step(`^product should not be deleted with field error message "([^"]*)"$`, d.productShouldNotBeDeletedWithFieldErrorMessage)
	ctx.After(func(ctx context.Context, sc *godog.Scenario, _ error) (context.Context, error) {
		err := d.PersistDB.TruncateTable(ctx, d.Logger.Named("create product test"), []string{
			"products", "branches", "merchants",
		})
		if err != nil {
			return nil, err
		}
		d.merchant = nil
		d.branch = nil
		d.product = nil
		return ctx, nil
	})

}
