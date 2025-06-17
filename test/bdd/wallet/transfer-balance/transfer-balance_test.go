package transferbalance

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
	"strconv"
	"testing"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src"
	"dev.azure.com/2f-capital/go-packages/wetest.git/src/seed"
	"github.com/cucumber/godog"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type transferBalanceTest struct {
	test.Instance
	apiTest            src.ApiTest
	dropDb             func() error
	pgxSeeder          seed.DB
	user               map[string]any
	acc                string
	sourceMerchant     dto.Merchant
	partnerMerchant    dto.Merchant
	partnership        dto.PartnerMerchant
	paymentIntent      dto.CreatePaymentIntent
	sourceMainWallet   db.Wallet
	sourceMerchantKey  seed.Seed
	partnerMerchantKey seed.Seed
	token              string
	response           dto.WalletTransfer
	customer           dto.Customer
	currency           dto.Currency
}

func TestTransferBalance(t *testing.T) {
	g := &transferBalanceTest{
		user: map[string]any{
			"id":     uuid.NewString(),
			"sso_id": "cef6dd6d-9a45-4f76-b43c-db73561e6a14",
		},
	}

	g.Instance, g.dropDb = test.Initiate("../../../../")
	g.pgxSeeder = &test.PgxSeeder{
		DB: g.Conn,
	}
	g.apiTest.InitializeServer(g.Server)
	g.apiTest.RunTest(t, "transfer balance test", &src.TestOptions{
		Paths: []string{
			"feature/transfer-balance.feature",
		},
	}, g.InitializeScenario, func(context *godog.TestSuiteContext) {
		context.AfterSuite(func() {
			if err := g.dropDb(); err != nil {
				t.Error(err)
			}
		})
	})
}

func (g *transferBalanceTest) aMerchantIsRegisteredInTheSystem(req *godog.Table) error {
	body, err := g.apiTest.ReadRow(req, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}
	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}
	m.ID = uuid.New()

	merchant := seed.Seed{
		Name: "merchant",
		DB:   g.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := merchant.Feed(); err != nil {
		return err
	}

	pgxData, ok := merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	g.sourceMerchant, ok = pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid merchant data")
	}

	// Create main wallet for source merchant
	merchantAccount, err := g.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      g.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: m.ID.String(),
			Name:          g.sourceMerchant.Name,
			Balance:       decimal.NewFromFloat(10000.00),
		})
	if err != nil {
		return err
	}

	g.sourceMainWallet, err = g.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    merchantAccount.Data.ID,
		MerchantID:  m.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Main Wallet",
		Description: sql.StringOrNull("Main wallet"),
	})
	if err != nil {
		return err
	}

	token, tokenID, err := g.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	g.sourceMerchantKey = seed.Seed{
		Name: "source_merchant_keys",
		DB:   g.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchant_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":             uuid.New(),
				"token_id":       tokenID,
				"webhook_secret": g.Platform.Token.GenerateRandomKey(),
				"merchant_id":    m.ID,
				"status":         constant.StatusActive,
			},
		},
	}

	if err = g.sourceMerchantKey.Feed(); err != nil {
		g.Logger.Error(context.Background(),
			"error unable to seed test source merchant", zap.Error(err))
		return err
	}

	//seed test currency data
	g.customer = dto.Customer{
		ID:          uuid.New(),
		MerchantID:  g.sourceMerchant.ID,
		FullName:    "abebe kebede",
		PhoneNumber: "0999999999",
		Email:       "abebe@gmail.com",
		Status:      constant.StatusActive,
	}
	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "customers",
		PrimaryKeyName: "id",
		Data:           &g.customer,
	})

	if err != nil {
		return err
	}

	//test currency data
	g.currency = dto.Currency{
		ID:     uuid.New(),
		Name:   "ETB",
		Code:   "ETB",
		Status: constant.StatusActive,
	}
	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "currencies",
		PrimaryKeyName: "id",
		Data:           g.currency,
	})
	if err != nil {
		return err
	}

	g.token = token

	return g.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   g.State.AuthDomains.Merchant.ID,
	})
}

