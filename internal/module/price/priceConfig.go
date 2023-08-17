package price

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

type prices struct {
	price    storage.Price
	currency storage.Currency
	product  storage.Product
	logger   logit.Logger
}

func InitPrice(price storage.Price,
	currency storage.Currency,
	product storage.Product,
	logger logit.Logger,
) module.PriceConfig {
	return &prices{price: price,
		currency: currency,
		product:  product,
		logger:   logger,
	}
}
func (p *prices) CreatePriceConfig(ctx context.Context, req dto.CreatePriceConfigParams) (
	*dto.CreatePriceConfigRow, error) {
	if err := req.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input for create price config")
		p.logger.Error(ctx,
			"invalid user input for create price config", zap.Any("Create Price Config", "Validation"), zap.Error(err))
		return nil, err
	}
	currencys, err := p.currency.GetCurrenciesByID(ctx, req.CurrencyID)
	if err != nil {
		p.logger.Error(ctx, "currency not found", zap.Error(err))
		return nil, err
	}
	if currencys.Status != dto.StatusActive {
		return nil, fmt.Errorf("This currency is not active")
	}
	product, err := p.product.GetProductByID(ctx, req.ProductID)
	if err != nil {
		p.logger.Error(ctx, "product not found", zap.Error(err))
		return nil, err
	}
	if product.Status != dto.StatusActive {
		return nil, fmt.Errorf("This product is not active")
	}
	price, err := p.price.CreatePriceConfig(ctx, req)
	if err != nil {
		return nil, err
	}
	return price, nil
}
