package createpaymentprovider

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/internal/constant/state"
	"paymentgateway/mock/platform/sso"
	"paymentgateway/test"
	"testing"

	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
)

type addpaymentProviderConfig struct {
	test.Instance
	apiTest       src.ApiTest
	dropDb        func() error
	pgxSeeder     seed.DB
	user          map[string]any
	acc           string
	merchant      dto.Merchant
	paymentMethod dto.PaymentMethod
	bankDetail    map[string]interface{}
}

func TestAddpaymentProvider(t *testing.T) {
	a := &addpaymentProviderConfig{user: map[string]any{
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
	a.apiTest.RunTest(t, "add payment provider test", &src.TestOptions{
		Paths: []string{
			"feature/paymentprovider.feature",
		},
	}, a.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := a.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}
func (a *addpaymentProviderConfig) aMerchantIsRegisteredInTheSystem(merchant *godog.Table) error {
	body, err := a.apiTest.ReadRow(merchant, nil, true)
	if err != nil {
		return err
	}

	err = json.Unmarshal([]byte(body), &a.merchant)
	if err != nil {
		return err
	}

	a.merchant.ID = uuid.New()

	err = a.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "merchants",
		PrimaryKeyName: "id",
		Data:           a.merchant,
	})
	if err != nil {
		return err
	}

	_, err = a.PersistDB.CreateAccounts(context.Background(), db.CreateAccountsParams{
		MerchantID:              a.merchant.ID,
		AssetAccountID:          "10001",
		LiabilityAccountID:      "20001",
		EquityAccountID:         "30001",
		RevenueAccountID:        "40001",
		ExpenseAccountID:        "50001",
		BankAccounts:            "10000023256",
		BankIn:                  "10000456477",
		BankOut:                 "10000w2345678",
		ReceivableAccount:       "100000647889",
		VatAccount:              "2000000145657",
		RetainedEarningsAccount: "4000036478",
		MerchantRevenue:         "400002354676",
		ReimbursementAccount:    "500000243545",
		GiftAccount:             "500002345678",
		OperationalCostAccount:  "500003245678",
		PgPayable:               "204567895678",
	})
	if err != nil {
		return err
	}

	if err := a.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: a.merchant.ID.String(),
		DomainID:   a.State.AuthDomains.Merchant.ID,
	}); err != nil {
		return err
	}
	//test currency data
	a.paymentMethod = dto.PaymentMethod{
		ID:    uuid.New(),
		Label: "telebirrWallet",
		Name:  constant.Telebirr,
		Logo:  "tele",
		// Status: dto.StatusBoolYES,
	}

	err = a.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "payment_methods",
		PrimaryKeyName: "id",
		Data: map[string]interface{}{
			"id":    a.paymentMethod.ID,
			"label": a.paymentMethod.Label,
			"name":  a.paymentMethod.Name,
			"logo":  a.paymentMethod.Logo,
		},
	})
	if err != nil {
		return err
	}

	return nil
}

