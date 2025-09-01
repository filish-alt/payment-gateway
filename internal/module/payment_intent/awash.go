package paymentintent

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/awash"
	"paymentgateway/internal/constant/state"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

// import (
// 	"context"
// 	"paymentgateway/internal/constant/errors"
// 	"paymentgateway/internal/constant/model/dto"
// 	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
// 	"paymentgateway/internal/constant/state"
// 	"time"

// 	"github.com/shopspring/decimal"
// 	"go.uber.org/zap"
// )

func (p *paymentIntent) confirmPaymentWithAwashBank(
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
		Authorization: awash.Authorization{
			MerchantCode:       config.MerchantCode,
			MerchantTillNumber: config.MerchantTill,
			RequestID:          paymentIntent.ID.String(),
		},
		PaymentRequest: awash.PaymentRequest{
			PayerPhone:        paymentIntent.Customer.PhoneNumber,
			Reason:            paymentIntent.Description,
			Amount:            paymentIntent.Amount.Sub(discount).String(),
			ExternalReference: paymentIntent.ID.String(),
			CallbackURL:       p.pgCallBackURL + "/awash/callback",
		},
	}

	return p.awashPlatform.MerchantCustomerDebitRequest(ctx, param)
}

func (p *paymentIntent) AwashbankCallBackNotification(ctx context.Context,
	param awash.CallbackPayload) error {
	pID, err := uuid.Parse(param.ExternalReference)
	if err != nil {
		return err
	}

	exists, err := p.userWalletPersistence.CheckTopupPaymentIntentExists(ctx, pID)
	if err != nil {
		return err
	}

	if exists {
		return p.AwashbankWalletCallBackNotification(ctx, param, pID)
	}

	pi, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return err
	}

	if pi.Status == constant.StatusSucceeded {
		return nil
	}

	paymentMethod, err := p.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, constant.AwashBank)
	if err != nil {
		return err
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pID,
		PaymentMethodName:      constant.AwashBank,
		UniqueRefNo:            param.TransactionID,
		PaymentProviderAccount: p.accountingParams.AwashBankCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if param.ReturnCode != "0" {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = param.ReturnMessage
	}

	if _, Ok, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        pi.MerchantID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	}); err != nil {
		return err
	}

	if Ok {
		account, _, err := p.account.GetAccount(ctx, pi.MerchantID, "")
		if err != nil {
			return err
		}

		sc.MerchantProviderAccount = account.AwashBankAccountIn
	}

	if _, err := p.webPaymentConfirmation(ctx, sc); err != nil {
		return err
	}

	return nil
}

func (p *paymentIntent) AwashbankWalletCallBackNotification(ctx context.Context,
	param awash.CallbackPayload,
	pID uuid.UUID) error {
	paymentIntent, err := p.userWalletPersistence.GetTopupPaymentIntentByID(ctx, pID)
	if err != nil {
		return nil, err
	}

	if paymentIntent.Status == constant.StatusSucceeded {
		return nil
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pID,
		PaymentMethodName:      constant.AwashBank,
		UniqueRefNo:            param.TransactionID,
		PaymentProviderAccount: p.accountingParams.AwashBankCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if param.ReturnCode != "0" {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = param.ReturnMessage
	}

	err = p.userWalletPaymentConfirmation(ctx, sc)
	if err != nil {
		return err
	}

	return nil
}
