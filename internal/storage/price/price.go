package price

import (
	"context"
	"encoding/json"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/logit.git"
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
	req dto.GetPriceParams) (*dto.Price, error) {

	price, err := p.persistenceQueries.GetPriceByID(ctx, db.GetPriceByIDParams{
		ID:         req.ID,
		MerchantID: req.MerchantID,
		ServiceID:  sql.StringOrNull(req.ServiceID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "price is not found")
			p.logger.Error(ctx,
				"price is not found",
				zap.Error(err),
				zap.String("price-id", req.ID.String()),
				zap.String("service-id", req.ServiceID),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "unable to get product price")
		p.logger.Error(ctx,
			"unable to get product price",
			zap.String("price-id", req.ID.String()),
			zap.String("service-id", req.ServiceID),
			zap.Error(err))
		return nil, err
	}

	extraMap := make(map[string]any)
	if price.Extra.Bytes != nil {
		if err := json.Unmarshal(price.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			p.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(price.Extra.Bytes)))
			return nil, err
		}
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
		Amount:                 price.Amount,
		Expiration:             price.Expiration.Time,
		Status:                 constant.Status(price.Status),
		Frequency:              constant.Frequency(price.Frequency),
		FrequencyInterval:      price.FrequencyInterval,
		RecurringCycle:         price.RecurringCycle,
		GracePeriod:            price.PrGracePeriod,
		ImmediateCancelRequire: constant.StatusBool(price.ImmediateCancelRequire),
		CreatedAt:              price.CreatedAt,
		Extra:                  extraMap,
		Product:                &product,
		Currency:               &currency,
		CurrencyID:             price.CurrencyID,
		SurchargeMerchant:      constant.StatusBool(price.SurchargeMerchant.StatusBool),
		ServiceID:              price.ServiceID.String,
	}, nil

}
func (p *pricePersistance) CreatePriceConfig(ctx context.Context,
	productID uuid.UUID,
	req dto.CreatePriceConfigParams) (*dto.PriceConfig, error) {
	extra, err := json.Marshal(req.Extra)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling column extra")
		p.logger.Error(ctx, "error marshalling column extra", zap.Error(err))
		return nil, err
	}

	price, err := p.persistenceQueries.Queries.CreatePriceConfig(ctx, db.CreatePriceConfigParams{
		Name:                   req.Name,
		ProductID:              productID,
		CurrencyID:             req.CurrencyID,
		Description:            sql.StringOrNull(req.Description),
		Amount:                 req.Amount,
		Expiration:             sql.TimeOrNull(req.Expiration),
		Frequency:              db.Frequency(req.Frequency),
		RecurringCycle:         req.RecurringCycle,
		GracePeriod:            req.GracePeriod,
		ImmediateCancelRequire: db.StatusBool(req.ImmediateCancelRequire),
		FrequencyInterval:      req.FrequencyInterval,
		Extra:                  utils.MapJSONOrNull(extra),
		SurchargeMerchant: db.NullStatusBool{
			StatusBool: db.StatusBool(req.SurchargeMerchant),
			Valid:      req.SurchargeMerchant != constant.StatusBool(""),
		},
		ServiceID: sql.StringOrNull(req.ServiceID),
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
		Description:            price.Description.String,
		Amount:                 price.Amount,
		Frequency:              constant.Frequency(price.Frequency),
		Expiration:             price.Expiration.Time,
		Status:                 constant.Status(price.Status),
		RecurringCycle:         price.RecurringCycle,
		GracePeriod:            price.GracePeriod,
		ImmediateCancelRequire: constant.StatusBool(price.ImmediateCancelRequire),
		CreatedAt:              price.CreatedAt,
		Extra:                  req.Extra,
		FrequencyInterval:      price.FrequencyInterval,
		SurchargeMerchant:      constant.StatusBool(price.SurchargeMerchant.StatusBool),
		ServiceID:              price.ServiceID.String,
	}, nil
}

