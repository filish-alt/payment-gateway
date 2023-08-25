package storage

import (
	"context"

	"paymentgateway/internal/constant/model/dto"
	zemenbankDto "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"

	"github.com/google/uuid"
)

type UserSubscription interface {
	CreateUserSubscription(ctx context.Context, param dto.CreateUserSubscription) (*dto.UserSubscription, error)
	UpdateUserSubscription(ctx context.Context, param dto.UserSubscription) (*dto.UserSubscription, error)
	GetUserSubscriptionByID(ctx context.Context, id uuid.UUID) (*dto.UserSubscription, error)
}

type Price interface {
	GetPriceByID(ctx context.Context, id uuid.UUID) (*dto.Price, error)
}

type Customer interface {
	CreateCustomer(ctx context.Context, param *dto.Customer) (*dto.Customer, error)
}

type MPesa interface {
}

type PaymentMethod interface {
	GetPaymentMethodByID(ctx context.Context, id uuid.UUID) (*dto.PaymentMethod, error)
	CreatePaymentMethod(ctx context.Context, param *dto.PaymentMethod) (*dto.PaymentMethod, error)
	UpdatePaymentMethod(ctx context.Context, param *dto.PaymentMethod) (*dto.PaymentMethod, error)
}

type PaymentIntent interface {
	CreatePaymentIntent(ctx context.Context, param *dto.PaymentIntent) (*dto.PaymentIntent, error)
	UpdatePaymentIntent(ctx context.Context, param *dto.PaymentIntent) (*dto.PaymentIntent, error)
}

type Merchant interface {
	GetMerchantByID(ctx context.Context, merchanID uuid.UUID) (*dto.Merchant, error)
}
type ZemenBank interface {
	Query(ctx context.Context, id string) (*zemenbankDto.Payment, error)
	Confirm(ctx context.Context, id string, param zemenbankDto.PaymentConfirmation) (*zemenbankDto.Payment, error)
}
