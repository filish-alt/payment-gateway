package price

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

type price struct {
	storage storage.Price
	logger  logit.Logger
}

func InitPrice(storage storage.Price,
	logger logit.Logger) module.PriceConfig {
	return &price{storage: storage, logger: logger}
}
func (p *price) CreatePriceConfig(ctx context.Context, req dto.CreatePriceConfigParams) (
	*dto.CreatePriceConfigRow, error) {
	if err := req.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input for create price config")
		p.logger.Error(ctx,
			"invalid user input for create price config", zap.Any("Create Price Config", "Validation"), zap.Error(err))
		return nil, err
	}
	price, err := p.storage.CreatePriceConfig(ctx, req)
	if err != nil {
		return nil, err
	}
	return price, nil
}
