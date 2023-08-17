package currency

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
		err = errors.ErrUnableToCreate.Wrap(err, "unable to get currencies by this ID: %v", id)
		c.logger.Error(ctx,
			"unable to get currencies by this ID", zap.Any("currencyID", id), zap.Error(err))
		return nil, err
	}
	return &dto.Currency{
		ID:        currecy.ID,
		Name:      currecy.Name,
		Code:      currecy.Code,
		Status:    dto.Status(currecy.Status),
		CreatedAt: currecy.CreatedAt,
		UpdatedAt: currecy.UpdatedAt,
	}, nil
}
