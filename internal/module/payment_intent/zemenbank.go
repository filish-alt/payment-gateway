package paymentintent

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	zemenbank "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithZemenBank(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	param dto.ConfirmPaymentIntent,
	discount decimal.Decimal,
	paymentMethod dto.PaymentMethod,
) (interface{}, error) {

	p.logger.Info(ctx, "Confirm payment with zemen bank",
		zap.Any("Payment Data:", paymentIntent))

	return p.zemenBankPlatform.MakeTransaction(ctx, zemenbank.RequestPayment{
		PaymentInfo: zemenbank.PaymentInfo{
			AccountNumber: param.AccountNumber,
			Amount:        paymentIntent.Amount.Sub(discount),
			OTP:           param.OTP,
			ReferenceID:   paymentIntent.ID.String(),
		},
		Type: zemenbank.ZemenType{
			Type: "payment",
		},
	})
}

func (p *paymentintent) validateZemenBankCustomer(
	ctx context.Context,
	_ dto.PaymentIntent,
	customerConsent dto.ValidateCustomerConsent,
) error {

	p.logger.Info(ctx, "Validate customer consent with zemen bank",
		zap.Any("Customer Consent:", customerConsent))

	return p.zemenBankPlatform.ValidateCustomer(ctx, zemenbank.ValidateCustomer{
		CustomerInfo: zemenbank.CustomerInfo{
			AccountNumber: customerConsent.AccountNumber,
		},
	})
}
