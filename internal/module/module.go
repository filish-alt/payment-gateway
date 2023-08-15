package module

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
)

type UserSubscription interface {
	CreateUserSubscription(ctx context.Context,
		param dto.CreateUserSubscription) (*dto.UserSubscription, error)

	CheckoutSubscription(ctx context.Context,
		id string, param dto.CheckoutSubscription) (interface{}, error)
}

type MPesa interface {
	Validate(ctx context.Context, param dto.ValidationTransaction) error
}
type PriceConfig interface {
	CreatePriceConfig(ctx context.Context, req dto.CreatePriceConfigParams) (*dto.CreatePriceConfigRow, error)
}
