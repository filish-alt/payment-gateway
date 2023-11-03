package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithZemenBank(
	ctx context.Context,
	paymentMethod dto.PaymentMethod,
	paymentIntent dto.PaymentIntent,
	// flat discount value
	discountValue decimal.Decimal,
) (interface{}, error) {

	p.logger.Info(ctx, "Confirm payment with zemen bank",
		zap.Any("Payment Data:", paymentIntent))

	//update UserSubscription status to processing
	if _, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:         paymentIntent.ID,
		StatusCode: string(constant.StatusProcessing),
	}); err != nil {
		return nil, err
	}

	// TODO: add validation and send payment to zemen bank

	return nil, nil
}
