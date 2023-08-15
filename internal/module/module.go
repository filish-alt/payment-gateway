package module

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
)

type UserSubscription interface {
	CreateUserSubscription(ctx context.Context,
		param *dto.CreateUserSubscription) (*dto.UserSubscription, error)
}

type Merchant interface {
	CreateMerchant(ctx context.Context,
		param *dto.Merchant) (*dto.Merchant, error)
}
