package wallet

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"

	"go.uber.org/zap"
)

func (p *wallet) confirmPaymentWithMpesa(
	ctx context.Context,
	paymentIntent dto.Deposit,
	user dto.UserDetail,
) (interface{}, error) {
	p.logger.Info(ctx, "Confirm payment with mpesa",
		zap.Any("Payment Data:", paymentIntent))

	hash, err := utils.GenerateHash(paymentIntent.ID.String()+paymentIntent.CreatedAt.String(), 12)
	if err != nil {
		return nil, err
	}

	return p.mpesaPlatform.InitiateOC(ctx, dto.MpesaOcInitiate{
		Amount:           paymentIntent.Amount,
		PartyA:           user.Phone,
		PhoneNumber:      user.Phone,
		AccountReference: hash,
		TransactionDesc:  string(paymentIntent.PaymentReason),
	},
		paymentIntent.ID.String())
}
