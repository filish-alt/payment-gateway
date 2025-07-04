package updatemerchantbankaccount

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

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type updateMerchantBankAccount struct {
	test.Instance
	apiTest       src.ApiTest
	dropDb        func() error
	pgxSeeder     seed.DB
	user          map[string]any
	acc           string
	merchant      seed.Seed
	banks         []seed.Seed
	accountID     uuid.UUID
	merchantBank1 test.PgxSeederTable
	merchantBank2 test.PgxSeederTable
}

func TestUpdateMerchantBankAccount(t *testing.T) {
	u := &updateMerchantBankAccount{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	u.Instance, u.dropDb = test.Initiate("../../../../")
	u.pgxSeeder = &test.PgxSeeder{
		DB: u.Conn,
	}
	u.apiTest.InitializeServer(u.Server)
	u.apiTest.RunTest(t, "update merchant bank account test", &src.TestOptions{
		Paths: []string{
			"feature/update_merchant_bank_account.feature",
		},
	}, u.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := u.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (u *updateMerchantBankAccount) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := u.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	u.merchant = seed.Seed{
		Name: "merchant",
		DB:   u.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := u.merchant.Feed(); err != nil {
		return err
	}

	return u.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   u.State.AuthDomains.Merchant.ID,
	})
}

func (u *updateMerchantBankAccount) iAmLoggedInAsAMerchantUser() error {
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

func (u *updateMerchantBankAccount) iHaveThePermission(perm string) error {
	user, ok := u.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := u.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	_, err := u.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (u *updateMerchantBankAccount) iSendARequestToUpdateTheAccount() error {
	pgxData, ok := u.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	u.apiTest.URL = "/api/v2/merchants/" + tenant + "/accounts/" + u.accountID.String()
	u.apiTest.Method = http.MethodPatch
	u.apiTest.SetHeader("Authorization", "Bearer "+u.acc)
	u.apiTest.SetHeader("Content-Type", "application/json")
	u.apiTest.SendRequest()

	return nil
}

func (u *updateMerchantBankAccount) iAddedANewAccount(arg1 *godog.Table) error {
	var newBank struct {
		Bank          string `json:"bank,omitempty"`
		AccountNumber string `json:"account_number,omitempty"`
	}

	body, err := u.apiTest.ReadRow(arg1, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &newBank); err != nil {
		return err
	}

	ID := uuid.Nil

	for _, b := range u.banks {
		bank, ok := b.Data.(test.PgxSeederTable).Data.(dto.PaymentMethod)
		if !ok {
			return fmt.Errorf("%v is not a valid payment method", b.Data)
		}

		if string(bank.Name) == newBank.Bank {
			ID = bank.ID
		}
	}

	u.accountID = uuid.New()

	pgxData, ok := u.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	u.merchantBank2 = test.PgxSeederTable{
		TableName:      "merchant_bank_accounts",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"bank_id":        ID,
			"account_number": newBank.AccountNumber,
			"id":             u.accountID,
			"merchant_id":    merchant.ID.String(),
		},
	}

	return u.pgxSeeder.Feed(u.merchantBank2)
}

func (u *updateMerchantBankAccount) iWantToUpdateTheAccountDetails(arg1 *godog.Table) error {
	body, err := u.apiTest.ReadRow(arg1, nil, true)
	if err != nil {
		return err
	}

	u.apiTest.Body = body

	return nil
}

func (u *updateMerchantBankAccount) theMerchantAddedABankAccountNumber(arg1 *godog.Table) error {
	var newBank struct {
		Bank           string `json:"bank,omitempty"`
		AccountNumber  string `json:"account_number,omitempty"`
		Status         string `json:"status,omitempty"`
		DefaultAccount string `json:"default_account,omitempty"`
	}

	body, err := u.apiTest.ReadRow(arg1, nil, true)
	if err != nil {
		return err
	}

	if err := json.Unmarshal([]byte(body), &newBank); err != nil {
		return err
	}

	ID := uuid.New()

	for _, b := range u.banks {
		bank, ok := b.Data.(test.PgxSeederTable).Data.(dto.PaymentMethod)
		if !ok {
			return fmt.Errorf("%v is not a valid payment method", b.Data)
		}

		if string(bank.Name) == newBank.Bank {
			ID = bank.ID
		}
	}

	pgxData, ok := u.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	u.accountID = uuid.New()
	u.merchantBank1 = test.PgxSeederTable{
		TableName:      "merchant_bank_accounts",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"bank_id":         ID,
			"account_number":  newBank.AccountNumber,
			"id":              u.accountID,
			"status":          newBank.Status,
			"default_account": newBank.DefaultAccount,
			"merchant_id":     merchant.ID.String(),
		},
	}

	return u.pgxSeeder.Feed(u.merchantBank1)
}

func (u *updateMerchantBankAccount) theOtherAccountsShouldBeInactive() error {
	merchantAccountID, ok := u.merchantBank1.Data.(map[string]interface{})["account_number"].(string)
	if !ok {
		return fmt.Errorf("invalid account_number")
	}

	merchantAccountBankID, ok := u.merchantBank1.Data.(map[string]interface{})["bank_id"].(uuid.UUID)
	if !ok {
		return fmt.Errorf("invalid bank_id")
	}

	account, err := u.PersistDB.CheckMerchantBankAccount(context.Background(), db.CheckMerchantBankAccountParams{
		BankID:        merchantAccountBankID,
		AccountNumber: merchantAccountID,
	})
	if err != nil {
		return err
	}

	return u.apiTest.AssertEqual(account.DefaultAccount, db.StatusBool(constant.StatusBoolNO))
}

func (u *updateMerchantBankAccount) theRequestShouldBeSuccessful() error {
	if err := u.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	return u.apiTest.AssertBodyColumnsMatch()
}

func (u *updateMerchantBankAccount) thereAreMultipleBankOptionsAvailable(arg1 *godog.Table) error {
	b, err := u.apiTest.ReadCell(arg1, "bank", &src.Type{
		Kind:   src.Array,
		Column: "bank",
	})
	if err != nil {
		return err
	}

	banks, ok := b.([]string)
	if !ok {
		return fmt.Errorf("error casting banks detail")
	}

	for _, bank := range banks {
		pm := seed.Seed{
			Name: "payment-methods",
			DB:   u.pgxSeeder,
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

		u.banks = append(u.banks, pm)
	}

	return nil
}

func (u *updateMerchantBankAccount) wantToUpdateItsDefaultAccountStatusWith(status string) error {
	u.apiTest.SetBodyMap(map[string]interface{}{
		"default_account": status,
	})

	return nil
}

func (u *updateMerchantBankAccount) theRequestShouldBeFailWithErrorMessage(message string) error {
	if err := u.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return u.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
}

func (u *updateMerchantBankAccount) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			u.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := u.PersistDB.TruncateTable(ctx, u.Logger, []string{"merchant_bank_accounts"}); err != nil {
			return ctx, err
		}

		err = u.pgxSeeder.Starve(
			test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data:           u.user,
			},
		)
		if err != nil {
			return ctx, err
		}

		err = u.pgxSeeder.Starve(u.merchantBank1)
		if err != nil {
			return ctx, err
		}

		if u.merchantBank2.Data != nil {
			err = u.pgxSeeder.Starve(u.merchantBank2)
			if err != nil {
				return ctx, err
			}
		}

		return ctx, seed.StarveSeeds(append(u.banks, u.merchant))
	})
	ctx.Step(`^A merchant is registered in the system$`, u.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, u.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, u.iHaveThePermission)
	ctx.Step(`^I send a request to update the account$`, u.iSendARequestToUpdateTheAccount)
	ctx.Step(`^I added a new account$`, u.iAddedANewAccount)
	ctx.Step(`^i want to update the account details$`, u.iWantToUpdateTheAccountDetails)
	ctx.Step(`^the merchant added a bank account number$`, u.theMerchantAddedABankAccountNumber)
	ctx.Step(`^the other accounts should be inactive$`, u.theOtherAccountsShouldBeInactive)
	ctx.Step(`^the request should be Successful$`, u.theRequestShouldBeSuccessful)
	ctx.Step(`^there are multiple bank options available$`, u.thereAreMultipleBankOptionsAvailable)
	ctx.Step(`^want to update its default account status with "([^"]*)"$`, u.wantToUpdateItsDefaultAccountStatusWith)
	ctx.Step(`^the request should be fail with error "([^"]*)" message$`, u.theRequestShouldBeFailWithErrorMessage)
}
