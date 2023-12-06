package paymentintent

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithTeleBirr(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.PaymentMethod,
	_ dto.CustomerConsent,
	discount decimal.Decimal,
) (interface{}, error) {

	p.logger.Info(ctx, "Confirm payment with tele birr",
		zap.Any("Payment Data:", paymentIntent))
	amount := paymentIntent.Amount.Sub(discount)
	res, err := p.telebirrPlatform.ToTradeWeb(ctx, telebirr.ToTradeWebData{
		Nonce:      uuid.NewString(),
		OutTradeNo: paymentIntent.ID.String(),
		ReturnURL:  paymentIntent.ReturnURL,
		// the description must not include special characters
		Subject:     paymentIntent.Description,
		Timestamp:   fmt.Sprintf("%d", (time.Now().UnixMilli())),
		TotalAmount: amount.String(),
	})
	if err != nil {
		reasonFailed := "Null resonse"
		if res != nil {
			reasonFailed = res.Message
		}
		if _, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           paymentIntent.ID,
			Status:       constant.StatusFailed,
			ReasonFailed: "tradeweb error: " + reasonFailed,
		}); err != nil {
			return nil, err
		}
		return nil, err
	}
	return res.Data.ToPayURL, nil
}

func (p *paymentintent) TeleBirrWebNotification(ctx context.Context, outTradeNo string, payload []byte) error {

	callback, err := p.telebirrPlatform.Decrypt(payload)
	if err != nil {
		p.logger.Error(ctx, "error decrypting telebirr payload", zap.Error(err), zap.String("payment_id", outTradeNo))
		return err
	}
	pID, err := uuid.Parse(outTradeNo)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "outtradeNo must be valid uuid")
		p.logger.Error(ctx, "invalid outtrade Number", zap.String("outtradeNo", outTradeNo),
			zap.Error(err))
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
	_, err = p.webPaymentConfirmation(ctx, sc)

	return err
}
