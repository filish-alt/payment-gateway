package discount

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type discount struct {
	discountpersistance storage.Discount
	pricePersistance    storage.Price
	logger              logit.Logger
}

func INIT(persistence storage.Discount,
	pricePersistance storage.Price,
	logger logit.Logger) module.Discount {
	return &discount{
		discountpersistance: persistence,
		logger:              logger,
		pricePersistance:    pricePersistance,
	}
}
func (d *discount) CreateDiscounts(ctx context.Context, req dto.CreateDiscountParams) (*dto.Discount, error) {
	merchantID, err := uuid.Parse(ctx.Value("x-tenant").(string))
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
		d.logger.Error(ctx, "invalid merchant id", zap.Any("merchant-id", ctx.Value("x-tenant")), zap.Error(err))
		return nil, err
	}
	if err := validation.Validate(req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		d.logger.Error(ctx,
			"Invalid Input", zap.Error(err), zap.String("merchant-id", merchantID.String()))
		return nil, err
	}

	if req.PriceIds != nil {
		if err := d.pricePersistance.CheckIfAllPricesAreValid(ctx, dto.CheckIfAllPricesAreValidParams{
			MerchantID: merchantID,
			PricesID:   req.PriceIds,
			CurrencyID: req.CurrencyID,
		}); err != nil {
			return nil, err
		}
	}
	return d.discountpersistance.CreateDiscounts(ctx, req, merchantID)
}
