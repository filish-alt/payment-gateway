package paymentintent

import (
	"context"
	"paymentgateway/internal/constant/model/dto"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithMpesa(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.PaymentMethod,
	_ dto.CustomerConsent,
	discount decimal.Decimal,
) (interface{}, error) {

	p.logger.Info(ctx, "Confirm payment with mpesa",
		zap.Any("Payment Data:", paymentIntent))
	amount := paymentIntent.Amount.Sub(discount)
	param := dto.MpesaOcInitiate{
		Amount:      amount,
		PartyA:      paymentIntent.Customer.PhoneNumber,
		PhoneNumber: paymentIntent.Customer.PhoneNumber,
		CallBackURL: paymentIntent.CallBackURL,
	}

	paymentResult, err := p.mpesaPlatform.InitiateOC(ctx, param)
	if err != nil {
		return nil, err
	}

	return paymentResult, nil
}
