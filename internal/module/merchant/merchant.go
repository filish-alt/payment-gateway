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
	"paymentgateway/platform"
	"paymentgateway/platform/token"
	"strings"
	"sync"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/dongri/phonenumber"
	"github.com/google/uuid"
	"github.com/gosimple/slug"
	"github.com/joomcode/errorx"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type merchant struct {
	merchantPersistence    storage.Merchant
	paymentMethod          storage.PaymentMethod
	logger                 logit.Logger
	acc                    accounting_client.AccountingClient
	tokenKeyconfig         state.TokenKey
	pasetoToken            token.Maker
	accConfig              state.AccountingParams
	opa                    opa.Client
	opaConfig              state.AuthDomains
	account                storage.Accounts
	wallet                 storage.Wallet
	sms                    platform.SMS
	partnerMerchantConfigs state.PartnerMerchantConfigs
}

func InitMerchant(
	merchantPersistence storage.Merchant,
	logger logit.Logger,
	tokenKeyconfig state.TokenKey,
	acc accounting_client.AccountingClient,
	pasetoToken token.Maker,
	accConfig state.AccountingParams,
	paymentMethod storage.PaymentMethod,
	opa opa.Client,
	opaConfig state.AuthDomains,
	account storage.Accounts,
	wallet storage.Wallet,
	sms platform.SMS,
	partnerMerchantConfigs state.PartnerMerchantConfigs,
) module.Merchant {
	return &merchant{
		merchantPersistence:    merchantPersistence,
		logger:                 logger,
		acc:                    acc,
		tokenKeyconfig:         tokenKeyconfig,
		pasetoToken:            pasetoToken,
		accConfig:              accConfig,
		paymentMethod:          paymentMethod,
		opa:                    opa,
		opaConfig:              opaConfig,
		account:                account,
		wallet:                 wallet,
		sms:                    sms,
		partnerMerchantConfigs: partnerMerchantConfigs,
	}
}

type AccountRequest struct {
	ParentID      string
	AccountHolder string
	Name          string
	ChildAccounts map[string]AccountRequest
}

