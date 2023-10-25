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

	mID, err := uuid.Parse(merchanID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "unable to parse merchant id to uuid")
		p.logger.Info(ctx, "unable to parse merchant id to uuid", zap.Error(err), zap.String("merchant-id", merchanID))
		return nil, err
	}

	product, err := p.product.GetProductByID(ctx, pID, mID)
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

func (p *prices) UpdatePriceConfig(ctx context.Context,
	priceID string, param dto.UpdatePriceConfigParams) (*dto.Price, error) {
	if err := param.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input for update price config")
		p.logger.Error(ctx,
			"invalid user input for update price config", zap.Any("Update Price Config", "Validation"), zap.Error(err))
		return nil, err
	}

	merchant, ok := ctx.Value("x-merchant").(dto.Merchant)
	if !ok {
		err := errors.ErrInternalServerError.New("unable to parse merchant")
		p.logger.Error(ctx, "unable to parse merchant")
		return nil, err
	}

	// parse price id from string to uuid
	prID, err := uuid.Parse(priceID)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "error unable to parse price id")
		p.logger.Error(ctx, "error unable to parse price id", zap.Error(err))
		return nil, err
	}

	// check if currencyID not nill uuid then get the currency and check the status
	if param.CurrencyID != uuid.Nil {
		currency, err := p.currency.GetCurrenciesByID(ctx, param.CurrencyID)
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
	}

	//check if price not exist
	if _, err = p.price.GetPriceByID(ctx, prID, merchant.ID); err != nil {
		return nil, err
	}

	return p.price.UpdatePriceConfig(ctx, prID, merchant.ID, param)
}
