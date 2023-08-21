package module

import (
	"context"

	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/response"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
)

type UserSubscription interface {
	CreateUserSubscription(ctx context.Context,
		param dto.CreateUserSubscription) (*dto.UserSubscription, error)
	ConfirmCallBack(ctx context.Context) (*enatbank.EBSubscriptionConfirmationForSystem, error)

	CheckoutSubscription(ctx context.Context,
		id string, param dto.CheckoutSubscription) (interface{}, error)
}

type MPesa interface {
	Validate(ctx context.Context, param dto.ValidationTransaction) error
}

type Product interface {
	CreateProduct(ctx context.Context, id string, param dto.CreateProduct) (*dto.Product, error)
	GetAllProducts(ctx context.Context,
		param pagewave.PgnFltQueryParams) ([]dto.Product, *response.MetaData, error)
	GetProductByID(ctx context.Context,
		id string) (*dto.Product, error)
}
type PriceConfig interface {
	CreatePriceConfig(ctx context.Context, req dto.CreatePriceConfigParams) (*dto.PriceConfig, error)
}
type Merchant interface {
	CreateMerchant(ctx context.Context,
		param dto.Merchant) (*dto.Merchant, error)
}