func (g *transferBalanceTest) aPartnerMerchantIsRegisteredInTheSystem(req *godog.Table) error {
	body, err := g.apiTest.ReadRow(req, nil, true)
	if err != nil {
		return err
	}

	m := dto.Merchant{}
	err = json.Unmarshal([]byte(body), &m)
	if err != nil {
		return err
	}
	m.ID = uuid.New()

	merchant := seed.Seed{
		Name: "partner_merchant",
		DB:   g.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchants",
			PrimaryKeyName: "id",
			Data:           m,
		},
	}

	if err := merchant.Feed(); err != nil {
		return err
	}

	pgxData, ok := merchant.Data.(test.PgxSeederTable)
	if !ok {
		return fmt.Errorf("invalid partner merchant data")
	}

	g.partnerMerchant, ok = pgxData.Data.(dto.Merchant)
	if !ok {
		return fmt.Errorf("invalid partner merchant data")
	}

	// Create main wallet for partner merchant
	partnerAccount, err := g.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      g.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: m.ID.String(),
			Name:          g.partnerMerchant.Name,
			Balance:       decimal.NewFromFloat(5000.00),
		})
	if err != nil {
		return err
	}

	if _, err := g.PersistDB.Queries.CreateWallet(context.Background(), db.CreateWalletParams{
		WalletID:    partnerAccount.Data.ID,
		MerchantID:  m.ID,
		Type:        db.WalletTypeMAIN,
		Name:        "Partner Main Wallet",
		Description: sql.StringOrNull("Partner main wallet"),
	}); err != nil {
		return err
	}

	_, tokenID, err := g.Platform.Token.CreatePasetoToken(m.ID, uuid.New(), time.Hour*24)
	if err != nil {
		return err
	}

	g.partnerMerchantKey = seed.Seed{
		Name: "partner_merchant_keys",
		DB:   g.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "merchant_keys",
			PrimaryKeyName: "id",
			Data: map[string]any{
				"id":             uuid.New(),
				"token_id":       tokenID,
				"webhook_secret": g.Platform.Token.GenerateRandomKey(),
				"merchant_id":    m.ID,
				"status":         constant.StatusActive,
			},
		},
	}

	if err = g.partnerMerchantKey.Feed(); err != nil {
		g.Logger.Error(context.Background(),
			"error unable to seed test partner merchant", zap.Error(err))
		return err
	}

	return g.Platform.Opa.CreateTenant(context.Background(), opa.CreateTenant{
		TenantName: m.ID.String(),
		DomainID:   g.State.AuthDomains.Merchant.ID,
	})
}

func (g *transferBalanceTest) anApprovedPartnershipExistsBetweenTheMerchants(partnershipDetails *godog.Table) error {
	body, err := g.apiTest.ReadRow(partnershipDetails, nil, true)
	if err != nil {
		return err
	}

	partnership := dto.PartnerMerchant{}
	err = json.Unmarshal([]byte(body), &partnership)
	if err != nil {
		return err
	}

	partnership.ID = uuid.New()
	partnership.PartnerID = g.partnerMerchant.ID
	partnership.ParentID = g.sourceMerchant.ID
	partnership.Status = constant.StatusActive
	partnership.IsApproved = constant.StatusBoolYes
	partnership.PaymentDelayInterval = "24h"
	partnership.CreatedAt = time.Now()
	partnership.UpdatedAt = time.Now()

	err = g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "partner_merchants",
		PrimaryKeyName: "id",
		Data:           partnership,
	})
	if err != nil {
		return err
	}

	g.partnership = partnership
	return nil
}

func (g *transferBalanceTest) aPaymentIntentIsCompletedForTheSourceMerchant(paymentDetails *godog.Table) error {
	body, err := g.apiTest.ReadRow(paymentDetails, nil, true)
	if err != nil {
		return err
	}

	payment := dto.CreatePaymentIntent{}
	err = json.Unmarshal([]byte(body), &payment)
	if err != nil {
		return err
	}

	payment.ID = uuid.New()
	payment.MerchantID = g.sourceMerchant.ID
	payment.CustomerID = g.customer.ID
	payment.CurrencyID = g.currency.ID
	payment.Status = constant.StatusSucceeded
	payment.PaymentType = constant.PaymentTypeOneTime
	payment.ThirdPartyPaymentID = uuid.NewString()
	payment.Description = "Test payment"
	payment.CallBackURL = "https://example.com/callback"
	payment.ReturnURL = "https://example.com/return"
	payment.SplitBill = constant.StatusBoolNO
	payment.MerchantID = g.sourceMerchant.ID
	payment.WalletID = g.sourceMainWallet.ID

	paymentSeed := seed.Seed{
		Name: "payment_intent",
		DB:   g.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                     payment.ID,
				"amount":                 payment.Amount,
				"currency_id":            payment.CurrencyID,
				"customer_id":            payment.CustomerID,
				"merchant_id":            payment.MerchantID,
				"status":                 payment.Status,
				"bill_ref_no":            payment.BillRefNO,
				"description":            payment.Description,
				"return_url":             payment.CallBackURL,
				"callback_url":           payment.ReturnURL,
				"payment_type":           payment.PaymentType,
				"third_party_payment_id": payment.ThirdPartyPaymentID,
				"wallet_id":              payment.WalletID,
			},
		},
	}
	if err := paymentSeed.Feed(); err != nil {
		return err
	}

	g.paymentIntent = payment
	return nil
}

