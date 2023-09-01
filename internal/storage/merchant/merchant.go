package merchant

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

type merchantPersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitMerchant(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.Merchant {
	return &merchantPersistance{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (m *merchantPersistance) CreateMerchant(ctx context.Context,
	param dto.Merchant) (*dto.Merchant, error) {

	createdMerchant, err := m.persistenceQueries.CreateMerchant(ctx,
		db.CreateMerchantParams{
			Email:           param.Email,
			Name:            param.Name,
			PhoneNumber:     param.PhoneNumber,
			Address:         param.Address,
			MerchantName:    sql.StringOrNull(param.MerchantName),
			LicenseDocument: sql.StringOrNull(param.LicenseDocument),
			LicenseNumber:   sql.StringOrNull(param.LicenseNumber),
			TinNumber:       sql.StringOrNull(param.TINNumber),
			Logo:            sql.StringOrNull(param.Logo),
			Secret:          sql.StringOrNull(param.Secret),
			Recurring:       sql.StringOrNull(string(param.Recurring)),
			Detail:          sql.StringOrNull(param.Detail),
			ReturnUrl:       sql.StringOrNull(param.ReturnURL),
			CallbackUrl:     sql.StringOrNull(param.CallbackURL),
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create merchant")
		m.logger.Error(ctx, "unable to create merchant", zap.Error(err))
		return nil, err
	}

	return &dto.Merchant{
		ID:              createdMerchant.ID,
		Email:           createdMerchant.Email,
		Name:            createdMerchant.Name,
		PhoneNumber:     createdMerchant.PhoneNumber,
		Address:         createdMerchant.Address,
		MerchantName:    createdMerchant.MerchantName.String,
		LicenseDocument: createdMerchant.LicenseDocument.String,
		LicenseNumber:   createdMerchant.LicenseNumber.String,
		Logo:            createdMerchant.Logo.String,
		TINNumber:       createdMerchant.TinNumber.String,
		Secret:          createdMerchant.Secret.String,
		Recurring:       constant.StatusBool(createdMerchant.Recurring.String),
		Detail:          createdMerchant.Detail.String,
		ReturnURL:       createdMerchant.ReturnUrl.String,
		CallbackURL:     createdMerchant.CallbackUrl.String,
		Status:          constant.Status(createdMerchant.Status),
		CreatedAt:       createdMerchant.CreatedAt,
		UpdatedAt:       createdMerchant.UpdatedAt,
		WalletID:        createdMerchant.WalletID.String,
	}, nil

}

func (m *merchantPersistance) CheckIFExist(ctx context.Context,
	licenseNumber string) (bool, error) {

	merchant, err := m.persistenceQueries.GetMerchantBYLicense(ctx,
		sql.StringOrNull(licenseNumber))
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to get merchant by license")
		m.logger.Error(ctx, "unable to get merchant by license", zap.Error(err))
		return false, err
	}

	return merchant != 0, nil

}

func (m *merchantPersistance) GetMerchantByID(ctx context.Context, merchantID uuid.UUID) (*dto.Merchant, error) {

	// if merchanID != uuid.MustParse("07947fa3-ce94-4c13-882e-0a79ec6ada69") {
	// 	return nil, errors.ErrResourceNotFound.New("service not found")
	// }
	// return &dto.Merchant{
	// 	Status: constant.StatusActive,
	// 	ID:     uuid.MustParse("07947fa3-ce94-4c13-882e-0a79ec6ada69"),
	// 	Secret: "$argon2id$v=19$m=65536,t=4,p=8$0iecG2UIh5CfMQ$lnN7Ra9sMsg6eghee8AITyGBa1g0sEB562uLHY8LF4w",
	// }, nil

	merchant, err := m.persistenceQueries.GetMerchantByID(ctx, merchantID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "merchant is not found")
			m.logger.Warn(ctx,
				"merchant is not found",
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
	return &dto.Merchant{
		ID:              merchant.ID,
		Name:            merchant.Name,
		Email:           merchant.Email,
		PhoneNumber:     merchant.PhoneNumber,
		Address:         merchant.Address,
		TINNumber:       merchant.TinNumber.String,
		LicenseDocument: merchant.LicenseDocument.String,
		LicenseNumber:   merchant.LicenseNumber.String,
		Secret:          merchant.Secret.String,
		Logo:            merchant.Logo.String,
		Recurring:       constant.StatusBool(merchant.Recurring.String),
		Detail:          merchant.Detail.String,
		Status:          constant.Status(merchant.Status),
		CallbackURL:     merchant.CallbackUrl.String,
		ReturnURL:       merchant.Recurring.String,
		CreatedAt:       merchant.CreatedAt,
		UpdatedAt:       merchant.UpdatedAt,
		WalletID:        merchant.WalletID.String,
	}, nil
}

func (m *merchantPersistance) UpdateMerchant(ctx context.Context, param dto.Merchant) (*dto.Merchant, error) {
	merchant, err := m.persistenceQueries.UpdateMerchant(ctx, db.UpdateMerchantParams{
		ID:              param.ID,
		Name:            sql.StringOrNull(param.Name),
		Status:          db.NullStatus{Status: db.Status(param.Status), Valid: param.Status != ""},
		Email:           sql.StringOrNull(param.Email),
		Address:         sql.StringOrNull(param.Address),
		PhoneNumber:     sql.StringOrNull(param.PhoneNumber),
		MerchantName:    sql.StringOrNull(param.MerchantName),
		LicenseDocument: sql.StringOrNull(param.LicenseDocument),
		LicenseNumber:   sql.StringOrNull(param.LicenseNumber),
		TinNumber:       sql.StringOrNull(param.TINNumber),
		Secret:          sql.StringOrNull(param.Secret),
		Recurring:       sql.StringOrNull(string(param.Recurring)),
		WalletID:        sql.StringOrNull(param.WalletID),
		ReturnUrl:       sql.StringOrNull(param.ReturnURL),
		CallbackUrl:     sql.StringOrNull(param.CallbackURL),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "merchant is not found")
			m.logger.Warn(ctx,
				"merchant is not found",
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
		ID:              merchant.ID,
		Name:            merchant.Name,
		Email:           merchant.Email,
		PhoneNumber:     merchant.PhoneNumber,
		Address:         merchant.Address,
		TINNumber:       merchant.TinNumber.String,
		LicenseDocument: merchant.LicenseDocument.String,
		LicenseNumber:   merchant.LicenseNumber.String,
		Secret:          merchant.Secret.String,
		Logo:            merchant.Logo.String,
		Recurring:       constant.StatusBool(merchant.Recurring.String),
		Detail:          merchant.Detail.String,
		Status:          constant.Status(merchant.Status),
		CallbackURL:     merchant.CallbackUrl.String,
		ReturnURL:       merchant.Recurring.String,
		CreatedAt:       merchant.CreatedAt,
		UpdatedAt:       merchant.UpdatedAt,
		WalletID:        merchant.WalletID.String,
	}, nil
}

func (m *merchantPersistance) CreateMerchantKey(ctx context.Context, req dto.CreateMerchantkEYParams) (
	*dto.MerchantKey, error) {
	merchantkey, err := m.persistenceQueries.CreateMerchantkEY(ctx, db.CreateMerchantkEYParams{
		MerchantID:    req.MerchantID,
		TokenID:       req.TokenID,
		WebhookSecret: req.WebhookSecret,
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "Unable to create merchant key")
		m.logger.Error(ctx, "Error creating merchant key", zap.Error(err))
	}
	return &dto.MerchantKey{
		ID:            merchantkey.ID,
		MerchantID:    merchantkey.MerchantID,
		TokenID:       merchantkey.TokenID,
		WebhookSecret: merchantkey.WebhookSecret,
		Status:        constant.Status(merchantkey.Status),
		CreatedAt:     merchantkey.CreatedAt,
	}, nil
}
func (m *merchantPersistance) UpdateMerchantKey(ctx context.Context, req dto.UpdateMerchantKeyParams) (
	*dto.MerchantKey, error) {
	merchantkey, err := m.persistenceQueries.UpdateMerchantKey(ctx, db.UpdateMerchantKeyParams{
		MerchantID: req.MerchantID,
		Status:     db.Status(req.Status),
		DeletedAt:  sql.TimeOrNull(&req.DeletedAt),
	})
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "Unable to Update merchant key")
		m.logger.Error(ctx, "Error updating merchant key", zap.Error(err))
	}
	return &dto.MerchantKey{
		ID:            merchantkey.ID,
		MerchantID:    merchantkey.MerchantID,
		TokenID:       merchantkey.TokenID,
		WebhookSecret: merchantkey.WebhookSecret,
		Status:        constant.Status(merchantkey.Status),
		CreatedAt:     merchantkey.CreatedAt,
	}, nil
}
func (m *merchantPersistance) GetMerchantKeyByMerchantID(ctx context.Context, merchantID uuid.UUID) (
	*dto.MerchantKey, error) {
	merchantkey, err := m.persistenceQueries.GetMerchantKeyByMerchantID(ctx, merchantID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "merchant-key is not found")
			m.logger.Warn(ctx,
				"merchant-key is not found",
				zap.Error(err),
				zap.String("merchant-id", merchantID.String()),
			)
			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "Unable to get merchant key")
		m.logger.Error(ctx, "Error get merchant key", zap.Error(err))
	}
	return &dto.MerchantKey{
		ID:            merchantkey.ID,
		MerchantID:    merchantkey.MerchantID,
		TokenID:       merchantkey.TokenID,
		WebhookSecret: merchantkey.WebhookSecret,
		Status:        constant.Status(merchantkey.Status),
		CreatedAt:     merchantkey.CreatedAt,
	}, nil
}
