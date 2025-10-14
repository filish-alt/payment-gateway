package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/awash"
	"paymentgateway/internal/constant/state"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentIntent) confirmPaymentWithAwashBank(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.ConfirmPaymentIntent,
	discount decimal.Decimal,
	paymentMethod dto.PaymentMethod,
) (*dto.PaymentProcessResponse, error) {
	// get provider config
	providerConfig, ok, err := p.paymentProvider.CheckPaymentProvider(ctx,
		dto.CheckMerchantProviderConfig{
			MerchantID:        paymentIntent.Merchant.ID,
			PaymentMethodID:   paymentMethod.ID,
			PaymentMethodName: paymentMethod.Name,
		})
	if err != nil {
		return nil, err
	}

	var config *state.AwashConfig
	if ok {
		config, ok = providerConfig.Config.(*state.AwashConfig)
		if !ok {
			err = errors.ErrBadRequest.New(
				"invalid payment provider configuration")
			p.logger.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(paymentMethod.Name)),
				zap.String("merchant_id", paymentIntent.MerchantID.String()),
				zap.Error(err),
			)

			return nil, err
		}
	}

	param := awash.DebitRequest{
		PaymentRequest: awash.PaymentRequest{
			PayerPhone:        paymentIntent.Customer.PhoneNumber,
			Reason:            paymentIntent.Description,
			Amount:            paymentIntent.Amount.Sub(discount).String(),
			ExternalReference: paymentIntent.ID.String(),
		},
	}

	response, err := p.awashPlatform.MerchantCustomerDebitRequest(ctx, param, config)
	if err != nil {
		return nil, err
	}

	// Create standardized response for Awash Bank (pending type - awaiting callback)
	return &dto.PaymentProcessResponse{
		PaymentID:        paymentIntent.ID,
		Type:             constant.PaymentResponseTypePending,
		ConfirmationData: response,
		Message:          "Payment initiated. Please complete payment on your device.",
		ProviderData:     response,
		Success:          true,
	}, nil
}

func (p *paymentIntent) AwashbankCallBackNotification(ctx context.Context,
	param awash.CallbackPayload) error {
	pID, err := uuid.Parse(param.ExternalReference)
	if err != nil {
		return err
	}

	pi, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return err
	}

	if pi.Status == constant.StatusSucceeded {
		return nil
	}

	paymentMethod, err := p.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, constant.Awash)
	if err != nil {
		return err
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pID,
		PaymentMethodName:      constant.Awash,
		UniqueRefNo:            param.TransactionID,
		PaymentProviderAccount: p.accountingParams.AwashCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if param.ReturnCode != 0 {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = param.ReturnMessage
	}

	_, Ok, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        pi.MerchantID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return err
	}

	if Ok {
		account, _, err := p.account.GetAccount(ctx, pi.MerchantID, "")
		if err != nil {
			return err
		}

		sc.MerchantProviderAccount = account.AwashAccountIn
	}

	_, err = p.ProcessProviderCallback(ctx, sc)

	return err
}
