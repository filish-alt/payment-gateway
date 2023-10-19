package discount

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

type discount struct {
	discountpersistance storage.Discount
	logger              logit.Logger
}

func INIT(persistence storage.Discount,
	logger logit.Logger) module.Discount {
	return &discount{
		discountpersistance: persistence,
		logger:              logger,
	}
}
func (d *discount) CreateDiscounts(ctx context.Context, req dto.CreateDiscountParams) (*dto.Discount, error) {
	if err := req.Validate(); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		d.logger.Error(ctx,
			"Invalid Input", zap.Error(err), zap.String("merchant-id", req.MerchantID.String()))
		return nil, err
	}
	return d.discountpersistance.CreateDiscounts(ctx, req)
}
