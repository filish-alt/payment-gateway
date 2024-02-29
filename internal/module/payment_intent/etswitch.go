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

func (p *paymentintent) confirmPaymentWithEtSwitch(ctx context.Context,
	paymentIntent dto.PaymentIntent,
	_ dto.ConfirmPaymentIntent,
	discount decimal.Decimal,
	_ dto.PaymentMethod,
) (interface{}, error) {
	p.logger.Info(ctx, "Confirm payment with etswitch",
		zap.Any("Payment Data:", paymentIntent))
	hash, err := utils.GenerateHash("1234567890"+utils.GenerateTimestamp(paymentIntent.CreatedAt), 12)
	if err != nil {
		return nil, err
	}

	res, err := p.etswitch.InitPayment(ctx, etswitch.PaymentRequest{
		OrderNumber: hash,
		Amount:      paymentIntent.Amount.Sub(discount),
		Currency:    "230",
		Description: paymentIntent.Description,
		PaymentType: constant.PaymentTypeOneTime,
	})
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
	paymentMethod, err := p.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, constant.EtSwitch)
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
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return nil, err
	}
	if Ok {
		account, err := p.account.GetAccount(ctx, paymentIntent.MerchantID)
		if err != nil {
			return nil, err
		}
		sc.MerchantProviderAccount = account.TelebirrAccountIn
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
				res, err := p.etswitch.GetOrderStatus(ctx, etswitch.GetStatusRequest{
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
			OnSuccess: func(ctx context.Context, res *etswitch.GetStatusResponse) error {
				_, err := p.webPaymentConfirmation(ctx, sc)
				return err
			},
			OnFailure: func(ctx context.Context, err error) error {
				sc.ReasonFailed = err.Error()
				sc.PaymentSucceeded = constant.StatusBoolNO
				_, err = p.webPaymentConfirmation(ctx, sc)
				return err
			},
		})

	return res.FormURL, nil
}