func (g *transferBalanceTest) iAmLoggedInAsTheSourceMerchantWithPermissions(perm string) error {
	err := g.pgxSeeder.Feed(test.PgxSeederTable{
		TableName:      "users",
		PrimaryKeyName: "id",
		Data:           g.user,
	})
	if err != nil {
		return err
	}
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	g.acc, err = sso.GetAccessTokenFor(user, &g.Platform.SSO)
	if err != nil {
		return err
	}

	return g.iHaveTheTransferBalancePermission(perm)
}

func (g *transferBalanceTest) iHaveTheTransferBalancePermission(perm string) error {
	user, ok := g.user["sso_id"].(string)
	if !ok {
		return fmt.Errorf("invalid user id")
	}

	tenant := g.sourceMerchant.ID.String()
	_, err := g.AssignRole(user, tenant, "transfer_role", []permission.Permissions{permission.Permissions(perm)})
	return err
}

func (g *transferBalanceTest) iWantToTransferBalanceToThePartnerMerchant() error {
	// No action needed - just context setup
	return nil
}

func (g *transferBalanceTest) iProvideTheTransferDetailsForFlatAmount(details *godog.Table) error {
	body, err := g.apiTest.ReadRow(details, nil, true)
	if err != nil {
		return err
	}

	// Add payment_intent_id if not provided
	var transferData map[string]interface{}
	if err := json.Unmarshal([]byte(body), &transferData); err != nil {
		return err
	}

	transferData["payment_intent_id"] = g.paymentIntent.ID.String()
	transferData["to_merchant_id"] = g.partnerMerchant.ID.String()

	updatedBody, err := json.Marshal(transferData)
	if err != nil {
		return err
	}

	g.apiTest.Body = string(updatedBody)
	return nil
}

func (g *transferBalanceTest) iProvideTheTransferDetailsForPercentageAmount(details *godog.Table) error {
	return g.iProvideTheTransferDetailsForFlatAmount(details)
}

func (g *transferBalanceTest) iProvideMinimalTransferDetailsUsingPartnershipDefaults(details *godog.Table) error {
	body, err := g.apiTest.ReadRowToMapString(details)
	if err != nil {
		return err
	}

	body["to_merchant_id"] = g.partnerMerchant.ID.String()
	body["payment_intent_id"] = g.paymentIntent.ID.String()

	updatedBody, err := json.Marshal(body)
	if err != nil {
		return err
	}

	g.apiTest.Body = string(updatedBody)
	return nil
}

func (g *transferBalanceTest) iProvideTheTransferDetailsToSameMerchant(details *godog.Table) error {
	body, err := g.apiTest.ReadRow(details, nil, true)
	if err != nil {
		return err
	}

	// Add payment_intent_id if not provided
	var transferData map[string]interface{}
	if err := json.Unmarshal([]byte(body), &transferData); err != nil {
		return err
	}

	transferData["payment_intent_id"] = g.paymentIntent.ID.String()
	transferData["to_merchant_id"] = g.sourceMerchant.ID.String()

	updatedBody, err := json.Marshal(transferData)
	if err != nil {
		return err
	}

	g.apiTest.Body = string(updatedBody)
	return nil
}

func (g *transferBalanceTest) iProvideTheTransferDetailsWithInvalidPercentage(details *godog.Table) error {
	return g.iProvideTheTransferDetailsForFlatAmount(details)
}

func (g *transferBalanceTest) iProvideInvalidTransferDetails(details *godog.Table) error {
	return g.iProvideTheTransferDetailsForFlatAmount(details)
}

func (g *transferBalanceTest) iSubmitTheBalanceTransferRequest() error {
	g.apiTest.Method = http.MethodPost
	g.apiTest.URL = "/v2/merchants/" + g.sourceMerchant.ID.String() + "/wallets/transfer"
	g.apiTest.SetHeader("Content-Type", "application/json")
	g.apiTest.SetHeader("Authorization", "Bearer "+g.acc)
	g.apiTest.SendRequest()
	return nil
}

func (g *transferBalanceTest) theTransferShouldBeCreatedSuccessfully() error {
	if err := g.apiTest.AssertStatusCode(http.StatusOK); err != nil {
		return err
	}

	if err := g.apiTest.UnmarshalResponseBodyPath("data", &g.response); err != nil {
		return err
	}

	return nil
}

