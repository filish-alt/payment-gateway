package merchant

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/token"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"github.com/joomcode/errorx"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type merchant struct {
	merchantPersistance storage.Merchant
	paymentMethod       storage.PaymentMethod
	logger              logit.Logger
	acc                 accounting_client.AccountingClient
	tokenKeyconfig      state.TokenKey
	pasetoToken         token.Maker
	accConfig           state.AccountingParams
	opa                 opa.Client
	opaConfig           state.AuthDomains
	accoount            storage.Accounts
}

func InitMerchant(
	merchantPersistance storage.Merchant,
	logger logit.Logger,
	tokenKeyconfig state.TokenKey,
	acc accounting_client.AccountingClient,
	pasetoToken token.Maker,
	accConfig state.AccountingParams,
	paymentMethod storage.PaymentMethod,
	opa opa.Client,
	opaConfig state.AuthDomains,
	account storage.Accounts,
) module.Merchant {
	return &merchant{
		merchantPersistance: merchantPersistance,
		logger:              logger,
		acc:                 acc,
		tokenKeyconfig:      tokenKeyconfig,
		pasetoToken:         pasetoToken,
		accConfig:           accConfig,
		paymentMethod:       paymentMethod,
		opa:                 opa,
		opaConfig:           opaConfig,
		accoount:            account,
	}
}

