package paymentintent

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/utils"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentIntent) confirmPaymentWithEnatBank(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.ConfirmPaymentIntent,
	discount decimal.Decimal,
	paymentMethod dto.PaymentMethod,
) (interface{}, error) {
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

	var config *state.EnatBankConfig
	if ok {
		config, ok = providerConfig.Config.(*state.EnatBankConfig)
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

	currency, err := p.currencyPersistence.GetCurrenciesByID(ctx, paymentIntent.CurrencyID)
	if err != nil {
		return nil, err
	}

	param := enatbank.WebPay{
		TransactionID:   paymentIntent.ID,
		OrderID:         paymentIntent.ID,
		PhoneNumber:     paymentIntent.Customer.PhoneNumber,
		Amount:          paymentIntent.Amount.Sub(discount),
		Currency:        currency.Code,
		TransDateTime:   time.Now().String(),
		TransactionType: string(paymentIntent.PaymentType),
		ReturnURL:       paymentIntent.ReturnURL,
		Remark:          utils.SanitizePaymentDescription(paymentIntent.Description),
		Status:          string(paymentIntent.Status),
	}

	return p.enatBankPlatform.WebPay(ctx, param, config)
}

func (p *paymentIntent) EnatbankCallBackNotification(ctx context.Context,
	param enatbank.WebPayConfirmation) (*enatbank.WebPayConfirmationResponse, error) {
	pID, err := uuid.Parse(param.OrderID)
	if err != nil {
		return nil, err
	}

	exists, err := p.userWalletPersistence.CheckTopupPaymentIntentExists(ctx, pID)
	if err != nil {
		return nil, err
	}

	if exists {
		return p.EnatbankWalletCallBackNotification(ctx, param, pID)
	}

	pi, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return nil, err
	}

	paymentMethod, err := p.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, constant.EnatBank)
	if err != nil {
		return nil, err
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pID,
		PaymentMethodName:      constant.EnatBank,
		UniqueRefNo:            param.ConversationID,
		PaymentProviderAccount: p.accountingParams.EnatBankCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if param.ErrorCode != "0" {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = param.ErrorDescription
	}

	_, Ok, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        pi.MerchantID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return nil, err
	}

	if Ok {
		account, _, err := p.account.GetAccount(ctx, pi.MerchantID, "")
		if err != nil {
			return nil, err
		}

		sc.MerchantProviderAccount = account.EnatBankAccountIn
	}

	confirmation, err := p.webPaymentConfirmation(ctx, sc)
	if err != nil {
		return nil, err
	}

	return &enatbank.WebPayConfirmationResponse{
		AcknowledgementID: confirmation.ID,
	}, nil
}
func (p *paymentIntent) EnatbankWalletCallBackNotification(ctx context.Context,
	param enatbank.WebPayConfirmation,
	pID uuid.UUID) (*enatbank.WebPayConfirmationResponse, error) {
	paymentIntent, err := p.userWalletPersistence.GetTopupPaymentIntentByID(ctx, pID)
	if err != nil {
		return nil, err
	}

	if paymentIntent.Status == constant.StatusSucceeded {
		return &enatbank.WebPayConfirmationResponse{
			AcknowledgementID: paymentIntent.ID,
		}, nil
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pID,
		PaymentMethodName:      constant.EnatBank,
		UniqueRefNo:            param.ConversationID,
		PaymentProviderAccount: p.accountingParams.EnatBankCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if param.ErrorCode != "0" {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = param.ErrorDescription
	}

	confirmation, err := p.webPaymentConfirmation(ctx, sc)
	if err != nil {
		return nil, err
	}

	return &enatbank.WebPayConfirmationResponse{
		AcknowledgementID: confirmation.ID,
	}, nil
}