func (g *transferBalanceTest) theResponseShouldContainTransferDetails(
	details *godog.Table) error {
	expectedValues, err := g.apiTest.ReadRowsToMapString(details)
	if err != nil {
		return err
	}

	for _, row := range expectedValues {
		field := row["field"]
		expectedValue := row["expected_value"]
		switch field {
		case "status":
			if g.response.Status != constant.Status(expectedValue) {
				return fmt.Errorf("expected transfer status %s, got %s", expectedValue, g.response.Status)
			}
		case "amount_type":
			if g.response.AmountType != constant.AmountType(expectedValue) {
				return fmt.Errorf("expected amount type %s, got %s", expectedValue, g.response.AmountType)
			}
		case "actual_transfer_amount":
			expectedAmount, err := decimal.NewFromString(expectedValue)
			if err != nil {
				return err
			}
			if !g.response.ActualTransferAmount.Equal(expectedAmount) {
				return fmt.Errorf("expected actual transfer amount %s, got %s",
					expectedValue, g.response.ActualTransferAmount.String())
			}
		}
	}

	return nil
}

func (g *transferBalanceTest) thePartnershipDefaultsShouldBeApplied() error {
	// Verify that the partnership defaults were used
	if g.response.Amount.Equal(g.partnership.Amount) {
		return nil
	}
	return fmt.Errorf("partnership defaults were not applied")
}

func (g *transferBalanceTest) theSourceMerchantHasInsufficientBalance(balanceTable *godog.Table) error {
	balanceStr, err := g.apiTest.ReadCell(balanceTable, "balance", &src.Type{
		Kind:   src.String,
		Column: "balance",
	})
	if err != nil {
		return err
	}

	balance, ok := balanceStr.(string)
	if !ok {
		return fmt.Errorf("failed to cast balance")
	}
	balanceFloat, err := strconv.ParseFloat(balance, 64)
	if err != nil {
		return err
	}

	// Create main wallet for source merchant
	merchantAccount, err := g.Platform.Acc.CreateAccount(
		context.Background(), accounting_client.CreateAccountRequest{
			ParentID:      g.State.AccountingParams.MerchantsAccountParentID,
			AccountHolder: g.sourceMerchant.ID.String(),
			Name:          g.sourceMerchant.Name,
			Balance:       decimal.NewFromFloat(balanceFloat),
		})
	if err != nil {
		return err
	}

	_, err = g.Conn.Query(context.Background(),
		"update wallets set wallet_id=$1 where merchant_id=$2",
		merchantAccount.Data.ID, g.sourceMerchant.ID)
	if err != nil {
		return err
	}

	return err
}

func (g *transferBalanceTest) thePartnershipIsNotApproved() error {
	// Update partnership to not approved
	g.partnership.IsApproved = constant.StatusBoolNO
	err := g.PersistDB.UpdateIsApproved(context.Background(), db.UpdateIsApprovedParams{
		ID:         g.partnership.ID,
		IsApproved: db.StatusBoolNO,
	})
	return err
}

func (g *transferBalanceTest) aPaymentIntentExistsButIsNotCompleted(paymentDetails *godog.Table) error {
	body, err := g.apiTest.ReadRow(paymentDetails, nil, true)
	if err != nil {
		return err
	}

	payment := dto.CreatePaymentIntent{}
	err = json.Unmarshal([]byte(body), &payment)
	if err != nil {
		return err
	}

	payment.ID = uuid.New()
	payment.MerchantID = g.sourceMerchant.ID
	payment.CustomerID = g.customer.ID
	payment.CurrencyID = g.currency.ID
	payment.Status = constant.StatusPending
	payment.PaymentType = constant.PaymentTypeOneTime
	payment.ThirdPartyPaymentID = uuid.NewString()
	payment.Description = "Test pending payment"
	payment.CallBackURL = "https://example.com/callback"
	payment.ReturnURL = "https://example.com/return"
	payment.SplitBill = constant.StatusBoolNO
	payment.WalletID = g.sourceMainWallet.ID

	paymentSeed := seed.Seed{
		Name: "pending_payment_intent",
		DB:   g.pgxSeeder,
		Data: test.PgxSeederTable{
			TableName:      "payment_intents",
			PrimaryKeyName: "id",
			Data: map[string]interface{}{
				"id":                     payment.ID,
				"amount":                 payment.Amount,
				"currency_id":            payment.CurrencyID,
				"customer_id":            payment.CustomerID,
				"merchant_id":            payment.MerchantID,
				"status":                 payment.Status,
				"bill_ref_no":            payment.BillRefNO,
				"description":            payment.Description,
				"return_url":             payment.CallBackURL,
				"callback_url":           payment.ReturnURL,
				"payment_type":           payment.PaymentType,
				"third_party_payment_id": payment.ThirdPartyPaymentID,
				"wallet_id":              payment.WalletID,
			},
		},
	}

	if err := paymentSeed.Feed(); err != nil {
		return err
	}

	g.paymentIntent = payment
	return nil
}

