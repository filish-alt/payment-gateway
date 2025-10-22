package merchant

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

type merchantPersistence struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitMerchant(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.Merchant {
	return &merchantPersistence{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (m *merchantPersistence) CreateMerchant(ctx context.Context,
	param dto.Merchant) (*dto.Merchant, error) {
	createdMerchant, err := m.persistenceQueries.CreateMerchant(ctx,
		db.CreateMerchantParams{
			Email:             param.Email,
			Name:              param.Name,
			PhoneNumber:       param.PhoneNumber,
			Address:           param.Address,
			MerchantName:      sql.StringOrNull(param.MerchantName),
			LicenseDocument:   sql.StringOrNull(param.LicenseDocument),
			LicenseNumber:     sql.StringOrNull(param.LicenseNumber),
			TinNumber:         param.TINNumber,
			Logo:              sql.StringOrNull(param.Logo),
			Recurring:         sql.StringOrNull(string(param.Recurring)),
			Detail:            sql.StringOrNull(param.Detail),
			ReturnUrl:         sql.StringOrNull(param.ReturnURL),
			CallbackUrl:       sql.StringOrNull(param.CallbackURL),
			PaymentMethodList: param.PaymentMethodList,
			MerchantCode:      sql.StringOrNull(param.MerchantCode),
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create merchant")
		m.logger.Error(ctx, "unable to create merchant", zap.Error(err))

		return nil, err
	}

	return &dto.Merchant{
		ID:                createdMerchant.ID,
		Email:             createdMerchant.Email,
		Name:              createdMerchant.Name,
		PhoneNumber:       createdMerchant.PhoneNumber,
		Address:           createdMerchant.Address,
		MerchantName:      createdMerchant.MerchantName.String,
		MerchantCode:      createdMerchant.MerchantCode.String,
		LicenseDocument:   createdMerchant.LicenseDocument.String,
		LicenseNumber:     createdMerchant.LicenseNumber.String,
		Logo:              createdMerchant.Logo.String,
		TINNumber:         createdMerchant.TinNumber,
		Recurring:         constant.StatusBool(createdMerchant.Recurring.String),
		Detail:            createdMerchant.Detail.String,
		ReturnURL:         createdMerchant.ReturnUrl.String,
		CallbackURL:       createdMerchant.CallbackUrl.String,
		Status:            constant.Status(createdMerchant.Status),
		ServiceFee:        createdMerchant.ServiceFee.Decimal,
		CreatedAt:         createdMerchant.CreatedAt,
		UpdatedAt:         createdMerchant.UpdatedAt,
		PaymentMethodList: createdMerchant.PaymentMethodList,
	}, nil
}

func (m *merchantPersistence) CheckIFExist(ctx context.Context,
	req dto.CheckMerchantByTINOrLicenseExists) (bool, error) {
	exist, err := m.persistenceQueries.CheckMerchantByTINOrLicenseExists(ctx,
		db.CheckMerchantByTINOrLicenseExistsParams{
			LicenseNumber: sql.StringOrNull(req.LicenseNumber),
			TinNumber:     req.TINNumber,
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to get merchant by license")
		m.logger.Error(ctx, "unable to get merchant by license", zap.Error(err))

		return false, err
	}

	return exist, nil
}

func (m *merchantPersistence) GetMerchantByID(ctx context.Context, merchantID uuid.UUID) (*dto.Merchant, error) {
	merchant, err := m.persistenceQueries.GetMerchantByID(ctx, merchantID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "merchant not found")
			m.logger.Error(ctx,
				"merchant not found",
				zap.Error(err),
				zap.String("merchant-id", merchantID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "error getting the merchant")
		m.logger.Error(ctx,
			"error getting the merchant",
			zap.String("merchant-id", merchantID.String()),
			zap.Error(err))

		return nil, err
	}

	wallets := []dto.Wallet{}
	if merchant.Wallets.Bytes != nil {
		if err := json.Unmarshal(merchant.Wallets.Bytes, &wallets); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal wallet fields")
			m.logger.Error(ctx,
				"unable to unmarshal wallet fields", zap.Error(err),
				zap.String("wallet", string(merchant.Wallets.Bytes)))

			return nil, err
		}
	}

	bankAccounts := []dto.MerchantBankAccount{}
	if merchant.BankAccounts.Bytes != nil {
		if err := json.Unmarshal(merchant.BankAccounts.Bytes, &bankAccounts); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal wallet fields")
			m.logger.Error(ctx,
				"unable to unmarshal wallet fields", zap.Error(err),
				zap.String("wallet", string(merchant.BankAccounts.Bytes)))

			return nil, err
		}
	}

	return &dto.Merchant{
		ID:                merchant.ID,
		Name:              merchant.Name,
		Email:             merchant.Email,
		PhoneNumber:       merchant.PhoneNumber,
		Address:           merchant.Address,
		TINNumber:         merchant.TinNumber,
		MerchantCode:      merchant.MerchantCode.String,
		LicenseDocument:   merchant.LicenseDocument.String,
		LicenseNumber:     merchant.LicenseNumber.String,
		Logo:              merchant.Logo.String,
		Recurring:         constant.StatusBool(merchant.Recurring.String),
		Detail:            merchant.Detail.String,
		Status:            constant.Status(merchant.Status),
		CallbackURL:       merchant.CallbackUrl.String,
		ReturnURL:         merchant.Recurring.String,
		ServiceFee:        merchant.ServiceFee.Decimal,
		CreatedAt:         merchant.CreatedAt,
		UpdatedAt:         merchant.UpdatedAt,
		MerchantName:      merchant.MerchantName.String,
		PaymentMethodList: merchant.PaymentMethodList,
		Wallets:           wallets,
		BankAccounts:      bankAccounts,
	}, nil
}
func (m *merchantPersistence) GetMerchantByTinNumber(ctx context.Context,
	tinNumber string, merchantID uuid.UUID) (*dto.Merchant, error) {
	merchant, err := m.persistenceQueries.GetMerchantByTinNumber(ctx,
		db.GetMerchantByTinNumberParams{
			TinNumber: tinNumber,
			ID:        merchantID,
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "merchant not found")
			m.logger.Error(ctx,
				"merchant not found",
				zap.Error(err),
				zap.String("tin-number", tinNumber),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "error getting the merchant")
		m.logger.Error(ctx,
			"error getting the merchant",
			zap.String("tin-number", tinNumber),
			zap.Error(err))

		return nil, err
	}

	return &dto.Merchant{
		ID:                merchant.ID,
		Name:              merchant.Name,
		Email:             merchant.Email,
		PhoneNumber:       merchant.PhoneNumber,
		Address:           merchant.Address,
		TINNumber:         merchant.TinNumber,
		MerchantCode:      merchant.MerchantCode.String,
		LicenseDocument:   merchant.LicenseDocument.String,
		LicenseNumber:     merchant.LicenseNumber.String,
		Logo:              merchant.Logo.String,
		Recurring:         constant.StatusBool(merchant.Recurring.String),
		Detail:            merchant.Detail.String,
		Status:            constant.Status(merchant.Status),
		CallbackURL:       merchant.CallbackUrl.String,
		ReturnURL:         merchant.Recurring.String,
		ServiceFee:        merchant.ServiceFee.Decimal,
		CreatedAt:         merchant.CreatedAt,
		UpdatedAt:         merchant.UpdatedAt,
		MerchantName:      merchant.MerchantName.String,
		PaymentMethodList: merchant.PaymentMethodList,
	}, nil
}

func (m *merchantPersistence) UpdateMerchant(ctx context.Context, param dto.Merchant) (*dto.Merchant, error) {
	merchant, err := m.persistenceQueries.UpdateMerchant(ctx, db.UpdateMerchantParams{
		ID:                param.ID,
		Name:              sql.StringOrNull(param.Name),
		Status:            db.NullStatus{Status: db.Status(param.Status), Valid: param.Status != ""},
		Email:             sql.StringOrNull(param.Email),
		Address:           sql.StringOrNull(param.Address),
		PhoneNumber:       sql.StringOrNull(param.PhoneNumber),
		MerchantName:      sql.StringOrNull(param.MerchantName),
		LicenseDocument:   sql.StringOrNull(param.LicenseDocument),
		LicenseNumber:     sql.StringOrNull(param.LicenseNumber),
		TinNumber:         sql.StringOrNull(param.TINNumber),
		Logo:              sql.StringOrNull(param.Logo),
		Detail:            sql.StringOrNull(param.Detail),
		Recurring:         sql.StringOrNull(string(param.Recurring)),
		ReturnUrl:         sql.StringOrNull(param.ReturnURL),
		CallbackUrl:       sql.StringOrNull(param.CallbackURL),
		ServiceFee:        sql.DecimalOrNull(param.ServiceFee),
		PaymentMethodList: param.PaymentMethodList,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "merchant not found")
			m.logger.Error(ctx,
				"merchant not found",
				zap.Error(err),
				zap.String("merchant-id", param.ID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "error getting the merchant")
		m.logger.Error(ctx,
			"error getting the merchant",
			zap.String("merchant-id", param.ID.String()),
			zap.Error(err))

		return nil, err
	}

	return &dto.Merchant{
		ID:                merchant.ID,
		Name:              merchant.Name,
		Email:             merchant.Email,
		PhoneNumber:       merchant.PhoneNumber,
		Address:           merchant.Address,
		TINNumber:         merchant.TinNumber,
		LicenseDocument:   merchant.LicenseDocument.String,
		LicenseNumber:     merchant.LicenseNumber.String,
		Logo:              merchant.Logo.String,
		Recurring:         constant.StatusBool(merchant.Recurring.String),
		Detail:            merchant.Detail.String,
		Status:            constant.Status(merchant.Status),
		CallbackURL:       merchant.CallbackUrl.String,
		ReturnURL:         merchant.Recurring.String,
		ServiceFee:        merchant.ServiceFee.Decimal,
		CreatedAt:         merchant.CreatedAt,
		UpdatedAt:         merchant.UpdatedAt,
		MerchantName:      merchant.MerchantName.String,
		PaymentMethodList: merchant.PaymentMethodList,
		MerchantCode:      merchant.MerchantCode.String,
	}, nil
}

func (m *merchantPersistence) GetMerchantByCode(ctx context.Context, code string) (*dto.Merchant, error) {
	merchant, err := m.persistenceQueries.GetMerchantByCode(ctx, sql.StringOrNull(code))
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "merchant not found")
			m.logger.Error(ctx, "merchant not found by code", zap.Error(err), zap.String("merchant_code", code))

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "error getting the merchant by code")
		m.logger.Error(ctx, "error getting the merchant by code", zap.Error(err), zap.String("merchant_code", code))

		return nil, err
	}

	return &dto.Merchant{
		ID:                merchant.ID,
		Name:              merchant.Name,
		Email:             merchant.Email,
		PhoneNumber:       merchant.PhoneNumber,
		Address:           merchant.Address,
		TINNumber:         merchant.TinNumber,
		LicenseDocument:   merchant.LicenseDocument.String,
		LicenseNumber:     merchant.LicenseNumber.String,
		Logo:              merchant.Logo.String,
		Recurring:         constant.StatusBool(merchant.Recurring.String),
		Detail:            merchant.Detail.String,
		Status:            constant.Status(merchant.Status),
		CallbackURL:       merchant.CallbackUrl.String,
		ReturnURL:         merchant.Recurring.String,
		ServiceFee:        merchant.ServiceFee.Decimal,
		CreatedAt:         merchant.CreatedAt,
		UpdatedAt:         merchant.UpdatedAt,
		MerchantName:      merchant.MerchantName.String,
		PaymentMethodList: merchant.PaymentMethodList,
		MerchantCode:      merchant.MerchantCode.String,
	}, nil
}

func (m *merchantPersistence) CreateMerchantKey(ctx context.Context, req dto.CreateMerchantKeyParams) (
	*dto.MerchantKey, error) {
	merchantKey, err := m.persistenceQueries.CreateMerchantKey(ctx, db.CreateMerchantKeyParams{
		MerchantID:    req.MerchantID,
		TokenID:       req.TokenID,
		WebhookSecret: req.WebhookSecret,
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "Unable to create merchant key")
		m.logger.Error(ctx, "Error creating merchant key", zap.Error(err))

		return nil, err
	}

	return &dto.MerchantKey{
		ID:            merchantKey.ID,
		TokenID:       merchantKey.TokenID,
		Merchant:      dto.Merchant{ID: merchantKey.MerchantID},
		WebhookSecret: merchantKey.WebhookSecret,
		Status:        constant.Status(merchantKey.Status),
		CreatedAt:     merchantKey.CreatedAt,
	}, nil
}

func (m *merchantPersistence) GetMerchantKeyByMerchantID(ctx context.Context, merchantID uuid.UUID) (
	*dto.MerchantKey, error) {
	merchantKey, err := m.persistenceQueries.GetMerchantKeyByMerchantID(ctx, merchantID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "merchant-key not found")
			m.logger.Error(ctx,
				"merchant-key not found",
				zap.Error(err),
				zap.String("merchant-id", merchantID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "Unable to get merchant key")
		m.logger.Error(ctx, "Error getting merchant key", zap.Error(err))

		return nil, err
	}

	return &dto.MerchantKey{
		ID:            merchantKey.ID,
		TokenID:       merchantKey.TokenID,
		WebhookSecret: merchantKey.WebhookSecret,
		Status:        constant.Status(merchantKey.Status),
		CreatedAt:     merchantKey.CreatedAt,
		Merchant: dto.Merchant{
			ID:                merchantKey.MerchantID,
			Name:              merchantKey.MerchantName,
			Email:             merchantKey.MerchantEmail,
			PhoneNumber:       merchantKey.MerchantPhoneNumber,
			Address:           merchantKey.MerchantAddress,
			MerchantName:      merchantKey.MerchantName,
			MerchantCode:      merchantKey.MerchantCode.String,
			Logo:              merchantKey.MerchantLogo.String,
			ReturnURL:         merchantKey.MerchantReturnUrl.String,
			CreatedAt:         merchantKey.MerchantCreatedAt,
			Status:            constant.Status(merchantKey.MerchantStatus),
			Recurring:         constant.StatusBool(merchantKey.MerchantRecurring.String),
			CallbackURL:       merchantKey.MerchantCallbackUrl.String,
			ServiceFee:        merchantKey.MerchantServiceFee.Decimal,
			UpdatedAt:         merchantKey.MerchantUpdatedAt,
			PaymentMethodList: merchantKey.PaymentMethodList,
		},
	}, nil
}

func (m *merchantPersistence) GetActiveMerchantBankAccount(
	ctx context.Context,
	merchantID uuid.UUID,
) (*dto.MerchantBankAccount, error) {
	account, err := m.persistenceQueries.GetDefaultMerchantBankAccount(ctx, merchantID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err,
				"merchant account not found")
			m.logger.Error(ctx,
				"merchant account not found",
				zap.Error(err),
				zap.String("merchant-id",
					merchantID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err,
			"Unable to get merchant account")
		m.logger.Error(ctx,
			"Error get merchant account",
			zap.Error(err))

		return nil, err
	}

	merchant := dto.Merchant{}

	err = json.Unmarshal(account.Merchant.Bytes, &merchant)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err,
			"unable to bind merchant json to merchant dto")
		m.logger.Error(ctx,
			"unable to bind merchant json to merchant dto",
			zap.Error(err))

		return nil, err
	}

	return &dto.MerchantBankAccount{
		Merchant:      &merchant,
		ID:            account.ID,
		AccountNumber: account.AccountNumber,
		Status:        constant.Status(account.Status),
		BankID:        account.BankID,
		CreatedAt:     account.CreatedAt,
		UpdatedAt:     account.UpdatedAt,
	}, nil
}

