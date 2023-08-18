package storage

import (
	"context"

	"paymentgateway/internal/constant/model/dto"

	"github.com/google/uuid"
)

type UserSubscription interface {
	CreateUserSubscription(ctx context.Context, param dto.CreateUserSubscription) (*dto.UserSubscription, error)
	CreateUserSubscriptionPaymentMethods(ctx context.Context,
		param dto.UserSubscriptionPaymentMethod) (*dto.UserSubscriptionPaymentMethod, error)
	UpdateUserSubscription(ctx context.Context, param dto.UserSubscription) (*dto.UserSubscription, error)
	GetUserSubscriptionByID(ctx context.Context, id uuid.UUID) (*dto.UserSubscription, error)
}

type Price interface {
	GetPriceByID(ctx context.Context, id uuid.UUID) (*dto.Price, error)
	CreatePriceConfig(ctx context.Context, req dto.CreatePriceConfigParams) (*dto.PriceConfig, error)
}

type Customer interface {
	CreateCustomer(ctx context.Context, param *dto.Customer) (*dto.Customer, error)
}

type Merchant interface {
	CreateMerchant(ctx context.Context, param dto.Merchant) (*dto.Merchant, error)
	CheckIFExist(ctx context.Context, license string) (bool, error)
}
type MPesa interface {
}

type PaymentMethod interface {
	GetPaymentMethodByID(ctx context.Context, id uuid.UUID) (*dto.PaymentMethod, error)
	CreatePaymentMethod(ctx context.Context, param *dto.PaymentMethod) (*dto.PaymentMethod, error)
	UpdatePaymentMethod(ctx context.Context, param *dto.PaymentMethod) (*dto.PaymentMethod, error)
}

type PaymentIntent interface {
	CreatePaymentIntent(ctx context.Context, param dto.PaymentIntent) (*dto.PaymentIntent, error)
	UpdatePaymentIntent(ctx context.Context, param dto.PaymentIntent) (*dto.PaymentIntent, error)
}

type Product interface {
	CreateProduct(ctx context.Context, param dto.Product) (*dto.Product, error)
	CheckIfProductExists(ctx context.Context, name string, merchantID, branchID uuid.UUID) (bool, error)
	GetProductByID(ctx context.Context, id uuid.UUID) (*dto.Product, error)
}

type Currency interface {
	GetCurrenciesByID(ctx context.Context, id uuid.UUID) (*dto.Currency, error)
}
