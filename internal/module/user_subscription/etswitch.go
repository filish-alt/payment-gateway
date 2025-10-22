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

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (u *userSubscription) etSwitchCheckout(
	ctx context.Context,
	subscriptionMethod dto.UserSubscriptionPaymentMethod,
	subscription dto.UserSubscription,
	// flat discount value
	_ decimal.Decimal,
) (*dto.SubscriptionProcessResponse, error) {
	u.logger.Info(ctx, "Checkout subscription with et switch",
		zap.Any("Subscription Data:", subscription))

	merchant, err := u.merchantPersistence.GetMerchantByID(ctx, subscription.Customer.MerchantID)
	if err != nil {
		return nil, err
	}

	paymentProviderConfig := &u.etSwitchConfig

	paymentConfig, Ok, err := u.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        merchant.ID,
		PaymentMethodID:   subscriptionMethod.PaymentMethodID,
		PaymentMethodName: constant.EtSwitch,
	})
	if err != nil {
		return nil, err
	}

	if Ok {
		paymentProviderConfig, Ok = paymentConfig.Config.(*state.EtSwitchConfig)
		if !Ok {
			err = errors.ErrBadRequest.New("invalid payment provider configuration")
			u.logger.Error(ctx,
				"invalid payment provider configuration",
				zap.String("payment_method", string(constant.EtSwitch)),
				zap.String("merchant_id", merchant.ID.String()),
				zap.Error(err),
			)

			return nil, err
		}
	}

	// Check service health before making external API calls
	if err := u.checkServiceHealth(ctx,
		paymentProviderConfig.BaseURL+
			paymentProviderConfig.RegisterOrderPath); err != nil {
		return nil, err
	}

	hash, err := utils.GenerateHash("1234567890"+utils.GenerateTimestamp(subscriptionMethod.CreatedAt), 12)
	if err != nil {
		return nil, err
	}

	config, err := u.config.GetConfig(ctx)
	if err != nil {
		return nil, err
	}

	serviceFee := config.ServiceFee
	if !merchant.ServiceFee.IsZero() {
		serviceFee = merchant.ServiceFee
	}

	surCharge := decimal.Zero
	if subscription.Price.SurchargeMerchant == constant.StatusBoolNO {
		surCharge = subscription.Price.Amount.
			Mul(serviceFee.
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
		return nil, err
	}

	wallet, err := u.wallet.GetPrimaryWalletByMerchantID(ctx, subscription.Customer.MerchantID)
	if err != nil {
		return nil, err
	}

	// Generate unique bill reference
	ref, err := utils.GenerateHash(uuid.NewString()+subscriptionMethod.ID.String()+time.Now().String(), 8)
	if err != nil {
		u.logger.Error(ctx, "failed to generate payment reference", zap.Error(err))
		return nil, errors.ErrInternalServerError.Wrap(err, "failed to generate payment reference")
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
		ProviderCut:              decimal.NewFromInt(paymentProviderConfig.RecurringCut),
		WalletID:                 wallet.ID,
		BillRefNO:                ref,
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

	if Ok {
		account, _, err := u.accounting.GetAccount(ctx, paymentIntent.MerchantID, "")
		if err != nil {
			return nil, err
		}

		sc.MerchantProviderAccount = account.EtswitchAccountIn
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
					if _, err := u.userSubscriptionPersistence.CreateUserMandate(ctx, dto.Mandate{
						PaymentMethodID:          subscriptionMethod.ID,
						PaymentProviderMandateID: res.RecurrenceID,
						Status:                   constant.StatusActive,
					}); err != nil {
						return err
					}
				}

				_, err := u.ConfirmUserSubscriptionPaymentCallBack(ctx, sc, paymentProviderConfig, Ok)

				return err
			},
			OnFailure: func(ctx context.Context, err error) error {
				sc.ReasonFailed = err.Error()
				sc.PaymentSucceeded = constant.StatusBoolNO
				_, err = u.ConfirmUserSubscriptionPaymentCallBack(ctx, sc, paymentProviderConfig, Ok)

				return err
			},
		})

	// Create standardized response for ETSwitch subscription checkout
	response := &dto.SubscriptionProcessResponse{
		SubscriptionID: subscription.ID,
		Type:           constant.SubscriptionResponseTypeRedirect,
		RedirectURL:    &res.FormURL,
		Message:        "Please complete your subscription setup on ETSwitch's secure page",
		ProviderData:   res,
		Success:        true,
	}

	u.logger.Info(ctx, "ETSwitch subscription checkout completed",
		zap.String("subscription_id", subscription.ID.String()),
		zap.String("provider", "etswitch"),
		zap.String("response_type", string(response.Type)),
		zap.Bool("success", response.Success))

	return response, nil
}

func (u *userSubscription) InitiateRecurringPaymentsWithETSwitch(
	ctx context.Context,
	paymentIntent dto.PaymentIntent,
	config *state.EtSwitchConfig,
	custom bool,
	logger logit.Logger,
) {
	mandate, err := u.userSubscriptionPersistence.GetUserMandateBySubscriptionPaymnetMethodID(ctx,
		paymentIntent.UserSubscriptionMethodID)
	if err != nil {
		return
	}

	sc := dto.SubscriptionPaymentConfirmation{
		Payment:                paymentIntent,
		PaymentMethodName:      constant.EtSwitch,
		PaymentProviderAccount: u.accountingParams.EtSwitchCashInAccount,
		PaymentSucceeded:       constant.StatusBoolYes,
		TransTime:              time.Now().Format(time.RFC3339),
	}

	if custom {
		account, _, err := u.accounting.GetAccount(ctx, paymentIntent.MerchantID, "")
		if err != nil {
			return
		}

		sc.MerchantProviderAccount = account.EtswitchAccountIn
	}

	promise.PushJob(ctx, logger, promise.RetryParams{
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
				_, err = u.ConfirmUserSubscriptionPaymentCallBack(ctx, sc, config, custom)

				return err
			},
			OnFailure: func(ctx context.Context, err error) error {
				sc.ReasonFailed = err.Error()
				sc.PaymentSucceeded = constant.StatusBoolNO
				_, err = u.ConfirmUserSubscriptionPaymentCallBack(ctx, sc, config, custom)

				return err
			},
		})
}

func (u *userSubscription) etSwitchCancelUserSubscription(
	ctx context.Context,
	uspm *dto.UserSubscriptionPaymentMethod,
	config *state.EtSwitchConfig,
) error {
	mandate, err := u.userSubscriptionPersistence.GetUserMandateBySubscriptionPaymnetMethodID(ctx,
		uspm.ID)
	if err != nil {
		return err
	}

	if mandate.PaymentProviderMandateID == "" {
		err = errors.ErrUnableToGet.New("unable to cancel user subscription")
		u.logger.Error(ctx, "unable to cancel user subscription", zap.Any("user-mandate-id", mandate.ID), zap.Error(err))

		return err
	}

	if err := u.etswitch.Cancel(ctx, mandate.PaymentProviderMandateID, config); err != nil {
		return err
	}

	if _, err = u.userSubscriptionPersistence.UpdateUserSubscriptionPaymentMethod(ctx,
		dto.UpdateUserSubscriptionMethodsParams{
			ID:     uspm.ID,
			Status: constant.StatusCanceled,
		}); err != nil {
		return err
	}

	_, err = u.userSubscriptionPersistence.UpdateUserMandate(ctx, dto.UpdateUserMandateParams{
		ID:     mandate.ID,
		Status: constant.StatusCanceled,
	})

	return err
}
