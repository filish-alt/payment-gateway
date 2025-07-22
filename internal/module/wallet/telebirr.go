package wallet

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/platform/utils"
	"time"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (p *wallet) confirmPaymentWithTeleBirr(
	ctx context.Context,
	paymentIntent dto.Deposit,
	paymentMethod dto.PaymentMethod,
	_ dto.Users,
) (interface{}, error) {
	p.logger.Info(ctx, "Confirm payment with tele birr",
		zap.Any("Payment Data:", paymentIntent))

	hash, err := utils.GenerateHash(paymentIntent.ID.String()+paymentIntent.CreatedAt.String(), 20)
	if err != nil {
		return nil, err
	}

	res, err := p.telebirrPlatform.C2BWebPayment(ctx, telebirr.C2BCreateOrderRequest{
		NonceStr: uuid.NewString(),
		BizContent: telebirr.BizContent{
			MerchOrderID: hash,
			TotalAmount:  paymentIntent.Amount.String(),
			Title:        string(paymentIntent.PaymentReason),
			RedirectURL:  paymentIntent.ReturnURL,
			CallbackInfo: paymentIntent.ID.String(),
		},
		Timestamp: fmt.Sprintf("%d", (time.Now().UnixMilli())),
	}, nil)
	if err != nil {
		return nil, err
	}

	return res, nil
}
