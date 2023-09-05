package price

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

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"

	"github.com/google/uuid"
	"go.uber.org/zap"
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

	price, err := p.persistenceQueries.GetPriceByID(ctx, id)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "price is not found")
			p.logger.Warn(ctx,
				"price is not found",
				zap.Error(err),
				zap.String("price-id", id.String()),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "unable to get product price")
		p.logger.Error(ctx,
			"unable to get product price",
			zap.String("price-id", id.String()),
			zap.Error(err))
		return nil, err
	}

	//bind product data to dto
	product := dto.Product{}
	err = json.Unmarshal(price.Product.Bytes, &product)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to bind product json to products dto")
		p.logger.Error(ctx,
			"unable to bind product json to products dto", zap.Error(err))
		return nil, err
	}

	currency := dto.Currency{}
	err = json.Unmarshal(price.Currency.Bytes, &currency)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to bind currency json to currency dto")
		p.logger.Error(ctx,
			"unable to bind currency json to currency dto", zap.Error(err))
		return nil, err
	}

	return &dto.Price{
		ID:                     price.ID,
		Name:                   price.Name,
		ProductID:              price.ProductID,
		Description:            price.Description.String,
		Amount:                 price.Amount.Decimal,
		Expiration:             price.Expiration.Time,
		Status:                 constant.Status(price.Status),
		Frequency:              constant.Frequency(price.Frequency),
		FrequencyInterval:      price.FrequencyInterval.Int64,
		RecurringCycle:         price.RecurringCycle.Int64,
		GracePeriod:            price.PrGracePeriod,
		ImmediateCancelRequire: constant.StatusBool(price.ImmediateCancellRequire),
		CreatedAt:              price.CreatedAt,
		Product:                &product,
		Currency:               &currency,
	}, nil

}

func (p *pricePersistance) CreatePriceConfig(ctx context.Context,
	req dto.CreatePriceConfigParams) (*dto.PriceConfig, error) {
	price, err := p.persistenceQueries.Queries.CreatePriceConfig(ctx, db.CreatePriceConfigParams{
		Name:                    req.Name,
		ProductID:               req.ProductID,
		CurrencyID:              req.CurrencyID,
		Description:             sql.StringOrNull(req.Description),
		Amount:                  sql.DecimalOrNull(req.Amount),
		Expiration:              sql.TimeOrNull(&req.Expiration),
		Frequency:               db.Frequency(req.Frequency),
		RecurringCycle:          sql.Int64OrNull(req.RecurringCycle),
		GracePeriod:             req.GracePeriod,
		ImmediateCancellRequire: db.StatusBool(req.ImmediateCancelRequire),
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		p.logger.Error(ctx,
			"unable to create Price Config", zap.Error(err))
		return nil, err
	}
	return &dto.PriceConfig{
		ID:                     price.ID,
		Name:                   price.Name,
		ProductID:              price.ProductID,
		CurrencyID:             price.CurrencyID,
		Description:            price.Description,
		Amount:                 price.Amount,
		Frequency:              constant.Frequency(price.Frequency),
		Expiration:             price.Expiration,
		Status:                 constant.Status(price.Status),
		RecurringCycle:         price.RecurringCycle,
		GracePeriod:            price.GracePeriod,
		ImmediateCancelRequire: constant.StatusBool(price.ImmediateCancellRequire),
		CreatedAt:              price.CreatedAt,
	}, nil
}
func (p *pricePersistance) GetPricesByProductID(ctx context.Context, param pagewave.FilterParams) (
	[]dto.Price, *response.MetaData, error) {
	prices, metadata, err := p.persistenceQueries.GetAllProductPrices(ctx, param)
	if err != nil {
		err := errors.ErrUnableToGet.Wrap(err, "unable to get prices")
		p.logger.Error(ctx, "unable to get prices", zap.Error(err))
		return nil, nil, err
	}
	PricesList := []dto.Price{}
	for _, price := range prices {
		//bind product data to dto
		PricesList = append(PricesList, dto.Price{
			ID:                     price.ID,
			Name:                   price.Name,
			ProductID:              price.ProductID,
			Description:            price.Description.String,
			Amount:                 price.Amount.Decimal,
			Expiration:             price.Expiration.Time,
			Status:                 constant.Status(price.Status),
			Frequency:              constant.Frequency(price.Frequency),
			FrequencyInterval:      price.FrequencyInterval.Int64,
			RecurringCycle:         price.RecurringCycle.Int64,
			GracePeriod:            price.GracePeriod,
			ImmediateCancelRequire: constant.StatusBool(price.ImmediateCancellRequire),
			CreatedAt:              price.CreatedAt,
			UpdatedAt:              price.UpdatedAt,
			Product: &dto.Product{
				ID:          price.Product.ID,
				Name:        price.Product.Name,
				BranchID:    price.Product.BranchID,
				MerchantID:  price.Product.MerchantID,
				Description: price.Product.Description,
				Status:      constant.Status(price.Product.Status),
				CreatedAt:   price.Product.CreatedAt,
				UpdatedAt:   price.Product.UpdatedAt,
			},
			Currency: &dto.Currency{
				ID:        price.Currency.ID,
				Name:      price.Currency.Name,
				Code:      price.Currency.Code,
				Status:    constant.Status(price.Currency.Status),
				CreatedAt: price.Currency.CreatedAt,
				UpdatedAt: price.Currency.UpdatedAt,
			},
		})
	}
	return PricesList, metadata, nil
}