func (m *merchant) CreateMerchant(ctx context.Context,
	param dto.Merchant) (*dto.Merchant, error) {

	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		m.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	// check if merchant exists by license number
	check, err := m.merchantPersistance.CheckIFExist(ctx, param.LicenseNumber)
	if err != nil {
		return nil, err
	}
	if check {
		err := errors.ErrBadRequest.New("merchant already exist")
		m.logger.Error(ctx,
			"merchant already exist", zap.Error(err))
		return nil, err
	}

	param.PhoneNumber = phonenumber.Parse(param.PhoneNumber, "ET")
	merchant, err := m.merchantPersistance.CreateMerchant(ctx, param)
	if err != nil {
		return nil, err
	}

	//tenant creation via opaClient
	promise.PushJob[any](ctx, m.logger, promise.SetParams(promise.RetryParams{
		InitialInterval: 1 * time.Minute,
	}), promise.Job[any]{
		Name: fmt.Sprintf("create-merchant-tenant-%v", merchant.ID),
		Operation: func(ctx context.Context) (any, error) {
			err = m.opa.CreateTenant(ctx, opa.CreateTenant{
				TenantName: merchant.ID.String(),
				DomainID:   m.opaConfig.Merchant.ID,
			})
			if err != nil {
				err = errors.ErrInternalServerError.Wrap(err, "unable to create merchant tenant")
				m.logger.Error(ctx, "Invalid Input", zap.Error(err))
				return nil, err
			}

			return merchant.ID, nil
		},
		OnSuccess: func(ctx context.Context, _ any) error {
			return nil
		},
	})

	if domain, ok := ctx.Value("x-domain").(string); ok && domain == string(constant.User) {
		promise.PushJob[any](ctx, m.logger, promise.SetParams(promise.RetryParams{
			InitialInterval: 1 * time.Minute,
		}), promise.Job[any]{
			Name: fmt.Sprintf("assign-merchant-admin-%v", merchant.ID),
			Operation: func(ctx context.Context) (any, error) {
				userID, ok := ctx.Value("x-user").(string)
				if userID == "" || !ok {
					err := errors.ErrInvalidUserInput.New("unable to fetch user ID")
					m.logger.Error(ctx, "unable to fetch user ID", zap.Error(err),
						zap.Any("user-id", userID))
					return nil, err
				}

				if err := m.opa.SystemAssignRole(ctx, opa.TenantUsersRole{
					RoleTenant: opa.RoleTenant{
						RoleName:   "admin",
						TenantName: merchant.ID.String(),
					},
					UserID: userID,
				}); err != nil {
					return nil, err
				}
				return userID, nil
			},
			OnSuccess: func(ctx context.Context, _ any) error {
				return nil
			},
		})
	}

	promise.PushJob(ctx, m.logger, promise.SetParams(promise.RetryParams{
		InitialInterval: 1 * time.Minute,
	}), promise.Job[*accounting_client.AccountResponse]{
		Name: fmt.Sprintf("create-merchant-wallet-%v", merchant.ID),
		Operation: func(ctx context.Context) (*accounting_client.AccountResponse, error) {

			return m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID:      m.accConfig.MerchantsAccountParentID,
				AccountHolder: merchant.ID.String(),
				Name:          merchant.Name,
				Balance:       decimal.Zero,
			})
		},
		OnSuccess: func(ctx context.Context, account *accounting_client.AccountResponse) error {
			if _, err := m.merchantPersistance.UpdateMerchant(ctx, dto.Merchant{
				ID:       merchant.ID,
				WalletID: account.Data.ID,
			}); err != nil {
				return err
			}
			return nil
		},
	})
	promise.PushJob(ctx, m.logger, promise.SetParams(promise.RetryParams{
		InitialInterval: 1 * time.Minute,
	}), promise.Job[*dto.CreateAccountsParams]{
		Name: fmt.Sprintf("create-merchant-wallet-%v", merchant.ID),
		Operation: func(ctx context.Context) (*dto.CreateAccountsParams, error) {
			asset, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: "1000", AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_asset", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			liability, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: "2000", AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_liability", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			equity, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: "3000", AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_equity", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			revenue, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: "4000", AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_revenue", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			expense, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: "5000", AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_expense", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			bankAccount, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: asset.Data.ID, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_bank_account", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			bankAccountIn, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: bankAccount.Data.ID, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_bank_account_in", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			bankAccountOut, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: bankAccount.Data.ID, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_bank_account_out", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			receivable, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: asset.Data.ID, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_receivable", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			vat, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: liability.Data.ID, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_vat", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			pgPayable, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: liability.Data.ID, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_pg_payable", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			retained, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: equity.Data.ID, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_retained", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			merchantRevenue, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: revenue.Data.ID, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_merchant_revenue", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			reimbursment, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: expense.Data.ID, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_reimbursment", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			gift, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: expense.Data.ID, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_gift", merchant.Name), Balance: decimal.Zero})
			if err != nil {
				return nil, err
			}
			operation, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID: expense.Data.ID, AccountHolder: merchant.ID.String(),
				Name: fmt.Sprintf("%v_operation", merchant.Name), Balance: decimal.Zero})

			if err != nil {
				return nil, err
			}
			return &dto.CreateAccountsParams{
				MerchantID:              merchant.ID,
				AssetAccountID:          asset.Data.ID,
				LiabilityAccountID:      liability.Data.ID,
				EquityAccountID:         equity.Data.ID,
				RevenueAccountID:        revenue.Data.ID,
				ExpenseAccountID:        expense.Data.ID,
				BankAccounts:            bankAccount.Data.ID,
				BankIn:                  bankAccountIn.Data.ID,
				BankOut:                 bankAccountOut.Data.ID,
				ReceivableAccount:       receivable.Data.ID,
				VatAccount:              vat.Data.ID,
				RetainedEarningsAccount: retained.Data.ID,
				MerchantRevenue:         merchantRevenue.Data.ID,
				ReimbursementAccount:    reimbursment.Data.ID,
				GiftAccount:             gift.Data.ID,
				OperationalCostAccount:  operation.Data.ID,
				PgPayable:               pgPayable.Data.ID,
			}, nil
		},
		OnSuccess: func(ctx context.Context, account *dto.CreateAccountsParams) error {
			if _, err := m.accoount.CreateAccount(ctx, *account); err != nil {
				return err
			}
			return nil
		},
	})

	// generate Merchant key

	secretToken, tokenID, err := m.pasetoToken.CreatePasetoToken(merchant.ID)
	if err != nil {
		return nil, err
	}
	webHookSecret := m.pasetoToken.GenerateRandomKey()
	_, err = m.merchantPersistance.CreateMerchantKey(ctx, dto.CreateMerchantKeyParams{
		TokenID:       tokenID,
		MerchantID:    merchant.ID,
		WebhookSecret: webHookSecret,
	})
	if err != nil {
		return nil, err
	}
	merchant.SecretToken = secretToken
	return merchant, nil
}

