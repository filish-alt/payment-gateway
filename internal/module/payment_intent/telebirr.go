package paymentintent

import (
	"context"
	"paymentgateway/internal/constant/model/dto"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithTeleBirr(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.PaymentMethod,
	_ dto.CustomerConsent,
	_ decimal.Decimal,
) (interface{}, error) {

	p.logger.Info(ctx, "Confirm payment with tele birr",
		zap.Any("Payment Data:", paymentIntent))

	// TODO: add validation and send payment to teleBirr

	return false, nil
}