func (m *merchant) CreateMerchant(ctx context.Context,
	param dto.Merchant, domain constant.Domain) (*dto.Merchant, error) {
	pm, _, err := m.paymentMethod.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		return nil, err
	}

	if err := param.Validate(pm); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		m.logger.Error(ctx,
			"Invalid Input", zap.Error(err))

		return nil, err
	}

	// check if merchant exists by license number
	exists, err := m.merchantPersistence.CheckIFExist(ctx,
		dto.CheckMerchantByTINOrLicenseExists{
			TINNumber:     param.TINNumber,
			LicenseNumber: param.LicenseDocument,
		})
	if err != nil {
		return nil, err
	}

	if exists {
		err := errors.ErrBadRequest.New("merchant already exist")
		m.logger.Error(ctx,
			"merchant already exist", zap.Error(err))

		return nil, err
	}

	param.PhoneNumber = phonenumber.Parse(param.PhoneNumber, "ET")

	slug.MaxLength = 4
	slug.AppendTimestamp = true
	param.MerchantCode = strings.ToUpper(slug.MakeLang(param.MerchantName, "en"))

	merchant, err := m.merchantPersistence.CreateMerchant(ctx, param)
	if err != nil {
		return nil, err
	}

	//tenant creation via opaClient
	promise.PushJob(ctx, m.logger, promise.SetParams(promise.RetryParams{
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
		OnSuccess: func(_ context.Context, _ any) error {
			return nil
		},
	})

	if domain == constant.User {
		userID, ok := ctx.Value("x-user-id").(string)
		if userID == "" || !ok {
			err := errors.ErrInvalidUserInput.New("unable to fetch user ID")
			m.logger.Error(ctx, "unable to fetch user ID", zap.Error(err),
				zap.Any("user-id", userID))

			return nil, err
		}

		promise.PushJob(ctx, m.logger, promise.SetParams(promise.RetryParams{
			InitialInterval: 1 * time.Minute,
		}), promise.Job[any]{
			Name: fmt.Sprintf("assign-merchant-admin-%v", merchant.ID),
			Operation: func(ctx context.Context) (any, error) {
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
			OnSuccess: func(_ context.Context, _ any) error {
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
			if _, err := m.wallet.CreateWallet(ctx, dto.Wallet{
				MerchantID:  merchant.ID,
				WalletID:    account.Data.ID,
				Type:        constant.WalletTypeMain,
				Name:        "Main Wallet",
				Description: "Primary wallet account for merchant transactions",
			}, []uuid.UUID{}); err != nil {
				return err
			}

			return nil
		},
	})
	promise.PushJob(ctx, m.logger, promise.SetParams(promise.RetryParams{
		InitialInterval: 1 * time.Minute,
	}), promise.Job[*dto.CreateAccountsParams]{
		Name: fmt.Sprintf("create-merchant-custom-wallet-%v", merchant.ID),
		Operation: func(ctx context.Context) (*dto.CreateAccountsParams, error) {
			accounts := map[string]AccountRequest{
				"asset": {
					ParentID:      "1000",
					Name:          fmt.Sprintf("%v_asset", merchant.Name),
					AccountHolder: merchant.ID.String(),
					ChildAccounts: map[string]AccountRequest{
						"bank_account": {
							Name:          fmt.Sprintf("%v_bank_account", merchant.Name),
							AccountHolder: merchant.ID.String(),
							ChildAccounts: map[string]AccountRequest{
								"bank_account_in": {
									AccountHolder: merchant.ID.String(),
									Name:          fmt.Sprintf("%v_bank_account_in", merchant.Name),
								},
								"bank_account_out": {
									AccountHolder: merchant.ID.String(),
									Name:          fmt.Sprintf("%v_bank_account_out", merchant.Name),
								},
							},
						},
						"receivable": {
							AccountHolder: merchant.ID.String(),
							Name:          fmt.Sprintf("%v_receivable", merchant.Name),
						},
					},
				},
				"liability": {
					ParentID:      "2000",
					AccountHolder: merchant.ID.String(),
					Name:          fmt.Sprintf("%v_liability", merchant.Name),
					ChildAccounts: map[string]AccountRequest{
						"vat": {
							AccountHolder: merchant.ID.String(),
							Name:          fmt.Sprintf("%v_vat", merchant.Name),
						},
						"pgPayable": {
							AccountHolder: merchant.ID.String(),
							Name:          fmt.Sprintf("%v_pg_payable", merchant.Name),
						},
					},
				},
				"equity": {
					ParentID:      "3000",
					AccountHolder: merchant.ID.String(),
					Name:          fmt.Sprintf("%v_equity", merchant.Name),
					ChildAccounts: map[string]AccountRequest{
						"retained": {
							AccountHolder: merchant.ID.String(),
							Name:          fmt.Sprintf("%v_retained", merchant.Name),
						},
					},
				},
				"revenue": {
					ParentID:      "4000",
					AccountHolder: merchant.ID.String(),
					Name:          fmt.Sprintf("%v_revenue", merchant.Name),
					ChildAccounts: map[string]AccountRequest{
						"merchantRevenue": {
							AccountHolder: merchant.ID.String(),
							Name:          fmt.Sprintf("%v_merchant_revenue", merchant.Name),
						},
					},
				},
				"expense": {
					ParentID:      "5000",
					AccountHolder: merchant.ID.String(),
					Name:          fmt.Sprintf("%v_expense", merchant.Name),
					ChildAccounts: map[string]AccountRequest{
						"reimbursement": {
							AccountHolder: merchant.ID.String(),
							Name:          fmt.Sprintf("%v_reimbursement", merchant.Name),
						},
						"gift": {
							AccountHolder: merchant.ID.String(),
							Name:          fmt.Sprintf("%v_gift", merchant.Name),
						},
						"operation": {
							AccountHolder: merchant.ID.String(),
							Name:          fmt.Sprintf("%v_operation", merchant.Name),
						},
					},
				},
			}
			createdAccounts := make(map[string]string)

			// Use dedicated waitgroup for this account creation to avoid race conditions
			wg := &sync.WaitGroup{}
			mu := &sync.Mutex{}
			m.createAccountsRecursive(ctx, accounts, createdAccounts, "", wg, mu)
			wg.Wait()

			return &dto.CreateAccountsParams{
				MerchantID:              merchant.ID,
				AssetAccountID:          createdAccounts["asset"],
				LiabilityAccountID:      createdAccounts["liability"],
				EquityAccountID:         createdAccounts["equity"],
				RevenueAccountID:        createdAccounts["revenue"],
				ExpenseAccountID:        createdAccounts["expense"],
				BankAccounts:            createdAccounts["bank_account"],
				BankIn:                  createdAccounts["bank_account_in"],
				BankOut:                 createdAccounts["bank_account_out"],
				ReceivableAccount:       createdAccounts["receivable"],
				VatAccount:              createdAccounts["vat"],
				RetainedEarningsAccount: createdAccounts["retained"],
				MerchantRevenue:         createdAccounts["merchantRevenue"],
				ReimbursementAccount:    createdAccounts["reimbursement"],
				GiftAccount:             createdAccounts["gift"],
				OperationalCostAccount:  createdAccounts["operation"],
				PgPayable:               createdAccounts["pgPayable"],
			}, nil
		},
		OnSuccess: func(ctx context.Context, account *dto.CreateAccountsParams) error {
			if err := account.Validate(); err != nil {
				return errors.ErrUnableToCreate.Wrap(err,
					"Incomplete account creation params")
			}

			_, err := m.account.CreateAccount(ctx, *account)

			return err
		},
	})

	// generate Merchant key

	secretToken, tokenID, err := m.pasetoToken.CreatePasetoToken(merchant.ID,
		uuid.New(), time.Minute*time.Duration(m.tokenKeyconfig.ExpireAt))
	if err != nil {
		return nil, err
	}

	webHookSecret := m.pasetoToken.GenerateRandomKey()

	_, err = m.merchantPersistence.CreateMerchantKey(ctx, dto.CreateMerchantKeyParams{
		TokenID:       tokenID,
		MerchantID:    merchant.ID,
		WebhookSecret: webHookSecret,
	})
	if err != nil {
		return nil, err
	}

	merchant.SecretToken = secretToken
	merchant.Secret = webHookSecret

	return merchant, nil
}
func (m *merchant) GenerateMerchantKey(ctx context.Context, merchantID string) (*dto.Merchant, error) {
	ID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		m.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, err
	}

	merchant, err := m.merchantPersistence.GetMerchantByID(ctx, ID)
	if err != nil {
		return nil, err
	}

	// Security validation: ensure merchant is active before generating keys
	if merchant.Status != constant.StatusActive {
		err := errors.ErrBadRequest.New("cannot generate keys for inactive merchant")

		m.logger.Error(ctx, "attempted to generate key for inactive merchant",
			zap.String("merchant-id", merchantID),
			zap.String("status", string(merchant.Status)))

		return nil, err
	}

	// generate secret key
	secretToken, tokenID, err := m.pasetoToken.CreatePasetoToken(merchant.ID,
		uuid.New(), time.Minute*time.Duration(m.tokenKeyconfig.ExpireAt))
	if err != nil {
		return nil, err
	}
	// generate webhook secret
	webHookSecret := m.pasetoToken.GenerateRandomKey()
	// create new merchant key with new secret
	merchant.SecretToken = secretToken
	merchant.Secret = webHookSecret

	if err = m.merchantPersistence.GenerateMerchantKey(ctx, dto.CreateMerchantKeyParams{
		TokenID:       tokenID,
		MerchantID:    merchant.ID,
		WebhookSecret: webHookSecret,
	}); err != nil {
		return nil, err
	}

	return merchant, nil
}

func (m *merchant) RevokeMerchantKey(ctx context.Context, merchantID string) error {
	ID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		m.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return err
	}

	err = m.merchantPersistence.InActiveMerchantKey(ctx, ID)
	if err != nil {
		return err
	}

	return nil
}