func (m *merchantPersistence) GetListOfMerchants(ctx context.Context,
	param pagewave.FilterParams) ([]dto.Merchant, *response.MetaData, error) {
	result, metadata, err := m.persistenceQueries.GetListOfMerchants(ctx, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "error unable to get the list of merchants")
		m.logger.Error(ctx,
			"error unable to get the list of merchants", zap.Error(err))

		return nil, nil, err
	}

	merchants := []dto.Merchant{}
	for _, v := range result {
		merchants = append(merchants, dto.Merchant{
			ID:                v.ID,
			Name:              v.Name,
			Email:             v.Email,
			PhoneNumber:       v.PhoneNumber,
			Address:           v.Address,
			MerchantName:      v.MerchantName.String,
			MerchantCode:      v.MerchantCode.String,
			LicenseDocument:   v.LicenseDocument.String,
			LicenseNumber:     v.LicenseNumber.String,
			TINNumber:         v.TinNumber,
			Secret:            v.Secret.String,
			Logo:              v.Logo.String,
			Recurring:         constant.StatusBool(v.Recurring.String),
			CallbackURL:       v.CallbackUrl.String,
			Status:            constant.Status(v.Status),
			ServiceFee:        v.ServiceFee.Decimal,
			CreatedAt:         v.CreatedAt,
			UpdatedAt:         v.UpdatedAt,
			PaymentMethodList: v.PaymentMethodList,
		})
	}

	return merchants, metadata, nil
}

