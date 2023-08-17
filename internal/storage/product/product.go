package product

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type productPersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitCurrenciesPersistance(
	persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.Product {
	return &productPersistance{
		persistenceQueries: persistenceQueries,
		logger:             logger,
	}
}
func (p *productPersistance) GetProductByID(ctx context.Context, id uuid.UUID) (*dto.Product, error) {
	product, err := p.persistenceQueries.GetProductByID(ctx, id)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to get currencies by this ID: %v", id)
		p.logger.Error(ctx,
			"unable to get currencies by this ID", zap.Any("currencyID", id), zap.Error(err))
		return nil, err
	}
	return &dto.Product{
		ID:          product.ID,
		Name:        product.Name.String,
		BranchID:    product.BranchID.UUID,
		MerchantID:  product.MerchantID.UUID,
		Description: product.Description.String,
		Status:      dto.Status(product.Status),
		CreatedAt:   product.CreatedAt,
		UpdatedAt:   product.UpdatedAt,
	}, nil
}
