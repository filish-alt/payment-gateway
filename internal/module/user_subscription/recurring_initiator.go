package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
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

		var providerCut decimal.Decimal
		var providerConfig any

		switch paymentMethod.Name {
		case constant.Telebirr:
			providerCut = decimal.NewFromInt(s.teleBirrConfig.RecurringCut)
			providerConfig = &s.teleBirrConfig
		case constant.EtSwitch:
			providerCut = decimal.NewFromInt(s.etSwitchConfig.RecurringCut)
			providerConfig = &s.etSwitchConfig
		case constant.Airtime:
			providerCut = decimal.NewFromInt(s.airtimeConfig.RecurringCut)
			providerConfig = &s.airtimeConfig
		}

		paymentProviderConfig, ok, err := s.paymentProvider.CheckPaymentProvider(ctx, dto.CheckMerchantProviderConfig{
			MerchantID:        subscription.Customer.MerchantID,
			PaymentMethodID:   paymentMethod.ID,
			PaymentMethodName: paymentMethod.Name,
		})
		if err != nil {
			continue
		}

		if ok {
			switch paymentMethod.Name {
			case constant.Telebirr:
				providerConfig, ok = paymentProviderConfig.Config.(*state.TLConfig)
			case constant.EtSwitch:
				providerConfig, ok = paymentProviderConfig.Config.(*state.EtSwitchConfig)
			case constant.Airtime:
				providerConfig, ok = paymentProviderConfig.Config.(*state.AirtimeConfig)
			}

			if !ok {
				s.logger.Error(ctx,
					"invalid payment provider configuration",
					zap.String("payment_method", string(paymentMethod.Name)),
					zap.String("merchant_id", subscription.Customer.MerchantID.String()),
					zap.Error(err),
				)
				continue
			}

			switch c := providerConfig.(type) {
			case *state.TLConfig:
				providerCut = decimal.NewFromInt(c.RecurringCut)
			case *state.EtSwitchConfig:
				providerCut = decimal.NewFromInt(c.RecurringCut)
			case *state.AirtimeConfig:
				providerCut = decimal.NewFromInt(c.RecurringCut)
			default:
				s.logger.Error(ctx, "Unknown provider configuration type")
				continue
			}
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
			s.InitiateRecurringPaymentsWithETSwitch(ctx, *paymentIntent, c, ok)
		case *state.AirtimeConfig:
			s.InitiateRecurringPaymentsWithAirtime(ctx, subscription,
				*paymentIntent, c, ok)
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
	}
}