func (m *merchantPersistence) AddMerchantBankAccount(
	ctx context.Context,
	merchantID uuid.UUID,
	param dto.CreateBankAccount) (*dto.MerchantBankAccount, error) {
	account, err := m.persistenceQueries.CreateMerchantAccount(ctx,
		db.CreateMerchantAccountParams{
			MerchantID:    merchantID,
			AccountNumber: param.AccountNumber,
			BankID:        param.BankID,
		})
	if err != nil {
		err := errors.ErrUnableToCreate.Wrap(err,
			"error cretaing the account")
		m.logger.Error(ctx,
			"unable to create account",
			zap.Error(err),
			zap.String("bank-id", param.BankID.String()),
			zap.String("account-number", param.AccountNumber))

		return nil, err
	}

	return &dto.MerchantBankAccount{
		ID:             account.ID,
		MerchantID:     account.MerchantID,
		AccountNumber:  account.AccountNumber,
		Status:         constant.Status(account.Status),
		BankID:         account.BankID,
		DefaultAccount: constant.StatusBool(account.DefaultAccount),
		CreatedAt:      account.CreatedAt,
		UpdatedAt:      account.UpdatedAt,
	}, nil
}

func (m *merchantPersistence) CheckBankAccount(
	ctx context.Context,
	bankID uuid.UUID,
	accountNumber string) (*dto.MerchantBankAccount, error) {
	account, err := m.persistenceQueries.CheckMerchantBankAccount(ctx,
		db.CheckMerchantBankAccountParams{
			BankID:        bankID,
			AccountNumber: accountNumber,
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err,
				"bank account not found")
			m.logger.Error(ctx,
				"bank account not found",
				zap.Error(err),
				zap.String("bank-id", bankID.String()),
				zap.String("account-number",
					accountNumber))

			return nil, err
		}

		err := errors.ErrUnableToCreate.Wrap(err,
			"error cretaing the account")
		m.logger.Error(ctx,
			"unable to create account",
			zap.Error(err),
			zap.String("bank-id", bankID.String()),
			zap.String("account-number", accountNumber))
	}

	return &dto.MerchantBankAccount{
		ID:             account.ID,
		MerchantID:     account.MerchantID,
		AccountNumber:  account.AccountNumber,
		Status:         constant.Status(account.Status),
		BankID:         account.BankID,
		DefaultAccount: constant.StatusBool(account.DefaultAccount),
		CreatedAt:      account.CreatedAt,
		UpdatedAt:      account.UpdatedAt,
	}, nil
}

