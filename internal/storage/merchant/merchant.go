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

func (c *merchantPersistance) CreateMerchant(ctx context.Context,
	param dto.Merchant) (*dto.Merchant, error) {

	createdMerchant, err := c.persistenceQueries.CreateMerchant(ctx,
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
		c.logger.Error(ctx, "unable to create merchant", zap.Error(err))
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

func (c *merchantPersistance) CheckIFExist(ctx context.Context,
	licenseNumber string) (bool, error) {

	merchant, err := c.persistenceQueries.GetMerchantBYLicense(ctx,
		sql.StringOrNull(licenseNumber))
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to get merchant by license")
		c.logger.Error(ctx, "unable to get merchant by license", zap.Error(err))
		return false, err
	}

	return merchant != 0, nil

}
