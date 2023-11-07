package paymentintent

import (
	"context"
	"paymentgateway/internal/constant/model/dto"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithAmharaBank(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ decimal.Decimal,
) (interface{}, error) {

	p.logger.Info(ctx, "Confirm payment with mpesa",
		zap.Any("Payment Data:", paymentIntent))

	customerPayment := dto.CustomerPayment{
		ID:              paymentIntent.Customer.ID,
		PaymentIntentID: paymentIntent.ID,
		OrderID:         paymentIntent.ID.String(),
	}
	CustomerConsent := dto.CustomerConsent{}

	//  dto.PaymentIntent,dto.CustomerPayment, dto.CustomerConsent
	paymentResult, err := p.ahmaraBankPlatform.MakeTransaction(ctx, paymentIntent, customerPayment, CustomerConsent)
	if err != nil {
		return nil, err
	}

	return paymentResult, nil
}
