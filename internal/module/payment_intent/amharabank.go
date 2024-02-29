package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithAmharaBank(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	param dto.ConfirmPaymentIntent,
	discount decimal.Decimal,
	_ dto.PaymentMethod,
) (interface{}, error) {
	paymentMethod, err := p.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, constant.Amharabank)
	if err != nil {
		return nil, err
	}
	p.logger.Info(ctx, "Confirm payment with mpesa",
		zap.Any("Payment Data:", paymentIntent))

	sc := dto.WebPaymentConfirmation{
		PaymentID:              paymentIntent.ID,
		PaymentMethodName:      constant.Amharabank,
		PaymentProviderAccount: p.accountingParams.AmharaBankCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}

	paymentIntent.Amount = paymentIntent.Amount.Sub(discount)
	paymentResult, err := p.ahmaraBankPlatform.MakeTransaction(ctx, paymentIntent, dto.CustomerConsent{
		AccountNumber: param.AccountNumber,
		OTP:           param.OTP,
	})
	if err != nil {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = err.Error()
	} else {
		sc.UniqueRefNo = paymentResult.TransactionID
	}
	_, Ok, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        paymentIntent.MerchantID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return nil, err
	}
	if Ok {
		account, err := p.account.GetAccount(ctx, paymentIntent.MerchantID)
		if err != nil {
			return nil, err
		}
		sc.MerchantProviderAccount = account.TelebirrAccountIn
	}
	return p.webPaymentConfirmation(ctx, sc)
}

func (p *paymentintent) validateAmharaBankCustomer(ctx context.Context,
	paymentIntent dto.PaymentIntent,
	consent dto.ValidateCustomerConsent) error {

	p.logger.Info(ctx, "validate amhara bank customer",
		zap.Any("Customer Data:", consent))

	return p.ahmaraBankPlatform.ValidateTransaction(ctx, paymentIntent, consent)
}
