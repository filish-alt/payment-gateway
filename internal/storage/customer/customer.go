package customer

import (
	"context"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
)

type customerPersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitCustomer(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.Customer {
	return &customerPersistance{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (c *customerPersistance) CreateCustomer(ctx context.Context,
	param dto.Customer) (*dto.Customer, error) {

	createdCustomer, err := c.persistenceQueries.CreateCustomer(ctx,
		db.CreateCustomerParams{
			MerchantID:  param.MerchantID,
			PhoneNumber: param.PhoneNumber,
			FullName:    sql.StringOrNull(param.FullName),
			Email:       sql.StringOrNull(param.Email),
		})
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update customer")
		c.logger.Error(ctx,
			"unable to update customer", zap.Error(err))
		return nil, err
	}

	return &dto.Customer{
		ID:          createdCustomer.ID,
		MerchantID:  createdCustomer.MerchantID,
		FullName:    createdCustomer.FullName.String,
		PhoneNumber: createdCustomer.Email.String,
		Status:      constant.Status(createdCustomer.Status),
		CreatedAt:   param.CreatedAt,
		UpdatedAt:   param.UpdatedAt,
	}, nil
}

func (c *customerPersistance) GetCustomerByID(ctx context.Context,
	param uuid.UUID) (*dto.Customer, error) {
	cDB, err := c.persistenceQueries.Queries.GetCustomerByID(ctx, param)
	if err != nil {
		if sqlcerr.ErrNoRows == err {
			err = errors.ErrNoRecordFound.Wrap(err, "customer not found")
			c.logger.Warn(ctx, "customer not found with this ID", zap.Error(err))
			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get customer")
		c.logger.Error(ctx, "unable to find customer due to db error", zap.Error(err))
		return nil, err
	}

	return &dto.Customer{
		ID:          cDB.ID,
		MerchantID:  cDB.MerchantID,
		FullName:    cDB.FullName.String,
		PhoneNumber: cDB.PhoneNumber,
		Email:       cDB.Email.String,
		Status:      constant.Status(cDB.Status),
		CreatedAt:   cDB.CreatedAt,
		UpdatedAt:   cDB.UpdatedAt,
	}, nil
}

func (c *customerPersistance) GetAllCustomers(ctx context.Context,
	param pagewave.FilterParams) ([]dto.CustomerList, *response.MetaData, error) {

	customers, metadata, err := c.persistenceQueries.GetAllCustomers(ctx, param)

	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "error unable to get the list of customers")
		c.logger.Error(ctx,
			"error unable to get the list of customers", zap.Error(err))
		return nil, nil, err
	}

	result := []dto.CustomerList{}
	for _, v := range customers {
		result = append(result, dto.CustomerList{
			ID:          v.ID,
			FullName:    v.FullName.String,
			Email:       v.Email.String,
			PhoneNumber: v.PhoneNumber,
			Status:      constant.Status(v.Status),
			CreatedAt:   v.CreatedAt,
			UpdatedAt:   v.UpdatedAt,
			Merchant: &dto.Merchant{
				ID:              v.Merchant.ID,
				Name:            v.Merchant.Name,
				Email:           v.Merchant.Email,
				PhoneNumber:     v.Merchant.PhoneNumber,
				Address:         v.Merchant.Address,
				MerchantName:    v.Merchant.MerchantName,
				LicenseDocument: v.Merchant.LicenseDocument,
				LicenseNumber:   v.Merchant.LicenseNumber,
				TINNumber:       v.Merchant.TINNumber,
				Secret:          v.Merchant.Secret,
				Logo:            v.Merchant.Logo,
				Recurring:       v.Merchant.Recurring,
				Detail:          v.Merchant.Detail,
				ReturnURL:       v.Merchant.ReturnURL,
				CallbackURL:     v.Merchant.CallbackURL,
				WalletID:        v.Merchant.WalletID,
				Status:          constant.Status(v.Merchant.Status),
				SecretToken:     v.Merchant.SecretToken,
				CreatedAt:       v.Merchant.CreatedAt,
				UpdatedAt:       v.Merchant.UpdatedAt,
			},
		})
	}

	return result, metadata, nil

}
