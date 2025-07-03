package addmerchantbankaccount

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
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type addMerchantBankAccount struct {
	test.Instance
	apiTest    src.ApiTest
	dropDb     func() error
	pgxSeeder  seed.DB
	user       map[string]any
	acc        string
	merchant   seed.Seed
	banks      []seed.Seed
	bankDetail map[string]interface{}
}

func TestAddMerchantBankAccount(t *testing.T) {
	a := &addMerchantBankAccount{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	},
		bankDetail: make(map[string]interface{}),
	}

	a.Instance, a.dropDb = test.Initiate("../../../../")
	a.pgxSeeder = &test.PgxSeeder{
		DB: a.Conn,
	}
	a.apiTest.InitializeServer(a.Server)
	a.apiTest.RunTest(t, "add merchant bank account test", &src.TestOptions{
		Paths: []string{
			"feature/add_merchant_bank_account.feature",
		},
	}, a.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := a.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (a *addMerchantBankAccount) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := a.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	a.merchant = seed.Seed{
		Name: "merchant",
		DB:   a.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := a.merchant.Feed(); err != nil {
		return err
	}

	return a.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   a.State.AuthDomains.Merchant.ID,
	})
}

func (a *addMerchantBankAccount) iAmLoggedInAsAMerchantUser() error {
	err := a.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           a.user,
	})
	if err != nil {
		return err
	}

	user, ok := a.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	a.acc, err = sso.GetAccessTokenFor(user, &a.Platform.SSO)

	return err
}

func (a *addMerchantBankAccount) iHaveThePermission(perm string) error {
	user, ok := a.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := a.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()

	_, err := a.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (a *addMerchantBankAccount) iSendARequestToAddTheAccount() error {
	pgxData, ok := a.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()

	a.apiTest.SetBodyMap(a.bankDetail)
	a.apiTest.URL = "/api/v2/merchants/" + tenant + "/accounts"
	a.apiTest.Method = http.MethodPost
	a.apiTest.SetHeader("Authorization", "Bearer "+a.acc)
	a.apiTest.SetHeader("Content-Type", "application/json")
	a.apiTest.SendRequest()

	return nil
}

func (a *addMerchantBankAccount) iWantToAddANew(account *godog.Table) error {
	var newBank struct {
		Bank          string `json:"bank,omitempty"`
		AccountNumber string `json:"account_number,omitempty"`
	}

	body, err := a.apiTest.ReadRow(account, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &newBank); err != nil {
		return err
	}

	ID := uuid.New()

	for _, b := range a.banks {
		bank, ok := b.Data.(test.PgxSeederTable).Data.(dto.PaymentMethod)
		if !ok {
			return fmt.Errorf("%v is not a valid payment method", b.Data)
		}

		if string(bank.Name) == newBank.Bank {
			ID = bank.ID
		}
	}

	a.bankDetail = map[string]interface{}{
		"bank_id":        ID,
		"account_number": newBank.AccountNumber,
	}

	return nil
}

func (a *addMerchantBankAccount) theRequestShouldBeSuccessful() error {
	if err := a.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	return a.apiTest.AssertBodyColumnsMatch()
}
func (a *addMerchantBankAccount) thereAreMultipleBankOptionsAvailable(args *godog.Table) error {
	b, err := a.apiTest.ReadCell(args, "bank", &src.Type{
		Kind:   src.Array,
		Column: "bank",
	})
	if err != nil {
		return err
	}

	banks, ok := b.([]string)
	if !ok {
		return fmt.Errorf("error accesing list of permissions")
	}

	for _, bank := range banks {
		pm := seed.Seed{
			Name: "payment-methods",
			DB:   a.pgxSeeder,
			Data: test.PgxSeederTable{
				TableName:      "payment_methods",
				PrimaryKeyName: "id",
				Data: dto.PaymentMethod{
					ID:                       uuid.New(),
					Label:                    bank,
					Name:                     constant.PaymentProvider(bank),
					Status:                   constant.StatusActive,
					WebSupport:               constant.StatusBoolYes,
					BillSupport:              constant.StatusBoolYes,
					RecurringSupport:         constant.StatusBoolYes,
					RequirePaymentInitiation: constant.StatusBoolNO,
					PayoutSupport:            constant.StatusBoolYes,
					RequireAccount:           constant.StatusBoolYes,
				},
			},
		}

		if err = pm.Feed(); err != nil {
			return err
		}

		a.banks = append(a.banks, pm)
	}

	return nil
}

func (a *addMerchantBankAccount) theBankAccountNumberIsAlreadyAdded(account *godog.Table) error {
	if err := a.iWantToAddANew(account); err != nil {
		return err
	}

	pgxData, ok := a.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	a.bankDetail["merchant_id"] = merchant.ID.String()
	a.bankDetail["id"] = uuid.New()

	return a.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchant_bank_accounts",
		PrimaryKeyName: "id",
		Data:           a.bankDetail,
	})
}

func (a *addMerchantBankAccount) theRequestShouldBeFailWithMessage(message string) error {
	if err := a.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return a.apiTest.AssertStringValueOnPathInResponse("error.message", message)
}

func (a *addMerchantBankAccount) theRequestShouldBeFailWithErrorMessage(message string) error {
	if err := a.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return a.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
}

func (a *addMerchantBankAccount) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			a.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := a.PersistDB.TruncateTable(ctx, a.Logger, []string{"merchant_bank_accounts"}); err != nil {
			return ctx, err
		}

		err = a.pgxSeeder.Starve(
			test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data:           a.user,
			},
		)
		if err != nil {
			return ctx, err
		}

		if _, ok := a.bankDetail["id"]; ok {
			err = a.pgxSeeder.Starve(
				test.PgxSeederTable{
					TableName:      "merchant_bank_accounts",
					PrimaryKeyName: "id",
					Data:           a.bankDetail,
				},
			)
			if err != nil {
				return ctx, err
			}
		}

		return ctx, seed.StarveSeeds(append(a.banks, a.merchant))
	})
	ctx.Step(`^A merchant is registered in the system$`, a.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, a.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, a.iHaveThePermission)
	ctx.Step(`^I send a request to add the account$`, a.iSendARequestToAddTheAccount)
	ctx.Step(`^I want to add a new$`, a.iWantToAddANew)
	ctx.Step(`^the request should be Successful$`, a.theRequestShouldBeSuccessful)
	ctx.Step(`^there are multiple bank options available$`, a.thereAreMultipleBankOptionsAvailable)
	ctx.Step(`^the bank account number is already added$`, a.theBankAccountNumberIsAlreadyAdded)
	ctx.Step(`^the request should be fail with "([^"]*)" message$`, a.theRequestShouldBeFailWithMessage)
	ctx.Step(`^the request should be fail with error "([^"]*)" message$`, a.theRequestShouldBeFailWithErrorMessage)
}