func (m *merchantPersistence) UpdateMerchantBankAccount(
	ctx context.Context,
	param dto.UpdateMerchantBankAccount,
	ID,
	merchantID uuid.UUID) (*dto.MerchantBankAccount, error) {
	account, err := m.persistenceQueries.UpdateMerchantBankAccount(ctx,
		db.UpdateMerchantBankAccountParams{
			MerchantID: merchantID,
			ID:         ID,
			Status: db.NullStatus{
				Valid:  param.Status != constant.Status(""),
				Status: db.Status(param.Status),
			},
			DefaultAccount: db.NullStatusBool{
				Valid:      param.DefaultAccount != constant.StatusBool(""),
				StatusBool: db.StatusBool(param.DefaultAccount),
			},
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err,
				"bank account not found")
			m.logger.Error(ctx,
				"bank account not found",
				zap.Error(err),
				zap.String("account-id", ID.String()),
			)

			return nil, err
		}

		err := errors.ErrUnableToUpdate.Wrap(err,
			"error updating the account")
		m.logger.Error(ctx,
			"unable to update account",
			zap.Error(err),
			zap.String("account-id", ID.String()),
		)

		return nil, err
	}

	return &dto.MerchantBankAccount{
		ID:             account.ID,
		MerchantID:     account.MerchantID,
		AccountNumber:  account.AccountNumber,
		Status:         constant.Status(account.Status),
		BankID:         account.BankID,
		DefaultAccount: constant.StatusBool(account.DefaultAccount),
		CreatedAt:      account.CreatedAt,
		UpdatedAt:      account.UpdatedAt,
	}, nil
}

