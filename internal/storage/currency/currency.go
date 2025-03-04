package currency

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type currenciesPersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitCurrenciesPersistance(
	persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.Currency {
	return &currenciesPersistance{
		persistenceQueries: persistenceQueries,
		logger:             logger,
	}
}

func (c *currenciesPersistance) GetCurrenciesByID(ctx context.Context, id uuid.UUID) (*dto.Currency, error) {
	currecy, err := c.persistenceQueries.GetcurrenciesByID(ctx, id)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "currency is not found")
			c.logger.Error(ctx,
				"currency is not found",
				zap.Error(err),
				zap.String("currency-id", id.String()),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "unable to get currency")
		c.logger.Error(ctx,
			"unable to get currency", zap.Any("currency-id", id), zap.Error(err))
		return nil, err
	}
	return &dto.Currency{
		ID:        currecy.ID,
		Name:      currecy.Name,
		Code:      currecy.Code,
		Status:    constant.Status(currecy.Status),
		CreatedAt: currecy.CreatedAt,
		UpdatedAt: currecy.UpdatedAt,
	}, nil
}
func (c *currenciesPersistance) GetAllCurrencies(ctx context.Context, param pagewave.FilterParams) (
	*[]dto.Currency, *response.MetaData, error) {
	cr, metadata, err := c.persistenceQueries.GetAllCurrencies(ctx, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get currency list")
		c.logger.Error(ctx,
			"unable to get list of currency", zap.Error(err))
		return nil, nil, err
	}
	res := []dto.Currency{}
	for _, c := range cr {
		res = append(res, dto.Currency{
			ID:        c.ID,
			Name:      c.Name,
			Code:      c.Code,
			Status:    constant.Status(c.Status),
			CreatedAt: c.CreatedAt,
			UpdatedAt: c.UpdatedAt,
		})
	}
	return &res, metadata, nil
}
func (c *currenciesPersistance) GetCurrenciesByCode(ctx context.Context,
	code constant.CurrencyCode) (*dto.Currency, error) {
	currecy, err := c.persistenceQueries.GetcurrenciesByCode(ctx, string(code))
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "currency is not found")
			c.logger.Error(ctx,
				"currency is not found",
				zap.Error(err),
				zap.String("currency-code", string(code)),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "unable to get currency")
		c.logger.Error(ctx,
			"unable to get currency", zap.Any("currency-code", code), zap.Error(err))
		return nil, err
	}
	return &dto.Currency{
		ID:        currecy.ID,
		Name:      currecy.Name,
		Code:      currecy.Code,
		Status:    constant.Status(currecy.Status),
		CreatedAt: currecy.CreatedAt,
		UpdatedAt: currecy.UpdatedAt,
	}, nil
}
