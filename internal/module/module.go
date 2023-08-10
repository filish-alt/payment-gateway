package module

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
)

type UserSubscription interface {
	CreateUserSubscription(ctx context.Context,
		param *dto.CreateUserSubscription) (*dto.UserSubscription, error)
}

type EnatbankSubscription interface {
	ConfirmCallBack(ctx context.Context) (enatbank.EnatBankSubscriptionConfirmationForSystem, error)
}
