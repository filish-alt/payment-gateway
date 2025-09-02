package wallet

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/awash"
)

func (p *wallet) confirmPaymentWithAwash(
	ctx context.Context,
	paymentIntent dto.Deposit,
	user dto.UserDetail,
) (interface{}, error) {
	param := awash.DebitRequest{
		PaymentRequest: awash.PaymentRequest{
			PayerPhone:        user.Phone,
			Reason:            string(paymentIntent.PaymentReason),
			Amount:            paymentIntent.Amount.String(),
			ExternalReference: paymentIntent.ID.String(),
		},
	}

	return p.awashPlatform.MerchantCustomerDebitRequest(ctx, param, nil)
}
