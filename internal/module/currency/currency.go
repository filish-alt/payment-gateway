package currency

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"go.uber.org/zap"
)

type currency struct {
	currencyPersistence storage.Currency
	logger              logit.Logger
}

func InitCurrency(
	logger logit.Logger,
	currencyPersistence storage.Currency,
) module.Currency {
	return &currency{
		currencyPersistence: currencyPersistence,
		logger:              logger,
	}
}
func (c *currency) GetAllCurrencies(ctx context.Context, param pagewave.PgnFltQueryParams) (
	*[]dto.Currency, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "name",
			Type:   pagewave.String,
			DBName: "name",
		},
		{
			Name:   "code",
			Type:   pagewave.String,
			DBName: "code",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "status",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "created_at",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "updated_at",
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})

	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		c.logger.Error(ctx, "invalid filed provided for filter param", zap.Error(err))

		return nil, nil, err
	}

	return c.currencyPersistence.GetAllCurrencies(ctx, filter)
}
