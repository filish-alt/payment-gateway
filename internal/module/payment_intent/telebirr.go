package paymentintent

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"

	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentintent) confirmPaymentWithTeleBirr(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ decimal.Decimal,
) (interface{}, error) {

	p.logger.Info(ctx, "Confirm payment with tele birr",
		zap.Any("Payment Data:", paymentIntent))

	// TODO: add validation and send payment to teleBirr

	return false, nil
}
func (p *paymentintent) TeleBirrWebNotification(ctx context.Context, outTradeNo string, payload []byte) error {
	callback := &telebirr.CallbackNotificationData{}
	err := p.telebirrPlatform.Decrypt(payload, callback)
	if err != nil {
		p.logger.Error(ctx, "error decrypting telebirr payload", zap.Error(err), zap.String("payment_id", outTradeNo))
		return err
	}
	return fmt.Errorf("please Implement mes")
}
func (p *paymentintent) WebPaymentConfirmation(ctx context.Context, sc dto.SubscriptionPaymentConfirmation) error {
	// failure payment path
	if sc.PaymentSucceeded != constant.StatusBoolYes {
		p.logger.Warn(ctx,
			"subscription payment failed",
			zap.String("payment_intent_id", sc.Payment.ID.String()))

		p, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ID:           sc.Payment.ID,
			StatusCode:   string(constant.StatusFailed),
			ReasonFailed: sc.ReasonFailed,
		})

		if err != nil {
			return err
		}
	}
	return nil
}
