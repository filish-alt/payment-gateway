package price

import (
	"context"
	"encoding/json"

	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"github.com/google/uuid"
	"go.uber.org/zap"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type pricePersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitPrice(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.Price {
	return &pricePersistance{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (p *pricePersistance) GetPriceByID(ctx context.Context,
	id uuid.UUID) (*dto.Price, error) {

	createPrice, err := p.persistenceQueries.GetPriceByID(ctx, id)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to get product price")
		p.logger.Named("Get Price ByID").Error(ctx,
			"unable to get product price", zap.Error(err))
		return nil, err
	}

	//bind product data to dto
	product := dto.Product{}
	err = json.Unmarshal(createPrice.Product.Bytes, &product)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err,
			"unable to bind product json to products dto")
		p.logger.Named("Get Price ByID").Error(ctx,
			"unable to bind product json to products dto", zap.Error(err))
		return nil, err
	}

	//bind product data to dto
	branch := dto.Branch{}
	err = json.Unmarshal(createPrice.Branch.Bytes, &branch)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to bind branch json to branch dto")
		p.logger.Named("Get Price ByID").Error(ctx,
			"unable to bind branch json to branch dto", zap.Error(err))
		return nil, err
	}
	currency := dto.Currency{}
	err = json.Unmarshal(createPrice.Currency.Bytes, &currency)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to bind currency json to currency dto")
		p.logger.Error(ctx,
			"unable to bind currency json to currency dto", zap.Error(err))
		return nil, err
	}

	merchant := dto.Merchant{}
	err = json.Unmarshal(createPrice.Merchant.Bytes, &merchant)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to bind merchant json to merchant dto")
		p.logger.Error(ctx,
			"unable to bind merchant json to merchant dto", zap.Error(err))
		return nil, err
	}

	return &dto.Price{
		ID:             createPrice.ID,
		Name:           createPrice.Name,
		ProductID:      createPrice.ProductID,
		Description:    createPrice.Description.String,
		Amount:         createPrice.Amount.Decimal,
		Expiration:     createPrice.Expiration.Time,
		Status:         dto.Status(createPrice.Status),
		Frequency:      dto.Frequency(createPrice.Frequency),
		RecurringCycle: createPrice.RecurringCycle.Int64,
		CreatedAt:      createPrice.CreatedAt,
		UpdatedAt:      createPrice.UpdatedAt,
		Branch:         branch,
		Product:        product,
		Currency:       currency,
		Merchant:       merchant,
	}, nil

}