func (m merchantPersistence) InActiveMerchantKey(ctx context.Context,
	merchantID uuid.UUID) error {
	err := m.persistenceQueries.InActiveMerchantKey(ctx, merchantID)
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err,
			"error updating the merchant key")
		m.logger.Error(ctx,
			"unable to update merchant key",
			zap.Error(err),
			zap.String("token-id", merchantID.String()),
		)
	}

	return err
}
func (m *merchantPersistence) GenerateMerchantKey(ctx context.Context,
	req dto.CreateMerchantKeyParams) (err error) {
	return m.persistenceQueries.GenerateMerchantKey(ctx, req)
}

func (m *merchantPersistence) GetListOfMerchantKeys(ctx context.Context,
	merchantID uuid.UUID, param pagewave.FilterParams) ([]dto.MerchantKey, *response.MetaData, error) {
	result, metadata, err := m.persistenceQueries.GetListOfMerchantKeys(ctx, merchantID, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "error unable to get the list of merchant keys")
		m.logger.Error(ctx,
			"error unable to get the list of merchant keys", zap.Error(err))

		return nil, nil, err
	}

	merchantKeys := []dto.MerchantKey{}
	for _, v := range result {
		merchantKeys = append(merchantKeys, dto.MerchantKey{
			ID:        v.ID,
			Merchant:  dto.Merchant{ID: v.MerchantID},
			Status:    constant.Status(v.Status),
			CreatedAt: v.CreatedAt,
		})
	}

	return merchantKeys, metadata, nil
}

