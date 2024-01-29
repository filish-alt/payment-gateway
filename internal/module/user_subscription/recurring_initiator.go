package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	paymentproviderconfig "paymentgateway/internal/constant/model/dto/BankIntegration/paymentProviderConfig"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

func (s *userSubscription) InitiateRecurringPayment(ctx context.Context) {
	userSubscriptions, err := s.userSubscriptionPersistance.GetActiveUserSubscriptions(ctx)
	if err != nil {
		s.logger.Error(ctx, "Recurring Payment Not proceeding")
	}
	for i := range userSubscriptions {
		subscription := userSubscriptions[i]

		currentGraceperiodInterval := time.Since(subscription.NextPaymentExpected).Hours()
		expectedGracePeriodInterval, err := utils.ParseMixedDuration(subscription.Price.GracePeriod)
		if err != nil {
			s.logger.Error(ctx, "failed to parse grace period")
			continue
		}

		if currentGraceperiodInterval > expectedGracePeriodInterval.Hours() &&
			subscription.Status == constant.StatusActive {
			s.handleSubscriptionStatusAndWebhook(ctx, subscription.ID, constant.StatusPassDue)
		}

		userSubscriptionPaymentMethod, err := s.userSubscriptionPersistance.GetUserSubscriptionMethodByUserSubIDandStatus(ctx,
			dto.GetusersubscriptionMethodsParams{
				UserSubscriptionID: subscription.ID,
				Status:             constant.StatusActive,
			})
		if err != nil {
			continue
		}

		paymentMethod, err := s.paymentMethodPersistance.GetPaymentMethodByID(
			ctx, userSubscriptionPaymentMethod.PaymentMethodID)
		if err != nil {
			continue
		}

		if paymentMethod.RequirePaymentInitiation != constant.StatusBoolYes {
			s.logger.Info(ctx, "it does not require paymentInitiation")
			continue
		}

		product, err := s.productPersistance.GetProductByID(ctx, subscription.Price.ProductID,
			subscription.Customer.MerchantID)
		if err != nil {
			continue
		}

		config, err := s.config.GetConfig(ctx)
		if err != nil {
			continue
		}

		surCharge := decimal.Zero
		if subscription.Price.SurchargeMerchant == constant.StatusBoolNO {
			surCharge =
				subscription.Price.Amount.
					Mul(config.ServiceFee.
						Div(decimal.NewFromInt(100)),
					)
		}
		tlconfig := s.teleBirrConfig
		tleconfig, Ok, err := s.paymentProvider.CheckPaymentProvider(ctx, paymentproviderconfig.CheckMerchantProviderConfig{
			MerchantID:      userSubscriptions[i].Customer.MerchantID,
			PaymentMethodID: paymentMethod.ID,
		})
		if err != nil {
			continue
		}
		//nolint:all
		if paymentMethod.Name == constant.Telebirr {
			var pconfig *telebirr.TLConfig
			if Ok {
				configCheck, Ok := tleconfig.Config.(telebirr.TLConfig)
				if Ok {
					pconfig = &configCheck
				} else {
					err = errors.ErrBadRequest.New(
						"invalid payment provider configuration")
					s.logger.Error(ctx, "invalid payment provider configuration",
						zap.Error(err))
				}
			}
			if pconfig != nil {
				tlconfig = *pconfig
			}
		}
		providerCut := decimal.Zero
		switch paymentMethod.Name {
		case constant.Telebirr:
			providerCut = decimal.NewFromInt(tlconfig.RecurringCut)
		case constant.EtSwitch:
			providerCut = decimal.NewFromInt(s.etSwitchConfig.RecurringCut)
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
		})
		if err != nil {
			continue
		}

		mandate, err := s.userSubscriptionPersistance.GetUserMandateBySubscriptionPaymnetMethodID(ctx,
			userSubscriptionPaymentMethod.ID)
		if err != nil {
			continue
		}
		switch paymentMethod.Name {
		case constant.Telebirr:
			s.InitiateRecurringPaymentsWithTeleBirr(ctx, *paymentIntent, *mandate, subscription, &tlconfig)
		case constant.EtSwitch:
			s.InitiateRecurringPaymentsWithETSwitch(ctx, *paymentIntent, *mandate)
		}
	}
}

func (s *userSubscription) handleSubscriptionStatusAndWebhook(
	ctx context.Context,
	subscriptionID uuid.UUID,
	status constant.Status,
) {
	_, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
		ID:     subscriptionID,
		Status: status,
	})
	if err != nil {
		return
	}

	err = s.AddCancelUserSubscriptionWebhook(ctx, subscriptionID)
	if err != nil {
		return
	}
}

func (s *userSubscription) CancelUserSubscriptionWithStatusCancelling(ctx context.Context) {
	userSubscriptions, err := s.userSubscriptionPersistance.GetCancellingUserSubscriptions(ctx)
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
				s.logger.Error(ctx, "cancel operation failed", zap.String("subscription-id", subscription.ID.String()))
			},
		}, s.logger)
	}
}
func (s *userSubscription) InitiateRecurringCancellSubscription(ctx context.Context) {
	uscancell, err := s.userSubscriptionPersistance.GetUserSubscriptionsToBeCancelled(ctx)
	if err != nil {
		s.logger.Error(ctx, "Recurring Payment to cancel Not proceeding")
	}
	for _, subscription := range uscancell {
		s.handleSubscriptionStatusAndWebhook(ctx, subscription.ID, constant.StatusCancelled)
	}
}
func (s *userSubscription) ExpireSubscription(ctx context.Context) {
	err := s.userSubscriptionPersistance.ExpireSubscription(
		ctx,
		s.cleanUp.ExpiredSubscriptions.UpperLimit,
		s.cleanUp.ExpiredSubscriptions.LowerLimit)
	if err != nil {
		s.logger.Error(ctx, "expiring subscription failed", zap.Error(err))
	}
}