func (a *addpaymentProviderConfig) iAmLoggedInAsAMerchantUser() error {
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

func (a *addpaymentProviderConfig) iHaveThePermission(perm string) error {
	user, ok := a.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	_, err := a.AssignRole(user, a.merchant.ID.String(), "mod",
		[]permission.Permissions{permission.Permissions(perm)})

	return err
}

func (a *addpaymentProviderConfig) iSendARequestToAddPrivateTelebirrConfiguration() error {
	priv, err := generateRSAKeyPair(1024)
	if err != nil {
		return err
	}
	//nolint: all
	key := "-----BEGIN PUBLIC KEY-----\nMIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEArpyZb3gVPXE+5Uj42HhW\neakfL6v6hw7IWkhx6fqp/dWEGGk2pHLRugPiU6uhqPIxbbQXQaBbYO0aoqrNUAqQ\nt42kulsA75grdlFC9Cqb58uEKy+gTCER3FnVa/ZGCucEBKl+9gJvRKFqwLVMDKeX\n4mFqhGDlnPAZYeBQR0nn/r5z19E4udFnrHhhwaF/XOsb16kfZalS9mx6C/fuKG38\nXy6pb8QaGR5b9rbQ59bUvUp/n+wrInhwWGfbcbJvGPiXicA++oE6dHuK8tovTRVx\npo2EU+2Vaps9sP9MA1mB+OgAagitOIlyocBhynK/MD0d8mKHIr5jbWf2jdhYWg0/\ndQIDAQAB\n-----END PUBLIC KEY-----"
	_ = &priv.PublicKey
	providerConfig := state.TLConfig{
		RecurringCut: 4,
		Caller: state.Caller{
			CallerType:   4,
			ThirdPartyID: uuid.NewString(),
			Password:     uuid.NewString(),
		},
		SPInitiator: state.SPInitiator{
			IdentifierType:     4,
			Identifier:         "code123",
			SecurityCredential: uuid.NewString(),
		},
		OpInitiator: state.OpInitiator{
			IdentifierType:     4,
			Identifier:         "code123",
			SecurityCredential: uuid.NewString(),
			ShortCode:          "1234",
		},
		Payee: state.Payee{
			PayeeName:       "SewasewMultimedia",
			IdentifierType:  4,
			IdentifierValue: "123456",
		},
		DDMUrl: state.DDMUrl{
			InitTransResultURL: "https//:init",
			QueryResultURL:     "https//:init",
			CancelResultURL:    "https//:init",
			CreateResultURL:    "https//:init",
			B2CResultURL:       "https//:init",
			DDMURL:             "https//:init",
			DDMHost:            "https//:init",
		},
		B2CRequestTemplate: state.B2CRequestTemplate{
			Password:           uuid.NewString(),
			IdentifierType:     4,
			Identifier:         uuid.NewString(),
			SecurityCredential: uuid.NewString(),
			ShortCode:          uuid.NewString(),
		},
		C2BWebCheckOut: state.C2BWebCheckOut{
			BaseURL:        "localhost:8000/v1/telebirr",
			FabricAppID:    "123456",
			AppSecret:      "123456",
			MerchantAppID:  "123456",
			MerchantCode:   "123456",
			WebBaseURL:     "localhost:8000/v1/telebirr",
			PrivateKey:     key,
			TradeType:      "123456",
			TimeoutExpress: "123456",
			NotifyURL:      "localhost:8000/v1/telebirr",
		},
		USSD: state.USSD{
			ThirdPartyID:       "ride",
			Password:           "testPassword",
			Initiator:          "Ride",
			SecurityCredential: "testSecurityCredential",
			ShortCode:          "44444",
			ResultURL:          "http://localhost:8000/v2/telebirr/ussd/payment/callback",
			ServiceCode:        "BuyGoodsForCustomer",
			BaseURL:            "http://localhost:30001/payment/services/APIRequestMgrService",
			KeyOwner:           "SP",
			CallerType:         "2",
		},
	}

	body, err := json.Marshal(providerConfig)
	if err != nil {
		return err
	}

	a.apiTest.Body = string(body)
	a.apiTest.URL = fmt.Sprintf("/api/v2/merchants/%v/payment_methods/%v/config",
		a.merchant.ID.String(), a.paymentMethod.ID)
	a.apiTest.Method = http.MethodPost
	a.apiTest.SetHeader("Authorization", "Bearer "+a.acc)
	a.apiTest.SetHeader("Content-Type", "application/json")
	a.apiTest.SendRequest()

	return nil
}

func (a *addpaymentProviderConfig) theRequestShouldBeSuccessful() error {
	if err := a.apiTest.AssertStatusCode(http.StatusCreated); err != nil {
		return err
	}

	return a.apiTest.AssertBodyColumnsMatch()
}

func (a *addpaymentProviderConfig) thereAreMultipleBankOptionsAvailable(_ *godog.Table) error {
	return nil
}

func (a *addpaymentProviderConfig) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.Step(`^A merchant is registered in the system$`, a.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^I am logged in as a merchant user$`, a.iAmLoggedInAsAMerchantUser)
	ctx.Step(`^I have the "([^"]*)" permission$`, a.iHaveThePermission)
	ctx.Step(`^I send a request to add private Telebirr configuration$`, a.iSendARequestToAddPrivateTelebirrConfiguration)
	ctx.Step(`^the request should be Successful$`, a.theRequestShouldBeSuccessful)
	ctx.Step(`^there are multiple bank options available$`, a.thereAreMultipleBankOptionsAvailable)
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		err := a.PersistDB.TruncateTable(context.Background(), a.Logger,
			[]string{"merchants", "payment_methods", "payment_provider_configs"})
		if err != nil {
			a.Logger.Error(ctx, "error while truncating tables")
			return ctx, err
		}

		return ctx, nil
	})
}
func generateRSAKeyPair(bits int) (*rsa.PrivateKey, error) {
	privateKey, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return nil, err
	}

	return privateKey, nil
}
