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
	CreatePriceConfig(ctx context.Context, req dto.CreatePriceConfigParams) (*dto.CreatePriceConfigRow, error)
}

type Customer interface {
	CreateCustomer(ctx context.Context, param *dto.Customer) (*dto.Customer, error)
}
