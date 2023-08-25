package module

import (
	"context"

	"paymentgateway/internal/constant/model/dto"
	zemenbankDto "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"

	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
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

type ZemenBank interface {
	Query(ctx context.Context, id string) (*zemenbankDto.Payment, error)
	Confirm(ctx context.Context, id string, param zemenbankDto.PaymentConfirmation) (*zemenbankDto.Payment, error)
}
