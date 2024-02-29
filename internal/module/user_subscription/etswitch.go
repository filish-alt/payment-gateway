package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/etswitch"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (u *userSubscription) etSwitchCheckout(
	ctx context.Context,
	subscriptionMethod dto.UserSubscriptionPaymentMethod,
	subscription dto.UserSubscription,
	// flat discount value
	_ decimal.Decimal,
) (interface{}, error) {
	u.logger.Info(ctx, "Checkout subscription with et switch",
		zap.Any("Subscription Data:", subscription))

	hash, err := utils.GenerateHash("1234567890"+utils.GenerateTimestamp(subscriptionMethod.CreatedAt), 12)
	if err != nil {
		return nil, err
	}

	config, err := u.config.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	surCharge := decimal.Zero
	if subscription.Price.SurchargeMerchant == constant.StatusBoolNO {
		surCharge = subscription.Price.Amount.
			Mul(config.ServiceFee.
				Div(decimal.NewFromInt(100)),
			)
	}

	res, err := u.etswitch.InitPayment(ctx, etswitch.PaymentRequest{
		OrderNumber: hash,
		Amount:      subscription.Price.Amount.Add(surCharge),
		Currency:    "230",
		Description: subscription.Price.Description,
		PaymentType: constant.PaymentTypeRecurring,
	})
	if err != nil {
		if err := u.RevertUserSubscriptionStatus(ctx,
			subscriptionMethod.ID,
			subscription,
			err.Error()); err != nil {
			return nil, err
		}

		return nil, err
	}

	paymentIntent, err := u.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
		Status:                   constant.StatusProcessing,
		ThirdPartyPaymentID:      subscription.ThirdPartyID,
		UserSubscriptionMethodID: subscriptionMethod.ID,
		PaymentType:              constant.PaymentTypeRecurring,
		Amount:                   subscription.Price.Amount.Add(surCharge),
		CurrencyID:               subscription.Price.CurrencyID,
		CallBackURL:              subscription.CallBackURL,
		ReturnURL:                subscription.ReturnURL,
		Extra:                    subscription.Extra,
		CustomerID:               subscription.Customer.ID,
		SplitBill:                constant.StatusBoolNO,
		MerchantID:               subscription.Customer.MerchantID,
		ReasonFailed:             res.ErrorMessage,
		Description:              subscription.Price.Description,
		ConfigVersion:            config.Version,
		ProviderCut:              decimal.NewFromInt(u.etSwitchConfig.RecurringCut),
	})
	if err != nil {
		return nil, err
	}

	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                *paymentIntent,
		PaymentMethodName:      constant.EtSwitch,
		PaymentProviderAccount: u.accountingParams.EtSwitchCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
		UniqueRefNo:            res.OrderID,
	}
	paymentMethod, err := u.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, constant.Telebirr)
	if err != nil {
		return nil, err
	}
	_, Ok, err := u.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        paymentIntent.MerchantID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return nil, err
	}
	if Ok {
		account, err := u.accounting.GetAccount(ctx, paymentIntent.MerchantID)
		if err != nil {
			return nil, err
		}
		sc.MerchantProviderAccount = account.TelebirrAccountIn
	}
	promise.PushJob(ctx, u.logger, promise.RetryParams{
		InitialInterval:     time.Second * 2,
		RandomizationFactor: 0,
		Multiplier:          5,
		MaxInterval:         time.Second * 15,
		MaxElapsedTime:      time.Minute * 20,
	},
		promise.Job[*etswitch.GetStatusResponse]{
			Name: fmt.Sprintf("query order status:%v", sc.UniqueRefNo),
			Operation: func(ctx context.Context) (*etswitch.GetStatusResponse, error) {
				res, err := u.etswitch.GetOrderStatus(ctx, etswitch.GetStatusRequest{
					MDOrderID: sc.UniqueRefNo,
				})
				if err != nil {
					return nil, err
				}
				if res.OrderStatus == 1 || res.OrderStatus == 0 {
					err := errors.ErrEtSwitchClient.New("order is not done")
					u.logger.Error(ctx, "order is not done")
					return nil, err
				} else if res.ErrorCode != "0" {
					sc.PaymentSucceeded = constant.StatusBoolNO
					sc.ReasonFailed = res.ErrorMessage
				}

				return res, nil
			},
			OnSuccess: func(ctx context.Context, _ *etswitch.GetStatusResponse) error {
				if sc.PaymentSucceeded == constant.StatusBoolYes {
					if _, err := u.userSubscriptionPersistance.CreateUserMandate(ctx, dto.Mandate{
						PaymentMethodID:          subscriptionMethod.ID,
						PaymentProviderMandateID: res.RecurrenceID,
						Status:                   constant.StatusActive,
					}); err != nil {
						return err
					}
				}

				_, err := u.ConfirmUserSubscriptionPaymentCallBack(ctx, sc)
				return err
			},
			OnFailure: func(ctx context.Context, err error) error {
				sc.ReasonFailed = err.Error()
				sc.PaymentSucceeded = constant.StatusBoolNO
				_, err = u.ConfirmUserSubscriptionPaymentCallBack(ctx, sc)
				return err
			},
		})

	return map[string]string{"url": res.FormURL}, nil
}