func (p *pricePersistance) DeletePriceConfig(ctx context.Context,
	priceID uuid.UUID) error {
	err := p.persistenceQueries.DeletePriceConfig(ctx,
		priceID,
	)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "price is not found")
			p.logger.Error(ctx,
				"price is not found",
				zap.Error(err),
				zap.String("price-id", priceID.String()),
			)
			return err
		}
		err = errors.ErrUnableToGet.Wrap(err, "unable to get product price")
		p.logger.Error(ctx,
			"unable to get product price",
			zap.String("price-id", priceID.String()),
			zap.Error(err))
		return err
	}

	return nil
}
func (p *pricePersistance) CheckIfAllPricesAreValid(ctx context.Context, req dto.CheckIfAllPricesAreValidParams) error {
	count, err := p.persistenceQueries.CheckIfAllPricesAreValid(ctx, db.CheckIfAllPricesAreValidParams{
		MerchantID: req.MerchantID,
		Column2:    req.PricesID,
		CurrencyID: req.CurrencyID,
	})
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to validate prices")
		p.logger.Error(ctx, "unable to validate prices", zap.String("merchant-id", req.MerchantID.String()), zap.Error(err))
		return err
	}
	if count != int64(len(req.PricesID)) {
		err = errors.ErrInvalidUserInput.New("Invalid subscription plan selected")
		p.logger.Error(ctx, "Invalid subscription plan selected", zap.String("merchant-id",
			req.MerchantID.String()), zap.Error(err))
		return err
	}
	return nil
}

func (p *pricePersistance) UpdatePriceConfig(ctx context.Context,
	priceID uuid.UUID, price dto.UpdatePriceConfigParams) (*dto.Price, error) {
	extra, err := json.Marshal(price.Extra)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "error marshalling column extra")
		p.logger.Error(ctx, "error marshalling column extra", zap.Error(err))
		return nil, err
	}

	priceDB, err := p.persistenceQueries.UpdatePriceConfig(ctx, db.UpdatePriceConfigParams{
		ID:          priceID,
		Name:        sql.StringOrNull(price.Name),
		Description: sql.StringOrNull(price.Description),
		Amount:      sql.DecimalOrNull(price.Amount),
		Expiration:  sql.TimeOrNull(price.Expiration),
		Frequency: db.NullFrequency{
			Frequency: db.Frequency(price.Frequency),
			Valid:     price.Frequency != constant.Frequency(""),
		},
		RecurringCycle: sql.PositiveInt64OrNull(price.RecurringCycle),
		ImmediateCancelRequire: db.NullStatusBool{
			StatusBool: db.StatusBool(price.ImmediateCancelRequire),
			Valid:      price.ImmediateCancelRequire != constant.StatusBool("")},
		FrequencyInterval: sql.PositiveInt64OrNull(price.FrequencyInterval),
		GracePeriod:       price.GracePeriod,
		Extra:             utils.MapJSONOrNull(extra),
		Status: db.NullStatus{
			Status: db.Status(price.Status),
			Valid:  db.Status(price.Status) != db.Status(""),
		},
		SurchargeMerchant: db.NullStatusBool{
			StatusBool: db.StatusBool(price.SurchargeMerchant),
			Valid:      price.SurchargeMerchant != constant.StatusBool(""),
		},
		ServiceID: sql.StringOrNull(price.ServiceID),
	})

	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "price is not found")
			p.logger.Error(ctx,
				"price is not found",
				zap.Error(err),
				zap.String("price-id", priceID.String()),
			)
			return nil, err
		}
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update product price")
		p.logger.Error(ctx,
			"unable to update product price",
			zap.String("price-id", priceID.String()),
			zap.Error(err))
		return nil, err
	}

	return &dto.Price{
		ID:                     priceDB.ID,
		Name:                   priceDB.Name,
		ProductID:              priceDB.ProductID,
		CurrencyID:             priceDB.CurrencyID,
		Description:            priceDB.Description.String,
		Amount:                 priceDB.Amount,
		Frequency:              constant.Frequency(priceDB.Frequency),
		Expiration:             priceDB.Expiration.Time,
		Status:                 constant.Status(priceDB.Status),
		RecurringCycle:         priceDB.RecurringCycle,
		ImmediateCancelRequire: constant.StatusBool(priceDB.ImmediateCancelRequire),
		CreatedAt:              priceDB.CreatedAt,
		Extra:                  price.Extra,
		GracePeriod:            priceDB.PricesGracePeriod,
		FrequencyInterval:      priceDB.FrequencyInterval,
		SurchargeMerchant:      constant.StatusBool(priceDB.SurchargeMerchant.StatusBool),
		ServiceID:              priceDB.ServiceID.String,
	}, nil

}