func (g *transferBalanceTest) theRequestShouldFailWithError(errorMsg string) error {
	if err := g.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return g.apiTest.AssertStringValueOnPathInResponse("error.message", errorMsg)
}

func (g *transferBalanceTest) theRequestShouldFailWithFieldError(errorMsg string) error {
	if err := g.apiTest.AssertStatusCode(http.StatusBadRequest); err != nil {
		return err
	}

	return g.apiTest.AssertStringValueOnPathInResponse("error.field_error.0.description", errorMsg)
}

func (g *transferBalanceTest) InitializeScenario(ctx *godog.ScenarioContext) {
	ctx.After(func(ctx context.Context, _ *godog.Scenario, _ error) (context.Context, error) {
		// if err != nil {
		// 	g.Logger.Error(ctx, "error after scenario", zap.Error(err))
		// }

		if err := g.PersistDB.TruncateTable(ctx, g.Logger, []string{
			"wallet_transfers",
			"payment_intents",
			"partner_merchants",
			"merchants",
			"wallets",
			"merchant_keys",
		}); err != nil {
			return ctx, err
		}

		err := g.pgxSeeder.Starve(
			test.PgxSeederTable{
				TableName:      "users",
				PrimaryKeyName: "id",
				Data:           g.user,
			},
		)
		if err != nil {
			return ctx, err
		}

		if err := seed.StarveSeeds([]seed.Seed{g.sourceMerchantKey, g.partnerMerchantKey}); err != nil {
			return ctx, err
		}

		return ctx, nil
	})

	// Background steps
	ctx.Step(`^A merchant is registered in the system$`, g.aMerchantIsRegisteredInTheSystem)
	ctx.Step(`^A partner merchant is registered in the system$`, g.aPartnerMerchantIsRegisteredInTheSystem)
	ctx.Step(`^an approved partnership exists between the merchants$`, g.anApprovedPartnershipExistsBetweenTheMerchants)
	ctx.Step(`^a payment intent is completed for the source merchant$`, g.aPaymentIntentIsCompletedForTheSourceMerchant)
	ctx.Step(`^I am logged in as the source merchant with "([^"]*)" permissions$`,
		g.iAmLoggedInAsTheSourceMerchantWithPermissions)

	// Given steps
	ctx.Step(`^I want to transfer balance to the partner merchant$`, g.iWantToTransferBalanceToThePartnerMerchant)
	ctx.Step(`^the source merchant has insufficient balance$`, g.theSourceMerchantHasInsufficientBalance)
	ctx.Step(`^the partnership is not approved$`, g.thePartnershipIsNotApproved)
	ctx.Step(`^a payment intent exists but is not completed$`, g.aPaymentIntentExistsButIsNotCompleted)

	// When steps
	ctx.Step(`^I provide the transfer details for flat amount$`, g.iProvideTheTransferDetailsForFlatAmount)
	ctx.Step(`^I provide the transfer details for percentage amount$`, g.iProvideTheTransferDetailsForPercentageAmount)
	ctx.Step(`^I provide minimal transfer details using partnership defaults$`,
		g.iProvideMinimalTransferDetailsUsingPartnershipDefaults)
	ctx.Step(`^I provide the transfer details to same merchant$`, g.iProvideTheTransferDetailsToSameMerchant)
	ctx.Step(`^I provide the transfer details with invalid percentage$`, g.iProvideTheTransferDetailsWithInvalidPercentage)
	ctx.Step(`^I provide invalid transfer details$`, g.iProvideInvalidTransferDetails)
	ctx.Step(`^I submit the balance transfer request$`, g.iSubmitTheBalanceTransferRequest)

	// Then steps
	ctx.Step(`^the transfer should be created successfully$`, g.theTransferShouldBeCreatedSuccessfully)
	ctx.Step(`^the response should contain transfer details$`, g.theResponseShouldContainTransferDetails)
	ctx.Step(`^the partnership defaults should be applied$`, g.thePartnershipDefaultsShouldBeApplied)
	ctx.Step(`^the request should fail with "([^"]*)" error$`, g.theRequestShouldFailWithError)
	ctx.Step(`^the request should fail with field "([^"]*)" error$`, g.theRequestShouldFailWithFieldError)
}
