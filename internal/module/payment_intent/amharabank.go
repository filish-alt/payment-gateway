package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"time"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentIntent) confirmPaymentWithAmharaBank(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	param dto.ConfirmPaymentIntent,
	discount decimal.Decimal,
	paymentMethod dto.PaymentMethod,
) (*dto.PaymentProcessResponse, error) {
	p.logger.Info(ctx, "Confirm payment with mpesa",
		zap.Any("Payment Data:", paymentIntent))

	sc := dto.WebPaymentConfirmation{
		PaymentID:              paymentIntent.ID,
		PaymentMethodName:      constant.AmharaBank,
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
		PaymentMethodName: constant.AmharaBank,
	})
	if err != nil {
		return nil, err
	}

	if Ok {
		account, _, err := p.account.GetAccount(ctx, paymentIntent.MerchantID, "")
		if err != nil {
			return nil, err
		}

		sc.MerchantProviderAccount = account.AmharaBankAccountIn
	}

	confirmation, err := p.ProcessProviderCallback(ctx, sc)
	if err != nil {
		return nil, err
	}

	// Create standardized response for Amhara Bank (confirmation type)
	return &dto.PaymentProcessResponse{
		PaymentID:        paymentIntent.ID,
		Type:             constant.PaymentResponseTypeConfirmation,
		ConfirmationData: confirmation,
		Message:          "Payment completed successfully via Amhara Bank",
		ProviderData:     paymentResult,
		Success:          sc.PaymentSucceeded == constant.StatusBoolYes,
	}, nil
}

func (p *paymentIntent) validateAmharaBankCustomer(ctx context.Context,
	paymentIntent dto.PaymentIntent,
	consent dto.ValidateCustomerConsent) error {
	p.logger.Info(ctx, "validate amhara bank customer",
		zap.Any("Customer Data:", consent))

	return p.ahmaraBankPlatform.ValidateTransaction(ctx, paymentIntent, consent)
}
