package paymentintent

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/utils"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentIntent) confirmPaymentWithTeleBirr(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.ConfirmPaymentIntent,
	discount decimal.Decimal,
	paymentMethod dto.PaymentMethod,
) (interface{}, error) {
	p.logger.Info(ctx, "Confirm payment with tele birr",
		zap.Any("Payment Data:", paymentIntent))

	providerConfig, ok, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        paymentIntent.Merchant.ID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return nil, err
	}

	var config *state.TLConfig
	if ok {
		config, ok = providerConfig.Config.(*state.TLConfig)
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

	hash, err := utils.GenerateHash(paymentIntent.ID.String()+paymentIntent.CreatedAt.String(), 20)
	if err != nil {
		return nil, err
	}

	res, err := p.telebirrPlatform.C2BWebPayment(ctx, telebirr.C2BCreateOrderRequest{
		NonceStr: uuid.NewString(),
		BizContent: telebirr.BizContent{
			MerchOrderID: hash,
			TotalAmount:  paymentIntent.Amount.Sub(discount).String(),
			Title:        utils.SanitizePaymentDescription(paymentIntent.Description),
			RedirectURL:  paymentIntent.ReturnURL,
			CallbackInfo: paymentIntent.ID.String(),
		},
		Timestamp: fmt.Sprintf("%d", (time.Now().UnixMilli())),
	}, config)
	if err != nil {
		return nil, err
	}

	return res, nil
}

func (p *paymentIntent) TeleBirrWebNotification(ctx context.Context, payload telebirr.C2BNotification) error {
	pID, err := uuid.Parse(payload.CallbackInfo)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "payment id must be valid uuid")
		p.logger.Error(ctx, "invalid payment id", zap.String("payment_id", payload.CallbackInfo),
			zap.Error(err))

		return err
	}

	exists, err := p.userWalletPersistence.CheckTopupPaymentIntentExists(ctx, pID)
	if err != nil {
		return err
	}

	if exists {
		return p.teleBirrWalletWebNotification(ctx, payload, pID)
	}

	paymentIntent, err := p.paymentPersistence.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return err
	}

	if paymentIntent.Status == constant.StatusSucceeded {
		return nil
	}

	paymentMethod, err := p.paymentMethodPersistence.GetPaymentMethodByDetail(ctx, constant.Telebirr)
	if err != nil {
		return err
	}

	_, Ok, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        paymentIntent.Merchant.ID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return err
	}

	var account *dto.Account
	if Ok {
		account, _, err = p.account.GetAccount(ctx, paymentIntent.MerchantID, "")
		if err != nil {
			return err
		}
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pID,
		PaymentMethodName:      constant.Telebirr,
		UniqueRefNo:            payload.TransID,
		PaymentProviderAccount: p.accountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}

	if payload.TradeStatus != "Completed" {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = "Payment Failed"
	}

	if account != nil {
		sc.MerchantProviderAccount = account.TelebirrAccountIn
	}

	_, err = p.webPaymentConfirmation(ctx, sc)

	return err
}
func (p *paymentIntent) teleBirrWalletWebNotification(ctx context.Context,
	payload telebirr.C2BNotification, pID uuid.UUID) error {
	paymentIntent, err := p.userWalletPersistence.GetTopupPaymentIntentByID(ctx, pID)
	if err != nil {
		return err
	}

	if paymentIntent.Status == constant.StatusSucceeded {
		return nil
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pID,
		PaymentMethodName:      constant.Telebirr,
		UniqueRefNo:            payload.TransID,
		PaymentProviderAccount: p.accountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if payload.TradeStatus != "Completed" {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = "Payment Failed"
	}

	err = p.userWalletPaymentConfirmation(ctx, sc)
	if err != nil {
		p.logger.Error(ctx, "failed to confirm telebirr payment",
			zap.String("payment_id", pID.String()), zap.Error(err))
		return err
	}

	return nil
}