// createAccountsRecursive creates accounts recursively using a dedicated waitgroup
func (m *merchant) createAccountsRecursive(
	ctx context.Context,
	accounts map[string]AccountRequest,
	createdAccounts map[string]string,
	parentID string,
	wg *sync.WaitGroup,
	mu *sync.Mutex,
) {
	for i := range accounts {
		wg.Add(1)

		go func(i string) {
			defer wg.Done()

			acc := accounts[i].ParentID
			if acc == "" {
				acc = parentID
			}

			account, err := m.acc.CreateAccount(ctx, accounting_client.CreateAccountRequest{
				ParentID:      acc,
				AccountHolder: accounts[i].AccountHolder,
				Name:          accounts[i].Name,
				Balance:       decimal.Zero,
			})
			if err != nil {
				m.logger.Error(ctx, "failed to create account during merchant setup",
					zap.String("account_name", accounts[i].Name),
					zap.String("account_type", i),
					zap.Error(err))

				return
			}

			mu.Lock()

			createdAccounts[i] = account.Data.ID

			mu.Unlock()

			// Process child accounts recursively
			if len(accounts[i].ChildAccounts) > 0 {
				m.createAccountsRecursive(ctx, accounts[i].ChildAccounts, createdAccounts, account.Data.ID, wg, mu)
			}
		}(i)
	}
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

	return m.merchantPersistence.UpdateMerchant(ctx, dto.Merchant{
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
		Status:          constant.Status(param.Status),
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

	return m.merchantPersistence.GetMerchantByID(ctx, merchantID)
}
func (m *merchant) GetMerchantByTinNumber(ctx context.Context,
	tinNumber, merchanID string) (*dto.Merchant, error) {
	// parse merchant id on param
	mID, err := uuid.Parse(merchanID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "unable to parse merchant id to uuid")
		m.logger.Error(ctx, "unable to parse merchant id to uuid", zap.Error(err))

		return nil, err
	}

	return m.merchantPersistence.GetMerchantByTinNumber(ctx, tinNumber, mID)
}

func (m *merchant) GetMerchantByCode(ctx context.Context, code string) (*dto.Merchant, error) {
	return m.merchantPersistence.GetMerchantByCode(ctx, code)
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
			Name:          "wallet_id",
			Type:          pagewave.String,
			DBName:        "wallet_id",
			DisableSearch: true,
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
		{
			Name:   "merchant_code",
			Type:   pagewave.String,
			DBName: "merchant_code",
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

	return m.merchantPersistence.GetListOfMerchants(ctx, filter)
}

func (m *merchant) AddMerchantBankAccount(
	ctx context.Context,
	param dto.CreateBankAccount, mID string) (*dto.MerchantBankAccount, error) {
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

	if account, err := m.merchantPersistence.CheckBankAccount(
		ctx,
		param.BankID,
		param.AccountNumber); err != nil && !errorx.IsOfType(err, errors.ErrNoRecordFound) {
		return nil, err
	} else if account != nil {
		err := errors.ErrBadRequest.New("duplicated bank account")

		m.logger.Error(ctx, "account already exists")

		return nil, err
	}

	merchantID, err := uuid.Parse(mID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
		m.logger.Error(ctx, "invalid merchant id", zap.Any("merchant-id", mID), zap.Error(err))

		return nil, err
	}

	return m.merchantPersistence.AddMerchantBankAccount(ctx, merchantID, param)
}

func (m *merchant) UpdateMerchantBankAccount(
	ctx context.Context,
	id string,
	param dto.UpdateMerchantBankAccount,
	mID string) (*dto.MerchantBankAccount, error) {
	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input for update merchant bank account")
		m.logger.Error(ctx, "invalid user input for update merchant bank account", zap.Error(err))

		return nil, err
	}

	merchantID, err := uuid.Parse(mID)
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

	return m.merchantPersistence.UpdateMerchantBankAccount(ctx, param, aID, merchantID)
}

func (m *merchant) AssignAdminRole(ctx context.Context, tenantUserRole opa.TenantUsersRole) error {
	err := tenantUserRole.Validate()
	xUser, ok := ctx.Value("x-user-id").(string)

	if !ok {
		err := errors.ErrInvalidUserInput.New("unable to fetch user ID")
		m.logger.Error(ctx, "unable to fetch user ID", zap.Error(err))
	}

	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		m.logger.Info(ctx, "invalid input", zap.Error(err),
			zap.String("user-id", xUser),
			zap.String("admin user-id", tenantUserRole.UserID),
			zap.String("corporate-id", tenantUserRole.TenantName),
		)

		return err
	}

	if err := m.opa.SystemAssignRole(ctx, tenantUserRole); err != nil {
		err := errors.ErrAuthClient.Wrap(err, err.Error())
		m.logger.Warn(ctx, "error assigning role", zap.Error(err))

		return err
	}

	return nil
}

