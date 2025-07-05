package initiatedtransfer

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
	"time"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type initiateTransferRequest struct {
	test.Instance
	apiTest     src.ApiTest
	dropDb      func() error
	pgxSeeder   seed.DB
	user        map[string]any
	acc         string
	merchant    seed.Seed
	banks       []seed.Seed
	merchantKey seed.Seed
	token       string
}

func TestInitiateTransferRequest(t *testing.T) {
	i := &initiateTransferRequest{user: map[string]any{
		"id":     uuid.NewString(),
		"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
	}}

	i.Instance, i.dropDb = test.Initiate("../../../../")
	i.pgxSeeder = &test.PgxSeeder{
		DB: i.Conn,
	}
	i.apiTest.InitializeServer(i.Server)
	i.apiTest.RunTest(t, "initiate transfer request test", &src.TestOptions{
		Paths: []string{
			"feature/initiate_transfer.feature",
		},
	}, i.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := i.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (i *initiateTransferRequest) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := i.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}

	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}

	m.ID = uuid.New()

	i.merchant = seed.Seed{
		Name: "merchant",
		DB:   i.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := i.merchant.Feed(); err != nil {
		return err
	}

	token, tokenID, err := i.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	i.merchantKey = seed.Seed{
		Name: "merchant_keys",
		DB:   i.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchant_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":             uuid.New(),
				"token_id":       tokenID,
				"webhook_secret": i.Platform.Token.GenerateRandomKey(),
				"merchant_id":    m.ID,
				"status":         constant.StatusActive,
			},
		},
	}

	if err = i.merchantKey.Feed(); err != nil {
		i.Logger.Error(context.Background(),
			"error unable to seed test merchant", zap.Error(err))

		return err
	}

	i.token = token

	return i.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   i.State.AuthDomains.Merchant.ID,
	})
}

func (i *initiateTransferRequest) aNewTransferRequestShouldBeCreated() error {
	return i.apiTest.AssertStatusCode(http.StatusCreated)
}

func (i *initiateTransferRequest) iAmLoggedInAsAMerchantUser() error {
	err := i.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           i.user,
	})
	if err != nil {
		return err
	}

	user, ok := i.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	i.acc, err = sso.GetAccessTokenFor(user, &i.Platform.SSO)

	return err
}

func (i *initiateTransferRequest) iClickOnSubmitTransfer() error {
	i.apiTest.URL = "/api/v2/internal/transfers"
	i.apiTest.Method = http.MethodPost
	i.apiTest.SetHeader("Content-Type", "application/json")
	i.apiTest.SetHeader("Authorization", "Bearer "+i.token)
	i.apiTest.SendRequest()

	return nil
}

func (i *initiateTransferRequest) iSubmitMyTransferRequest() error {
	pgxData, ok := i.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	i.apiTest.URL = "/api/v2/merchants/" + tenant + "/transfers"
	i.apiTest.Method = http.MethodPost
	i.apiTest.SetHeader("Content-Type", "application/json")
	i.apiTest.SetHeader("Authorization", "Bearer "+i.acc)
	i.apiTest.SendRequest()

	return nil
}

func (i *initiateTransferRequest) iHaveThePermission(perm string) error {
	user, ok := i.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	pgxData, ok := i.merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	merchant, ok := pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	tenant := merchant.ID.String()
	_, err := i.AssignRole(user, tenant, "mod", []permission.Permissions{permission.Permissions(perm)})

	return err
}

func (i *initiateTransferRequest) iShouldReceiveMyRequestsDetail() error {
	return i.apiTest.AssertBodyColumnsMatch()
}

func (i *initiateTransferRequest) iWantInitiateATransferRequest(arg1 *godog.Table) error {
	body, err := i.apiTest.ReadRow(arg1, []src.Type{
		{
			Column: "transfer_amount",
			Kind:   src.Number,
		},
	}, true)
	if err != nil {
		return err
	}

	var requestBody dto.CreateTransfer

	err = json.Unmarshal([]byte(body), &requestBody)
	if err != nil {
		return err
	}

	ID := uuid.New()

	for _, b := range i.banks {
		bank, ok := b.Data.(test.PgxSeederTable).Data.(dto.PaymentMethod)
		if !ok {
			return fmt.Errorf("%v is not a valid supported bank", b.Data)
		}

		if string(bank.Name) == requestBody.BankIdentifier {
			ID = bank.ID
		}
	}

	requestBody.BankIdentifier = ID.String()

	bodyByte, err := json.Marshal(&requestBody)
	if err != nil {
		return err
	}

	i.apiTest.Body = string(bodyByte)

	return err
}

func (i *initiateTransferRequest) thereAreMultipleBankOptionsAvailable(arg1 *godog.Table) error {
	b, err := i.apiTest.ReadCell(arg1, "bank", &src.Type{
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
			DB:   i.pgxSeeder,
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

		i.banks = append(i.banks, pm)
	}

	return nil
}

func (i *initiateTransferRequest) theRequestShouldBeFailWithErrorMessage(message string) error {
	if err := i.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return i.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", message)
}

func (i *initiateTransferRequest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, err error) (context.Context, error) {
		if err != nil {
			i.Logger.Error(ctx, "error after scenario", zap.Error(err))
		}

		if err := i.PersistDB.TruncateTable(ctx, i.Logger, []string{"merchant_bank_accounts", "transfers"}); err != nil {
			return ctx, err
		}

		err = i.pgxSeeder.Starve(
			test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data:           i.user,
			},
		)
		if err != nil {
			return ctx, err
		}

		return ctx, seed.StarveSeeds(append(i.banks, i.merchantKey, i.merchant))
	})

	ctx.Step(`^A merchant is registered in the system$`, i.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^A new transfer request should be created$`, i.aNewTransferRequestShouldBeCreated)
	ctx.Step(`^I am logged in as a merchant user$`, i.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I click on submit transfer$`, i.iClickOnSubmitTransfer)
	ctx.Step(`^I have the "([^"]*)" permission$`, i.iHaveThePermission)
	ctx.Step(`^I should receive my requests detail$`, i.iShouldReceiveMyRequestsDetail)
	ctx.Step(`^i want Initiate a transfer request$`, i.iWantInitiateATransferRequest)
	ctx.Step(`^there are multiple bank options available$`, i.thereAreMultipleBankOptionsAvailable)
	ctx.Step(`^I submit my transfer request$`, i.iSubmitMyTransferRequest)
	ctx.Step(`^the request should be fail with error "([^"]*)" message$`, i.theRequestShouldBeFailWithErrorMessage)
}
