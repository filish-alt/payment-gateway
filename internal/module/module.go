package module

import (
	"context"
	enatbank "paymentgateway/internal/constant/model/dto/bankIntegration/enatBank"
)

type WebPayment interface {
	EnatBankWebPaymentConfirmation(ctx context.Context, param enatbank.EnatBankPayConfirmation) error
}
