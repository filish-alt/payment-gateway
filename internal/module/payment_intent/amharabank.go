package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithAmharaBank(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	paymentMethod dto.PaymentMethod,
	customerConsent dto.CustomerConsent,
	_ decimal.Decimal,
) (interface{}, error) {

	p.logger.Info(ctx, "Confirm payment with mpesa",
		zap.Any("Payment Data:", paymentIntent))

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
	paymentResult, err := p.ahmaraBankPlatform.MakeTransaction(ctx, paymentIntent, dto.CustomerPayment{
		ID:                      paymentIntent.Customer.ID,
		CustomerPaymentMethodID: paymentMethod.ID,
		PaymentIntentID:         paymentIntent.ID,
		OrderID:                 paymentIntent.ID.String(),
		CustomerPaymentMethod: &dto.CustomerPaymentMethod{
			AccountNumber: acc.AccountNumber,
		},
	},
		acc,
	)
	sc := dto.WebPaymentConfirmation{
		PaymentID:              paymentIntent.ID,
		PaymentMethodName:      constant.Amharabank,
		PaymentProviderAccount: p.accountingParams.AmharaBankCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if err != nil {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = err.Error()
		p.logger.Error(ctx, "amharabank web payment failed", zap.Error(err))
	}

	confirmation, err := p.webPaymentConfirmation(ctx, sc)
	if err != nil {
		return nil, err
	}
	p.logger.Info(ctx, "amharabank web payment confirmation", zap.Any("confirmation", confirmation))
	return paymentResult, nil

}

func (p *paymentintent) validateAmharaBAnkCustomer(ctx context.Context,
	paymentIntent dto.PaymentIntent,
	customerConsent dto.ValidateCustomerConsent) error {

	p.logger.Info(ctx, "validate amhara bank customer",
		zap.Any("Customer Data:", customerConsent))

	if err := customerConsent.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		p.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return err
	}

	customerPayment := dto.CustomerPayment{
		ID:                      paymentIntent.Customer.ID,
		CustomerPaymentMethodID: customerConsent.PaymentMethodID,
		PaymentIntentID:         paymentIntent.ID,
		OrderID:                 paymentIntent.ID.String(),
		CustomerPaymentMethod: &dto.CustomerPaymentMethod{
			AccountNumber: customerConsent.AccountNumber,
			Customer:      paymentIntent.Customer,
		},
	}

	err := p.ahmaraBankPlatform.ValidateTransaction(ctx, paymentIntent, customerPayment)
	if err != nil {
		return err
	}
	return nil
}
