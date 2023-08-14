package storage

import (
	"context"

	"github.com/google/uuid"
	"paymentgateway/internal/constant/model/dto"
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
