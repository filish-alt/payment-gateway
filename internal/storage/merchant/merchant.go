package merchant

import (
	"context"
	"database/sql"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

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
	param *dto.Merchant) (*dto.Merchant, error) {

	createdMerchant, err := c.persistenceQueries.CreateMerchant(ctx,
		db.CreateMerchantParams{
			Email:           param.Email,
			Name:            param.Name,
			PhoneNumber:     param.PhoneNumber,
			Address:         param.Address,
			MerchantName:    sql.NullString{String: param.MerchantName, Valid: param.MerchantName != ""},
			LicenseDocument: sql.NullString{String: param.LicenseDocument, Valid: param.LicenseDocument != ""},
			LicenseNumber:   sql.NullString{String: param.LicenseNumber, Valid: param.LicenseNumber != ""},
			TinNumber:       sql.NullString{String: param.TINNumber, Valid: param.TINNumber != ""},
			Logo:            sql.NullString{String: param.Logo, Valid: param.Logo != ""},
			Secret:          sql.NullString{String: param.Secret, Valid: param.Secret != ""},
			Recurring:       sql.NullString{String: string(param.Recurring), Valid: param.Recurring != ""},
			Detail:          sql.NullString{String: param.Detail, Valid: param.Detail != ""},
			ReturnUrl:       sql.NullString{String: param.ReturnURL, Valid: param.ReturnURL != ""},
			CallbackUrl:     sql.NullString{String: param.CallbackURL, Valid: param.CallbackURL != ""},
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
		Recurring:       dto.StatusBool(createdMerchant.Recurring.String),
		Detail:          createdMerchant.Detail.String,
		ReturnURL:       createdMerchant.ReturnUrl.String,
		CallbackURL:     createdMerchant.CallbackUrl.String,
		Status:          dto.Status(createdMerchant.Status),
		CreatedAt:       createdMerchant.CreatedAt,
		UpdatedAt:       createdMerchant.UpdatedAt,
	}, nil

}
