package paymentintent

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/etswitch"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (p *paymentIntent) confirmPaymentWithEtSwitch(ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.ConfirmPaymentIntent,
	discount decimal.Decimal,
	paymentMethod dto.PaymentMethod,
) (*dto.PaymentProcessResponse, error) {
	p.logger.Info(ctx, "Confirm payment with etswitch",
		zap.Any("Payment Data:", paymentIntent))

	hash, err := utils.GenerateHash("1234567890"+utils.GenerateTimestamp(paymentIntent.CreatedAt), 12)
	if err != nil {
		return nil, err
	}

	res, err := p.etSwitch.InitPayment(ctx, etswitch.PaymentRequest{
		OrderNumber: hash,
		Amount:      paymentIntent.Amount.Sub(discount),
		Currency:    "230",
		Description: utils.SanitizePaymentDescription(paymentIntent.Description),
		PaymentType: constant.PaymentTypeOneTime,
	})
	if err != nil {
		return nil, err
	}

	sc := dto.WebPaymentConfirmation{
		PaymentID:              paymentIntent.ID,
		PaymentMethodName:      constant.EtSwitch,
		PaymentProviderAccount: p.accountingParams.EtSwitchCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
		UniqueRefNo:            res.OrderID,
	}

	_, Ok, err := p.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        paymentIntent.MerchantID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: constant.EtSwitch,
	})
	if err != nil {
		return nil, err
	}

	if Ok {
		account, _, err := p.account.GetAccount(ctx, paymentIntent.MerchantID, "")
		if err != nil {
			return nil, err
		}

		sc.MerchantProviderAccount = account.EtswitchAccountIn
	}

	promise.PushJob(ctx, p.logger, promise.RetryParams{
		InitialInterval:     time.Second * 2,
		RandomizationFactor: 0,
		Multiplier:          5,
		MaxInterval:         time.Second * 15,
		MaxElapsedTime:      time.Minute * 20,
	},
		promise.Job[*etswitch.GetStatusResponse]{
			Name: fmt.Sprintf("query order status:%v", sc.UniqueRefNo),
			Operation: func(ctx context.Context) (*etswitch.GetStatusResponse, error) {
				res, err := p.etSwitch.GetOrderStatus(ctx, etswitch.GetStatusRequest{
					MDOrderID: sc.UniqueRefNo,
				})
				if err != nil {
					return nil, err
				}

				if res.OrderStatus == 1 || res.OrderStatus == 0 {
					err := errors.ErrEtSwitchClient.New("order is not done")

					p.logger.Error(ctx, "order is not done")

					return nil, err
				} else if res.ErrorCode != "0" {
					sc.PaymentSucceeded = constant.StatusBoolNO
					sc.ReasonFailed = res.ErrorMessage
				}

				return res, nil
			},
			OnSuccess: func(ctx context.Context, _ *etswitch.GetStatusResponse) error {
				_, err := p.ProcessProviderCallback(ctx, sc)
				return err
			},
			OnFailure: func(ctx context.Context, err error) error {
				sc.ReasonFailed = err.Error()
				sc.PaymentSucceeded = constant.StatusBoolNO
				_, err = p.ProcessProviderCallback(ctx, sc)

				return err
			},
		})

	// Create standardized response for ETSwitch (URL redirect type)
	return &dto.PaymentProcessResponse{
		PaymentID:    paymentIntent.ID,
		Type:         constant.PaymentResponseTypeRedirect,
		RedirectURL:  &res.FormURL,
		Message:      "Please complete payment on ETSwitch's website",
		ProviderData: res,
		Success:      res.ErrorCode == 0,
	}, nil
}
