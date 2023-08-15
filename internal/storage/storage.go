package storage

import (
	"context"
	"paymentgateway/internal/constant/model/dto"

	"github.com/google/uuid"
)

type UserSubscription interface {
	CreateUserSubscription(ctx context.Context, param *dto.CreateUserSubscription) (*dto.UserSubscription, error)
}

type Price interface {
	GetPriceByID(ctx context.Context, id uuid.UUID) (*dto.Price, error)
}

type Customer interface {
	CreateCustomer(ctx context.Context, param *dto.Customer) (*dto.Customer, error)
}

type Merchant interface {
	CreateMerchant(ctx context.Context, param *dto.Merchant) (*dto.Merchant, error)
}
