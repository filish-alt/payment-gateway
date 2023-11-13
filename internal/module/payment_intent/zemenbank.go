package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	zemenbank "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithZemenBank(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	paymentMethod dto.PaymentMethod,
	customerConsent dto.CustomerConsent,
	_ decimal.Decimal,
) (interface{}, error) {

	p.logger.Info(ctx, "Confirm payment with zemen bank",
		zap.Any("Payment Data:", paymentIntent))

	if _, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:         paymentIntent.ID,
		StatusCode: string(constant.StatusProcessing),
	}); err != nil {
		return nil, err
	}

	acc := dto.CustomerConsent{
		AccountNumber:   customerConsent.AccountNumber,
		PaymentMethodID: paymentMethod.ID,
		OTP:             customerConsent.OTP,
	}
	if err := acc.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	result, err := p.zemenBankPlatform.MakeTransaction(ctx, zemenbank.RequestPayment{
		PaymentInfo: zemenbank.PaymentInfo{
			AccountNumber: customerConsent.AccountNumber,
			Amount:        paymentIntent.Amount,
			OTP:           customerConsent.OTP,
			ReferenceID:   paymentIntent.ID.String(),
		},
		Type: zemenbank.ZemenType{
			Type: "payment",
		},
	})

	if err != nil {
		return nil, err
	}

	return result, nil
}

func (p *paymentintent) validateZemenBankCustomer(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	customerConsent dto.ValidateCustomerConsent,
) error {

	p.logger.Info(ctx, "Validate customer consent with zemen bank",
		zap.Any("Customer Consent:", customerConsent))

	if err := customerConsent.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return err
	}
	err := p.zemenBankPlatform.ValidateCustomer(ctx, zemenbank.ValidateCustomer{
		CustomerInfo: zemenbank.CustomerInfo{
			AccountNumber: customerConsent.AccountNumber,
		},
	})
	if err != nil {
		return err
	}

	return nil
}
