package price

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type prices struct {
	price            storage.Price
	currency         storage.Currency
	product          storage.Product
	userSubscription storage.UserSubscription
	logger           logit.Logger
}

func InitPrice(price storage.Price,
	currency storage.Currency,
	product storage.Product,
	userSubscription storage.UserSubscription,
	logger logit.Logger,
) module.PriceConfig {
	return &prices{price: price,
		currency:         currency,
		product:          product,
		userSubscription: userSubscription,
		logger:           logger,
	}
}
func (p *prices) CreatePriceConfig(ctx context.Context, merchanID, productID string, req dto.CreatePriceConfigParams) (
	*dto.PriceConfig, error) {
	if err := req.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input for create price config")
		p.logger.Error(ctx,
			"invalid user input for create price config", zap.Any("Create Price Config", "Validation"), zap.Error(err))
		return nil, err
	}
	currency, err := p.currency.GetCurrenciesByID(ctx, req.CurrencyID)
	if err != nil {
		return nil, err
	}

	if currency.Status != constant.StatusActive {
		err = errors.ErrBadRequest.Wrap(err, "the chosen currency is currently "+string(currency.Status))
		p.logger.Error(ctx,
			"the chosen currency is currently "+string(currency.Status),
			zap.String("currency-id", currency.ID.String()),
			zap.Error(err),
		)
		return nil, err
	}
	pID, err := uuid.Parse(productID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid product id")
		p.logger.Error(ctx, "invalid product id", zap.String("product-id", productID))
		return nil, err
	}
	merchantIDuuid, err := uuid.Parse(merchanID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "unable to parse merchant_id to uuid")
		p.logger.Info(ctx, "unable to parse merchant_id to uuid", zap.Error(err), zap.String("merchant-id", merchanID))
		return nil, err
	}

	product, err := p.product.GetProductByID(ctx, pID, merchantIDuuid)
	if err != nil {
		return nil, err
	}
	if product.Status != constant.StatusActive {
		err = errors.ErrBadRequest.Wrap(err, "the chosen product is currently "+string(product.Status))
		p.logger.Error(ctx,
			"the chosen product is currently "+string(product.Status),
			zap.String("product-id", product.ID.String()),
			zap.Error(err),
		)
		return nil, err
	}

	if merchanID != product.MerchantID.String() {
		err = errors.ErrAuthError.New("not permitted to add the price plan for this product")
		p.logger.Error(ctx,
			"not permitted to add the price plan for this product",
			zap.String("product-id", product.ID.String()),
			zap.String("merchant-id", merchanID),
			zap.Error(err),
		)
		return nil, err
	}
	return p.price.CreatePriceConfig(ctx, pID, req)
}

func (p *prices) DeletePriceConfig(ctx context.Context, merchantID, ID string) error {

	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid merchant id")
		p.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID))
		return err
	}
	pID, err := uuid.Parse(ID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "invalid price id")
		p.logger.Error(ctx, "invalid price id", zap.String("price-id", merchantID))
		return err
	}

	if _, err = p.price.GetPriceByID(ctx, pID, mID); err != nil {
		return err
	}

	if err = p.userSubscription.CancelSubscriptionsOnPlanDeletion(ctx, pID); err != nil {
		return err
	}

	return p.price.DeletePriceConfig(ctx, pID)
}