func (m *merchant) UpdateMerchantDetails(
	ctx context.Context,
	merchantID string,
	param dto.UpdateMerchantParams) (*dto.Merchant, error) {
	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		m.logger.Error(ctx, "invalid user input", zap.Error(err))
		return nil, err
	}
	ID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
		m.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))
		return nil, err
	}
	return m.merchantPersistance.UpdateMerchant(ctx, dto.Merchant{
		ID:              ID,
		Name:            param.Name,
		Email:           param.Email,
		PhoneNumber:     param.PhoneNumber,
		Address:         param.Address,
		MerchantName:    param.MerchantName,
		LicenseDocument: param.LicenseDocument,
		Logo:            param.Logo,
		Recurring:       constant.StatusBool(param.Recurring),
		ReturnURL:       param.ReturnURL,
		CallbackURL:     param.CallbackURL,
		Detail:          param.Detail,
	})
}
func (m *merchant) GetMerchantByID(ctx context.Context,
	mID1 string) (*dto.Merchant, error) {

	// parse merchant id on param
	merchantID, err := uuid.Parse(mID1)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "unable to parse merchant id to uuid")
		m.logger.Error(ctx, "unable to parse merchant id to uuid", zap.Error(err))
		return nil, err
	}
	return m.merchantPersistance.GetMerchantByID(ctx, merchantID)
}

func (m *merchant) GetListOfMerchants(ctx context.Context,
	param pagewave.PgnFltQueryParams) ([]dto.Merchant, *response.MetaData, error) {

	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "name",
			Type:   pagewave.String,
			DBName: "name",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "status",
		},
		{
			Name:   "email",
			Type:   pagewave.String,
			DBName: "email",
		},
		{
			Name:   "phone_number",
			Type:   pagewave.String,
			DBName: "phone_number",
		},
		{
			Name:   "address",
			Type:   pagewave.String,
			DBName: "address",
		},
		{
			Name:   "merchant_name",
			Type:   pagewave.String,
			DBName: "merchant_name",
		},
		{
			Name:   "license_number",
			Type:   pagewave.String,
			DBName: "license_number",
		},
		{
			Name:   "tin_number",
			Type:   pagewave.String,
			DBName: "tin_number",
		},
		{
			Name:   "secret",
			Type:   pagewave.String,
			DBName: "secret",
		},
		{
			Name: "recurring",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusBoolYes),
				string(constant.StatusBoolNO),
			},
			DBName: "recurring",
		},
		{
			Name:   "detail",
			Type:   pagewave.String,
			DBName: "detail",
		},
		{
			Name:   "return_url",
			Type:   pagewave.String,
			DBName: "return_url",
		},
		{
			Name:   "callback_url",
			Type:   pagewave.String,
			DBName: "callback_url",
		},
		{
			Name:   "wallet_id",
			Type:   pagewave.String,
			DBName: "wallet_id",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "updated_at",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "created_at",
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})

	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		m.logger.Error(ctx, "invalid filed provided for filter param", zap.Error(err))
		return nil, nil, err
	}
	return m.merchantPersistance.GetListOfMerchants(ctx, filter)
}

func (m *merchant) AddMerchantBankAccount(
	ctx context.Context,
	param dto.CreateBankAccount) (*dto.MerchantBankAccount, error) {

	paymentmethods, _, err := m.paymentMethod.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	if err := param.Validate(paymentmethods); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		m.logger.Error(ctx,
			"Invalid Input", zap.Error(err))

		return nil, err
	}

	if account, err := m.merchantPersistance.CheckBankAccount(
		ctx,
		param.BankID,
		param.AccountNumber); err != nil && !errorx.IsOfType(err, errors.ErrNoRecordFound) {
		return nil, err
	} else if account != nil {
		err := errors.ErrBadRequest.New("duplicated bank account")
		m.logger.Error(ctx, "account already exists")
		return nil, err
	}

	merchantID, err := uuid.Parse(ctx.Value("x-tenant").(string))
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
		m.logger.Error(ctx, "invalid merchant id", zap.Any("merchant-id", ctx.Value("x-tenant")), zap.Error(err))
		return nil, err
	}

	return m.merchantPersistance.AddMerchantBankAccount(ctx, merchantID, param)
}

func (m *merchant) UpdateMerchantBankAccount(
	ctx context.Context,
	id string,
	param dto.UpdateMerchantBankAccount) (*dto.MerchantBankAccount, error) {
	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input for update merchant bank account")
		m.logger.Error(ctx, "invalid user input for update merchant bank account", zap.Error(err))
		return nil, err
	}

	merchantID, err := uuid.Parse(ctx.Value("x-tenant").(string))
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "unable to parse merchant id to uuid")
		m.logger.Error(ctx, "unable to parse merchant id to uuid", zap.Error(err))
		return nil, err
	}

	aID, err := uuid.Parse(id)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid account id")
		m.logger.Error(ctx, "unable to parse account id to uuid", zap.Error(err))
		return nil, err
	}

	return m.merchantPersistance.UpdateMerchantBankAccount(ctx, param, aID, merchantID)
}
