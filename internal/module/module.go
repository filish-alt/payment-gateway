package module

import (
	"context"

	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
)

type UserSubscription interface {
	CreateUserSubscription(ctx context.Context,
		param dto.CreateUserSubscription) (*dto.UserSubscription, error)
	ConfirmCallBack(ctx context.Context,
		param enatbank.SubscriptionConfirmationResponse) (*enatbank.EBSubscriptionConfirmationForSystem, error)

	CheckoutSubscription(ctx context.Context,
		id string, param dto.CheckoutSubscription) (interface{}, error)
}

type MPesa interface {
	Validate(ctx context.Context, param dto.ValidationTransaction) error
}

type Merchant interface {
	CreateMerchant(ctx context.Context,
		param dto.Merchant) (*dto.Merchant, error)
}