func (m *merchantPersistence) GetListOfMerchantPaymentKeys(ctx context.Context,
	merchantID uuid.UUID, param pagewave.FilterParams) ([]dto.MerchantPaymentKey, *response.MetaData, error) {
	result, metadata, err := m.persistenceQueries.GetListOfMerchantPaymentKeys(ctx, merchantID, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "error unable to get the list of merchant payment keys")
		m.logger.Error(ctx,
			"error unable to get the list of merchant payment keys", zap.Error(err))

		return nil, nil, err
	}

	merchantPaymentKeys := []dto.MerchantPaymentKey{}
	for _, v := range result {
		merchantPaymentKeys = append(merchantPaymentKeys, dto.MerchantPaymentKey{
			ID:              v.ID,
			Merchant:        dto.Merchant{ID: v.MerchantID},
			Status:          constant.Status(v.Status),
			PaymentMethodID: v.PaymentMethodID,
			CreatedAt:       v.CreatedAt,
		})
	}

	return merchantPaymentKeys, metadata, nil
}

func (m *merchantPersistence) DeleteMerchantKey(ctx context.Context,
	merchantID, merchantKeyID uuid.UUID) (*dto.DeleteMerchantKeyConfirmation, error) {
	status, err := m.persistenceQueries.DeleteMerchantKey(ctx, db.DeleteMerchantKeyParams{
		MerchantID: merchantID,
		ID:         merchantKeyID,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "merchant key not found")
			m.logger.Error(ctx, "merchant key not found", zap.Error(err),
				zap.String("merchant-key-id", merchantKeyID.String()))

			return nil, err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "error deleting the merchant key")
		m.logger.Error(ctx,
			"unable to deleting merchant key", zap.Error(err),
			zap.String("merchant-key-id", merchantKeyID.String()))

		return nil, err
	}

	return &dto.DeleteMerchantKeyConfirmation{
		Status:  string(status),
		Message: "Merchant key deleted successfully",
	}, nil
}

func (m *merchantPersistence) DeleteMerchantPaymentKey(ctx context.Context,
	merchantID, merchantPaymentKeyID uuid.UUID) (*dto.DeleteMerchantKeyConfirmation, error) {
	status, err := m.persistenceQueries.DeleteMerchantPaymentKey(ctx, db.DeleteMerchantPaymentKeyParams{
		MerchantID: merchantID,
		ID:         merchantPaymentKeyID,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "merchant payment key not found")
			m.logger.Error(ctx, "merchant payment key not found", zap.Error(err),
				zap.String("merchant-payment-key-id", merchantPaymentKeyID.String()))

			return nil, err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "error deleting the merchant payment key")
		m.logger.Error(ctx,
			"unable to deleting merchant payment key", zap.Error(err),
			zap.String("merchant-payment-key-id", merchantPaymentKeyID.String()))

		return nil, err
	}

	return &dto.DeleteMerchantKeyConfirmation{
		Status:  string(status),
		Message: "Merchant payment key deleted successfully",
	}, nil
}
