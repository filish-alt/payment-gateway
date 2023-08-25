package merchant

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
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

func (m *merchantPersistance) GetMerchantByID(_ context.Context, merchanID uuid.UUID) (*dto.Merchant, error) {
	if merchanID != uuid.MustParse("07947fa3-ce94-4c13-882e-0a79ec6ada69") {
		return nil, errors.ErrResourceNotFound.New("service not found")
	}
	return &dto.Merchant{
		Status: constant.StatusActive,
		ID:     uuid.MustParse("07947fa3-ce94-4c13-882e-0a79ec6ada69"),
		Secret: "$argon2id$v=19$m=65536,t=4,p=8$0iecG2UIh5CfMQ$lnN7Ra9sMsg6eghee8AITyGBa1g0sEB562uLHY8LF4w",
	}, nil
}