func (m *merchant) GetListOfMerchantKeys(ctx context.Context,
	merchantID string, param pagewave.PgnFltQueryParams) ([]dto.MerchantKey, *response.MetaData, error) {
	// Parse and validate merchant ID
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		m.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, nil, err
	}

	filter, err := param.ToFilterParams([]pagewave.FieldType{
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
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "created_at",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "updated_at",
		},
		{
			Name:          "merchant_id",
			Type:          pagewave.String,
			DBName:        "merchant_id",
			DisableSearch: true,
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

	return m.merchantPersistence.GetListOfMerchantKeys(ctx, mID, filter)
}

func (m *merchant) GetListOfMerchantPaymentKeys(ctx context.Context,
	merchantID string, param pagewave.PgnFltQueryParams) ([]dto.MerchantPaymentKey, *response.MetaData, error) {
	// Parse and validate merchant ID
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")

		m.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))

		return nil, nil, err
	}

	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:          "payment_method_id",
			Type:          pagewave.String,
			DBName:        "payment_method_id",
			DisableSearch: true,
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
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "created_at",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "updated_at",
		},
		{
			Name:          "merchant_id",
			Type:          pagewave.String,
			DBName:        "merchant_id",
			DisableSearch: true,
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

	return m.merchantPersistence.GetListOfMerchantPaymentKeys(ctx, mID, filter)
}

func (m *merchant) DeleteMerchantKey(ctx context.Context,
	merchantID, merchantKeyID string) (*dto.DeleteMerchantKeyConfirmation, error) {
	mkID, err := uuid.Parse(merchantKeyID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant key id")

		m.logger.Error(ctx, "invalid merchant key id", zap.String("merchant-key-id", merchantKeyID))

		return nil, err
	}
	//parse merchant id
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
		m.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID), zap.Error(err))

		return nil, err
	}

	return m.merchantPersistence.DeleteMerchantKey(ctx, mID, mkID)
}

func (m *merchant) DeleteMerchantPaymentKey(ctx context.Context,
	merchantID, merchantPaymentKeyID string) (*dto.DeleteMerchantKeyConfirmation, error) {
	mpkID, err := uuid.Parse(merchantPaymentKeyID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant payment key id")

		m.logger.Error(ctx, "invalid merchant payment key id",
			zap.String("merchant-payment-key-id", merchantPaymentKeyID))

		return nil, err
	}
	//parse merchant id
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
		m.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID), zap.Error(err))

		return nil, err
	}

	return m.merchantPersistence.DeleteMerchantPaymentKey(ctx, mID, mpkID)
}
