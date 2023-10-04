package usersubscription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"go.uber.org/zap"
)

func (s *userSubscription) InitiateRecurringPayment(ctx context.Context) {
	usersubscriptions, err := s.userSubscriptionPersistance.GetActiveUserSubscriptions(ctx)
	if err != nil {
		s.logger.Warn(ctx, "Recurring Payment Not proceeding")
	}
	for i := 0; i < len(usersubscriptions); i++ {
		currentGraceperiodInterval := time.Since(usersubscriptions[i].NextPaymentExpected).Hours()
		expectedGracePeriodInterval, err := utils.ParseMixedDuration(usersubscriptions[i].Price.GracePeriod)
		if err != nil {
			s.logger.Warn(ctx, "failed to parse grace period")
			continue
		}
		if currentGraceperiodInterval > expectedGracePeriodInterval.Hours() &&
			usersubscriptions[i].Status == constant.StatusActive {
			_, err = s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
				ID:     usersubscriptions[i].ID,
				Status: constant.StatusPassDue,
			})
			if err != nil {
				continue
			}
			err = s.AddCancelUserSubscriptionWebhook(ctx, usersubscriptions[i].ID)
			if err != nil {
				s.logger.Warn(ctx, "error during generating cancel user subscription")
			}
		}
		if usersubscriptions[i].CancelAtPeriodEnd == constant.StatusBoolYes {
			_, err := s.userSubscriptionPersistance.UpdateUserSubscription(ctx, dto.UserSubscription{
				ID:     usersubscriptions[i].ID,
				Status: constant.StatusCancelled,
			})
			if err != nil {
				continue
			}

			err = s.AddCancelUserSubscriptionWebhook(ctx, usersubscriptions[i].ID)
			if err != nil {
				s.logger.Warn(ctx, "error adding cancel event for user subscription")
				continue
			}

			continue
		}
		userSubscriptionMethod, err := s.userSubscriptionPersistance.GetUserSubscriptionMethodByUserSubIDandStatus(ctx,
			dto.GetusersubscriptionMethodsParams{
				UserSubscriptionID: usersubscriptions[i].ID,
				Status:             constant.StatusActive,
			})
		if err != nil {
			continue
		}
		paymentMethods, err := s.paymentMethodPersistance.GetPaymentMethodByID(
			ctx, userSubscriptionMethod.PaymentMethodID)
		if err != nil {
			continue
		}

		// TODO: check if paymentInitiation require is true
		if paymentMethods.RequirePaymentInitiation != constant.StatusBoolYes {
			s.logger.Info(ctx, "it does not require paymentInitiation")
			continue
		}

		product, err := s.productPersistance.GetProductByID(ctx, usersubscriptions[i].Price.ProductID,
			usersubscriptions[i].Customer.MerchantID)
		if err != nil {
			continue
		}

		paymentIntent, err := s.paymentIntent.CreatePaymentIntent(ctx, dto.CreatePaymentIntent{
			ThirdPartyPaymentID:      usersubscriptions[i].ThirdPartyID,
			UserSubscriptionMethodID: userSubscriptionMethod.ID,
			PaymentType:              string(constant.PaymentTypeRecurring),
			Amount:                   usersubscriptions[i].Price.Amount,
			CurrencyID:               usersubscriptions[i].Price.CurrencyID,
			CallBackURL:              usersubscriptions[i].CallBackURL,
			ReturnURL:                usersubscriptions[i].ReturnURL,
			BranchID:                 product.BranchID,
			CustomerID:               usersubscriptions[i].Customer.ID,
			SplitBill:                constant.StatusBoolNO,
			StatusCode:               string(constant.StatusProcessing),
			Extra:                    usersubscriptions[i].Extra,
			MerchantID:               product.MerchantID,
		})
		if err != nil {
			continue
		}
		mandate, err := s.userSubscriptionPersistance.GetUserMandateBySubscriptionPaymnetMethodID(ctx,
			userSubscriptionMethod.ID)
		if err != nil {
			continue
		}
		if paymentMethods.Name == constant.Telebirr {
			param := telebirr.DDMInitTransDDMRequest{
				ID:         paymentIntent.ID,                  // make this payment intent ID
				PayerRefNo: mandate.PayerRefID.String(),       // mandate payerRefNumber
				Amount:     usersubscriptions[i].Price.Amount, // user subscription amount
				Remark:     usersubscriptions[i].Remark,       // user subscription remark
			}

			promise.ExecuteRoutine(ctx, promise.Routine{
				Name: paymentIntent.ID.String(),
				Operation: func(ctx context.Context, log logit.Logger) {
					_, err = s.telebirrPlatform.InitTransDDMRequest(ctx, param)
					if err != nil {
						if _, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
							ID:           paymentIntent.ID,
							StatusCode:   string(constant.StatusFailed),
							ReasonFailed: err.Error(),
						}); err != nil {
							log.Error(ctx, "unsuccessful update of payment intent")
						}
						log.Error(ctx, "unsuccessful sending inittransaction to telebirr")
					}
				},
				OnCancelled: func(ctx context.Context, log logit.Logger) {
					_, err := s.paymentIntent.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
						ID:           paymentIntent.ID,
						StatusCode:   string(constant.StatusFailed),
						ReasonFailed: "job cancelled",
					})
					if err != nil {
						log.Error(ctx, "unsuccessful update of payment intent")
					}
				},
			}, s.logger)
		}
	}
}
func (s *userSubscription) CancelUserSubscriptionWithStatusCancelling(ctx context.Context) {
	usersubscriptions, err := s.userSubscriptionPersistance.GetUserSubscriptionsWithStatusCancelling(ctx)
	if err != nil {
		s.logger.Warn(ctx, "Cancellation cron Not proceeding")
	}
	for i := 0; i < len(usersubscriptions); i++ {
		subscriptionTodelet := usersubscriptions[i]
		promise.ExecuteRoutine(ctx, promise.Routine{
			Name: subscriptionTodelet.ID.String(),
			Operation: func(ctx context.Context, log logit.Logger) {
				_, err := s.CancelUserSubscriptionByID(ctx, subscriptionTodelet, dto.CancellationDetailsFromUser{
					Feedback: "subscription cancellation for user subscriptions with status cancelling",
					Reason:   "cancelled user subscription on product,price and merchant deletion",
				})
				if err != nil {
					log.Error(ctx, "error cancelling user subscription",
						zap.Error(err), zap.String("user-subscription-id",
							subscriptionTodelet.ID.String()))
				}
			},
			OnCancelled: func(ctx context.Context, log logit.Logger) {
				s.logger.Warn(ctx, "cancel operation failed", zap.String("subscription-id", subscriptionTodelet.ID.String()))
			},
		}, s.logger)
	}
}
