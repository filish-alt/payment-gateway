package discount

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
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
func (d *discount) CreateDiscounts(ctx context.Context, req dto.CreateDiscountnewParams) (*dto.Discountnew, error) {
	return d.discountpersistance.CreateDiscounts(ctx, req)
}
