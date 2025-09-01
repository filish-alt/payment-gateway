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
