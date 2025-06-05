package usersubscription

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (s *userSubscription) InitiateRecurringPayment(ctx context.Context) {
	userSubscriptions, err := s.userSubscriptionPersistence.GetActiveUserSubscriptions(ctx)
	if err != nil {
		s.logger.Error(ctx, "Recurring Payment Not proceeding")
		return
	}

	for i := range userSubscriptions {
		subscription := userSubscriptions[i]

		currentGracePeriodInterval := time.Since(subscription.NextPaymentExpected).Hours()
		expectedGracePeriodInterval, err := utils.ParseMixedDuration(subscription.Price.GracePeriod)
		if err != nil {
			s.logger.Error(ctx, "failed to parse grace period")
			continue
		}
		if currentGracePeriodInterval > expectedGracePeriodInterval.Hours() &&
			subscription.Status == constant.StatusActive {
			s.handleSubscriptionStatusAndWebhook(ctx, subscription.ID, constant.StatusPassDue)
		}

		userSubscriptionPaymentMethod, err := s.userSubscriptionPersistence.GetUserSubscriptionMethodByUserSubIDandStatus(ctx,
			dto.GetusersubscriptionMethodsParams{
				UserSubscriptionID: subscription.ID,
				Status:             constant.StatusActive,
			})
		if err != nil {
			continue
		}

		paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByID(
			ctx, userSubscriptionPaymentMethod.PaymentMethodID)
		if err != nil {
			continue
		}

		if paymentMethod.RequirePaymentInitiation != constant.StatusBoolYes {
			s.logger.Info(ctx, "it does not require paymentInitiation")
			continue
		}

		product, err := s.productPersistence.GetProductByID(ctx, subscription.Price.ProductID,
			subscription.Customer.MerchantID)
		if err != nil {
			continue
		}

		config, err := s.config.GetConfig(ctx)
		if err != nil {
			continue
		}
		merchant, err := s.merchantPersistence.GetMerchantByID(ctx, product.MerchantID)
		if err != nil {
			s.logger.Warn(ctx, err.Error(), zap.Error(err))
			continue
		}
		serviceFee := config.ServiceFee
		if !merchant.ServiceFee.IsZero() {
			serviceFee = merchant.ServiceFee
		}
		surCharge := decimal.Zero
		if subscription.Price.SurchargeMerchant == constant.StatusBoolNO {
			surCharge =
				subscription.Price.Amount.
					Mul(serviceFee.
						Div(decimal.NewFromInt(100)),
					)
		}

		providerConfig, providerCut, custome, err := s.getProviderConfig(ctx,
			paymentMethod.Name,
			paymentMethod.ID,
			subscription.Customer.MerchantID)
		if err != nil {
			s.logger.Error(ctx, "failed to get provider config for mandate cancellation",
				zap.Error(err),
				zap.String("payment-provider", string(paymentMethod.Name)),
				zap.String("uspm-id", userSubscriptionPaymentMethod.ID.String()))
			return
		}

		wallet, err := s.wallet.GetPrimaryWalletByMerchantID(ctx, subscription.Customer.MerchantID)
		if err != nil {
			continue
		}

		paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ThirdPartyPaymentID:      subscription.ThirdPartyID,
			UserSubscriptionMethodID: userSubscriptionPaymentMethod.ID,
			PaymentType:              constant.PaymentTypeRecurring,
			Amount:                   subscription.Price.Amount.Add(surCharge),
			CurrencyID:               subscription.Price.CurrencyID,
			CallBackURL:              subscription.CallBackURL,
			ReturnURL:                subscription.ReturnURL,
			BranchID:                 product.BranchID,
			CustomerID:               subscription.Customer.ID,
			SplitBill:                constant.StatusBoolNO,
			Status:                   constant.StatusProcessing,
			Extra:                    subscription.Extra,
			MerchantID:               product.MerchantID,
			ConfigVersion:            config.Version,
			ProviderCut:              providerCut,
			Description:              subscription.Price.Description,
			WalletID:                 wallet.ID,
		})
		if err != nil {
			continue
		}

		switch c := providerConfig.(type) {
		case *state.TLConfig:
			s.InitiateRecurringPaymentsWithTeleBirr(ctx,
				*paymentIntent,
				subscription,
				c,
			)
		case *state.EtSwitchConfig:
			s.InitiateRecurringPaymentsWithETSwitch(ctx, *paymentIntent, c, custome)
		case *state.AirtimeConfig:
			s.InitiateRecurringPaymentsWithAirtime(ctx, subscription,
				*paymentIntent, c, custome)
		default:
			s.logger.Error(ctx, "unsupported payment provider", zap.String("payment-method", string(paymentMethod.Name)))
			continue
		}
	}
}

