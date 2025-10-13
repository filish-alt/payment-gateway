package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	zemenbank "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentIntent) confirmPaymentWithZemenBank(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	param dto.ConfirmPaymentIntent,
	discount decimal.Decimal,
	_ dto.PaymentMethod,
) (*dto.PaymentProcessResponse, error) {
	p.logger.Info(ctx, "Confirm payment with zemen bank",
		zap.Any("Payment Data:", paymentIntent))

	response, err := p.zemenBankPlatform.MakeTransaction(ctx, zemenbank.RequestPayment{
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
	if err != nil {
		return nil, err
	}

	// Create standardized response for Zemen Bank (confirmation type)
	return &dto.PaymentProcessResponse{
		PaymentID:        paymentIntent.ID,
		Type:             constant.PaymentResponseTypeConfirmation,
		ConfirmationData: response,
		Message:          "Payment completed successfully via Zemen Bank",
		ProviderData:     response,
		Success:          true, // Zemen Bank returns success if no error
	}, nil
}

func (p *paymentIntent) validateZemenBankCustomer(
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
