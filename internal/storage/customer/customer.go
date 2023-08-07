package customer

import (
	"context"
	"database/sql"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/errorsp"
	"paymentgateway/platform/logger"

	"go.uber.org/zap"
)

type customerPersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logger.Logger
}

func InitCustomer(persistenceQueries persistencedb.PersistenceDB,
	logger logger.Logger) storage.Customer {
	return &customerPersistance{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (c *customerPersistance) CreateCustomer(ctx context.Context,
	param *dto.Customer) (*dto.Customer, error) {

	createdCustomer, err := c.persistenceQueries.CreateCustomer(ctx,
		db.CreateCustomerParams{
			MerchantID:  param.MerchantID,
			PhoneNumber: param.PhoneNumber,
			FullName:    sql.NullString{String: param.FullName, Valid: true},
			Email:       sql.NullString{String: param.Email, Valid: true},
		})
	if err != nil {
		err = errorsp.ErrUnableToCreate.Wrap(err, "unable to create customer")
		c.logger.Named("Create User Subscription Storage").Error(ctx,
			"unable to create customer", zap.Error(err))
		return nil, err
	}

	return &dto.Customer{
		ID:          createdCustomer.ID,
		MerchantID:  createdCustomer.MerchantID,
		FullName:    createdCustomer.FullName.String,
		PhoneNumber: createdCustomer.Email.String,
		Status:      dto.Status(createdCustomer.Status),
		CreatedAt:   param.CreatedAt,
		UpdatedAt:   param.UpdatedAt,
	}, nil

}