func (s *userSubscription) handleSubscriptionStatusAndWebhook(
	ctx context.Context,
	subscriptionID uuid.UUID,
	status constant.Status,
) {
	us, err := s.userSubscriptionPersistence.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:     subscriptionID,
		Status: status,
	})
	if err != nil {
		return
	}

	cbs := s.TranslateSubscriptionStatus(us)
	if err := s.HandleCancelCallback(ctx, dto.CreateCallbackParams{
		URL:                us.CallBackURL,
		Method:             constant.MethodPost,
		PaymentType:        constant.PaymentTypeCancel,
		Status:             constant.StatusProcessing,
		CallBackAction:     cbs.Type,
		Source:             cbs.Source,
		MerchantID:         us.Customer.MerchantID,
		UserSubscriptionID: us.ID,
		//Todo: add payment provider
		Locked: constant.StatusBoolYes,
	}); err != nil {
		return
	}
}

func (s *userSubscription) CancelUserSubscriptionWithStatusCancelling(ctx context.Context) {
	userSubscriptions, err := s.userSubscriptionPersistence.GetCancellingUserSubscriptions(ctx)
	if err != nil {
		s.logger.Error(ctx, "Cancellation cron Not proceeding")
		return
	}

	for i := range userSubscriptions {
		subscription := userSubscriptions[i]

		promise.ExecuteRoutine(ctx, promise.Routine{
			Name: subscription.ID.String(),
			Operation: func(ctx context.Context, log logit.Logger) {
				_, err := s.CancelUserSubscriptionByID(ctx, subscription, dto.FeedBack{
					Feedback: "Subscription cancellation for user subscriptions with status cancelling",
					Reason:   "Cancelled user subscription on product, price, and merchant deletion",
				})
				if err != nil {
					log.Error(ctx,
						"error cancelling user subscription",
						zap.Error(err),
						zap.String("user-subscription-id", subscription.ID.String()),
					)
				}
			},
			OnCancelled: func(ctx context.Context, log logit.Logger) {
				log.Error(ctx, "cancel operation failed", zap.String("subscription-id", subscription.ID.String()))
			},
		}, s.logger)
	}
}
func (s *userSubscription) InitiateRecurringCancellSubscription(ctx context.Context) {
	uscancell, err := s.userSubscriptionPersistence.GetUserSubscriptionsToBeCancelled(ctx)
	if err != nil {
		s.logger.Error(ctx, "Recurring Payment to cancel Not proceeding")
		return
	}
	for _, subscription := range uscancell {
		s.handleSubscriptionStatusAndWebhook(ctx, subscription.ID, constant.StatusCancelled)
	}
}
func (s *userSubscription) ExpireSubscription(ctx context.Context) {
	err := s.userSubscriptionPersistence.ExpireSubscription(
		ctx,
		s.cleanUp.ExpiredSubscriptions.UpperLimit,
		s.cleanUp.ExpiredSubscriptions.LowerLimit)
	if err != nil {
		s.logger.Error(ctx, "expiring subscription failed", zap.Error(err))
		return
	}
}

func (s *userSubscription) CleanUpExpiredMandates(ctx context.Context) {
	mandates, err := s.userSubscriptionPersistence.GetExpiredMandates(ctx)
	if err != nil {
		s.logger.Error(ctx, "cleaning up expired mandates failed", zap.Error(err))
		return
	}

	for _, m := range mandates {
		paymentMethod, err := s.paymentMethodPersistence.GetPaymentMethodByID(ctx,
			m.UserSubscriptionPaymentMethod.PaymentMethodID)
		if err != nil {
			continue
		}

		if m.UserSubscriptionStatus != constant.StatusExpired ||
			m.UserSubscriptionPaymentMethod.Status != constant.StatusFailed {
			s.logger.Error(ctx, "subscription or payment method status not valid for mandate cancellation",
				zap.String("mandate-id", m.ID.String()),
				zap.String("user-subscription-status", string(m.UserSubscriptionStatus)),
				zap.String("payment-method-status", string(m.UserSubscriptionPaymentMethod.Status)),
			)
			continue
		}

		if err := s.cancelMandate(ctx,
			paymentMethod.Name,
			paymentMethod.ID,
			m.UserSubscriptionPaymentMethod.ID,
			m.Customer.MerchantID,
			m.Customer.PhoneNumber); err != nil {
			s.logger.Error(ctx, "cancelling mandate failed",
				zap.Error(err),
				zap.String("mandate-id", m.ID.String()),
				zap.String("payment-method-id", m.UserSubscriptionPaymentMethod.PaymentMethodID.String()),
			)
			continue
		}
	}
}

