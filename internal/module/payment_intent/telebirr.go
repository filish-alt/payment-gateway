package paymentintent

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithTeleBirr(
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
	res, err := p.telebirrPlatform.ToTradeWeb(ctx, telebirr.ToTradeWebData{
		Nonce:      uuid.NewString(),
		OutTradeNo: paymentIntent.ID.String(),
		ReturnURL:  paymentIntent.ReturnURL,
		// the description must not include special characters
		Subject:     paymentIntent.Description,
		Timestamp:   fmt.Sprintf("%d", (time.Now().UnixMilli())),
		TotalAmount: paymentIntent.Amount.Sub(discount).String(),
	}, config)
	if err != nil {
		if _, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           paymentIntent.ID,
			Status:       constant.StatusFailed,
			ReasonFailed: err.Error(),
		}); err != nil {
			return nil, err
		}
		return nil, err
	}

	return res.Data.ToPayURL, nil
}

func (p *paymentintent) TeleBirrWebNotification(ctx context.Context, outTradeNo string, payload []byte) error {
	pID, err := uuid.Parse(outTradeNo)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "outtradeNo must be valid uuid")
		p.logger.Error(ctx, "invalid outtrade Number", zap.String("outtradeNo", outTradeNo),
			zap.Error(err))
		return err

	}
	paymentIntent, err := p.paymentPersistance.GetPaymentIntentDetail(ctx, pID, uuid.Nil)
	if err != nil {
		return err
	}
	paymentMethod, err := p.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, constant.Telebirr)
	if err != nil {
		return err
	}

	providerConfig, Ok, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        paymentIntent.Merchant.ID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return err
	}

	var config *state.TLConfig
	if Ok {
		config, Ok = providerConfig.Config.(*state.TLConfig)
		if !Ok {
			err = errors.ErrBadRequest.New(
				"invalid payment provider configuration")
			p.logger.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(paymentMethod.Name)),
				zap.String("merchant_id", paymentIntent.MerchantID.String()),
				zap.Error(err),
			)
			return err
		}
	}

	callback, err := p.telebirrPlatform.Decrypt(payload, config)
	if err != nil {
		p.logger.Error(ctx, "error decrypting telebirr payload", zap.Error(err), zap.String("payment_id", outTradeNo))
		return err
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              pID,
		PaymentMethodName:      constant.Telebirr,
		UniqueRefNo:            callback.TransactionNo,
		PaymentProviderAccount: p.accountingParams.TelebirrCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	if callback.TradeStatus != 2 {
		sc.PaymentSucceeded = constant.StatusBoolNO
		sc.ReasonFailed = "telebirr payment failed"
	}
	_, Ok, err = p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        paymentIntent.MerchantID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return err
	}
	if Ok {
		account, err := p.account.GetAccount(ctx, paymentIntent.MerchantID)
		if err != nil {
			return err
		}
		sc.MerchantProviderAccount = account.TelebirrAccountIn
	}
	_, err = p.webPaymentConfirmation(ctx, sc)

	return err
}
