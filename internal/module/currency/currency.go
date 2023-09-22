package currency

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type currency struct {
	currencyPersistance storage.Currency
	logger              logit.Logger
}

func InitCurrency(
	logger logit.Logger,
	currencyPersistance storage.Currency,
) module.Currency {
	return &currency{
		currencyPersistance: currencyPersistance,
		logger:              logger,
	}
}
func (c *currency) GetAllCurrencies(ctx context.Context) (*[]dto.Currency, error) {
	return c.currencyPersistance.GetAllCurrencies(ctx)
}