func (u *userSubscription) InitiateRecurringPaymentsWithETSwitch(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	mandate dto.Mandate,
	_ *state.EtSwitchConfig,
) {
	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                paymentIntent,
		PaymentMethodName:      constant.EtSwitch,
		PaymentProviderAccount: u.accountingParams.EtSwitchCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}
	paymentMethod, err := u.paymentMethodPersistance.GetPaymentMethodByDetail(ctx, constant.Telebirr)
	if err != nil {
		return
	}
	_, Ok, err := u.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        paymentIntent.MerchantID,
		PaymentMethodID:   paymentMethod.ID,
		PaymentMethodName: paymentMethod.Name,
	})
	if err != nil {
		return
	}
	if Ok {
		account, err := u.accounting.GetAccount(ctx, paymentIntent.MerchantID)
		if err != nil {
			return
		}
		sc.MerchantProviderAccount = account.TelebirrAccountIn
	}

	promise.PushJob(ctx, u.logger, promise.RetryParams{
		InitialInterval:     time.Second * 2,
		RandomizationFactor: 0,
		Multiplier:          5,
		MaxInterval:         time.Second * 10,
		MaxElapsedTime:      time.Minute * 5,
	},
		promise.Job[*etswitch.RecurResponse]{
			Name: fmt.Sprintf("recurrent payment:%v", paymentIntent.ID),
			Operation: func(ctx context.Context) (*etswitch.RecurResponse, error) {
				return u.etswitch.RequestPayment(ctx, mandate.PaymentProviderMandateID)
			},
			OnSuccess: func(ctx context.Context, _ *etswitch.RecurResponse) error {
				tr, err := u.etswitch.GetMdOrder(ctx, mandate.PaymentProviderMandateID)
				if err != nil {
					return err
				}

				sc.UniqueRefNo = tr.MdOrder
				_, err = u.ConfirmUserSubscriptionPaymentCallBack(ctx, sc)
				return err
			},
			OnFailure: func(ctx context.Context, err error) error {
				sc.ReasonFailed = err.Error()
				sc.PaymentSucceeded = constant.StatusBoolNO
				_, err = u.ConfirmUserSubscriptionPaymentCallBack(ctx, sc)
				return err
			},
		})
}

func (u *userSubscription) etSwitchCancelUserSubscription(
	ctx context.Context,
	uspm *dto.UserSubscriptionPaymentMethod,
) error {
	mandate, err := u.userSubscriptionPersistance.GetUserMandateBySubscriptionPaymnetMethodID(ctx,
		uspm.ID)
	if err != nil {
		return err
	}

	if mandate.PaymentProviderMandateID == "" {
		err = errors.ErrUnableToGet.New("unable to cancel user subscription")
		u.logger.Error(ctx, "unable to cancel user subscription", zap.Any("user-mandate-id", mandate.ID), zap.Error(err))
		return err
	}
	if err := u.etswitch.Cancel(ctx, mandate.PaymentProviderMandateID); err != nil {
		return err
	}

	if _, err = u.userSubscriptionPersistance.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     uspm.ID,
			Status: constant.StatusCancelled,
		}); err != nil {
		return err
	}

	_, err = u.userSubscriptionPersistance.UpdateUserMandateStatus(ctx, dto.UpdateUserMandateStatusParams{
		ID:     mandate.ID,
		Status: constant.StatusCancelled,
	})

	return err
}