func (s *userSubscription) cancelMandate(ctx context.Context,
	paymentProviderName constant.PaymentProvider,
	paymentProviderID,
	uspmID,
	merchantID uuid.UUID,
	phoneNumber string) (err error) {

	config, _, _, err := s.getProviderConfig(ctx, paymentProviderName, paymentProviderID, merchantID)
	if err != nil {
		s.logger.Error(ctx, "failed to get provider config for mandate cancellation",
			zap.Error(err),
			zap.String("payment-provider", string(paymentProviderName)),
			zap.String("uspm-id", uspmID.String()))
		return err
	}

	var providerErr error
	switch c := config.(type) {
	case *state.TLConfig:
		providerErr = s.telebirrCancelUserSubscription(ctx, &dto.UserSubscriptionPaymentMethod{
			ID: uspmID,
		}, dto.UserSubscription{
			Customer: dto.Customer{
				PhoneNumber: phoneNumber,
				MerchantID:  merchantID,
			},
		}, c)
	case *state.EnatBankConfig:
		providerErr = s.enatBankCancelUserSubscription(ctx, &dto.UserSubscriptionPaymentMethod{
			ID: uspmID,
		}, dto.UserSubscription{
			Customer: dto.Customer{
				PhoneNumber: phoneNumber,
				MerchantID:  merchantID,
			},
		}, dto.FeedBack{Feedback: "subscription expired", Reason: "expired"}, c)
	case *state.EtSwitchConfig:
		providerErr = s.etSwitchCancelUserSubscription(ctx, &dto.UserSubscriptionPaymentMethod{
			ID: uspmID,
		}, c)
	default:
		s.logger.Error(ctx, "unsupported provider for mandate cancellation",
			zap.String("payment-provider", string(paymentProviderName)),
			zap.String("uspm-id", uspmID.String()))
		return errors.ErrBadRequest.New("unsupported payment provider for mandate cancellation")
	}

	if providerErr != nil {
		s.logger.Error(ctx, "failed to cancel mandate with provider",
			zap.Error(providerErr),
			zap.String("payment-provider", string(paymentProviderName)),
			zap.String("uspm-id", uspmID.String()))
		return providerErr
	}

	return nil
}

func (s *userSubscription) getProviderConfig(ctx context.Context,
	paymentProviderName constant.PaymentProvider,
	paymentProviderID,
	merchantID uuid.UUID) (any, decimal.Decimal, bool, error) {

	paymentProviderConfig,
		customConfigExists,
		err := s.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
		MerchantID:        merchantID,
		PaymentMethodID:   paymentProviderID,
		PaymentMethodName: paymentProviderName,
	})
	if err != nil {
		return nil, decimal.Zero, false, err
	}

	if customConfigExists {
		conf, cut, err := s.handleCustomProviderConfig(paymentProviderConfig, paymentProviderName)
		return conf, cut, true, err
	}

	conf, cut, err := s.handleDefaultProviderConfig(paymentProviderName)
	return conf, cut, false, err
}

func (s *userSubscription) handleDefaultProviderConfig(
	providerName constant.PaymentProvider,
) (any, decimal.Decimal, error) {
	switch providerName {
	case constant.Telebirr:
		return &s.teleBirrConfig, decimal.NewFromInt(s.teleBirrConfig.RecurringCut), nil
	case constant.EtSwitch:
		return &s.etSwitchConfig, decimal.NewFromInt(s.etSwitchConfig.RecurringCut), nil
	case constant.Airtime:
		return &s.airtimeConfig, decimal.NewFromInt(s.airtimeConfig.RecurringCut), nil
	default:
		return nil, decimal.Zero, fmt.Errorf("unsupported provider")
	}
}

func (s *userSubscription) handleCustomProviderConfig(
	config *dto.PaymentProviderConfig,
	providerName constant.PaymentProvider) (any, decimal.Decimal, error) {
	var providerCut decimal.Decimal
	var providerConfig any

	switch providerName {
	case constant.Telebirr:
		if c, ok := config.Config.(*state.TLConfig); ok {
			providerConfig = c
			providerCut = decimal.NewFromInt(c.RecurringCut)
		}
	case constant.EtSwitch:
		if c, ok := config.Config.(*state.EtSwitchConfig); ok {
			providerConfig = c
			providerCut = decimal.NewFromInt(c.RecurringCut)
		}
	case constant.Airtime:
		if c, ok := config.Config.(*state.AirtimeConfig); ok {
			providerConfig = c
			providerCut = decimal.NewFromInt(c.RecurringCut)
		}
	}

	if providerConfig == nil {
		return nil, decimal.Zero, fmt.Errorf("invalid payment provider configuration")
	}
	return providerConfig, providerCut, nil
}
