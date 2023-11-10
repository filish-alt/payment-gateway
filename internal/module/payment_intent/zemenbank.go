package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	zemenbank "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithZemenBank(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.PaymentMethod,
	_ dto.CustomerConsent,
	_ decimal.Decimal,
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

	return false, nil
}

func (p *paymentintent) validateZemenBankCustomer(
	ctx context.Context,
	_ dto.PaymentIntent,
	customerConsent dto.CustomerConsent,
) error {

	p.logger.Info(ctx, "Validate customer consent with zemen bank",
		zap.Any("Customer Consent:", customerConsent))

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
