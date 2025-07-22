package callback

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *callback) ProcessCallBack(ctx context.Context, cb dto.CallBack) error {
	var (
		pd       *dto.PaymentIntent
		us       *dto.UserSubscription
		discount *dto.Discount
		err      error
	)

	m, err := s.merchantPersistance.GetMerchantKeyByMerchantID(ctx, cb.MerchantID)
	if err != nil {
		return err
	}

	switch cb.PaymentType {
	case constant.PaymentTypeOneTime, constant.PaymentTypeBiller:
		pd, err = s.paymentIntent.GetPaymentIntentDetail(ctx, cb.PaymentIntentID, uuid.Nil)
		if err != nil {
			return err
		}

		discount, err = s.getDiscount(ctx, pd.MerchantID, pd.DiscountID, uuid.Nil)

	case constant.PaymentTypeRecurring:
		pd, err = s.paymentIntent.GetPaymentIntentDetail(ctx, cb.PaymentIntentID, uuid.Nil)
		if err != nil {
			return err
		}

		us, err = s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
			ID: cb.UserSubscriptionID,
		})
		if err != nil {
			return err
		}

		discount, err = s.getDiscount(ctx, pd.Customer.MerchantID, us.DiscountID, us.Price.ID)

	case constant.PaymentTypeCancel:
		us, err = s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
			ID: cb.UserSubscriptionID,
		})
		if err != nil {
			return err
		}

	default:
		err := errors.ErrInternalServerError.New("unknown payment type")
		s.logger.Error(ctx, "unknown payment type",
			zap.Error(err),
			zap.String("payment-type", string(cb.PaymentType)))

		return err
	}

	if err != nil {
		return err
	}

	return s.handleWebhook(ctx, cb, m, pd, us, discount)
}

func (s *callback) getDiscount(ctx context.Context, merchantID, discountID, priceID uuid.UUID) (*dto.Discount, error) {
	if discountID == uuid.Nil {
		return &dto.Discount{}, nil
	}

	if priceID == uuid.Nil {
		return s.discount.GetDiscountByID(ctx, merchantID, discountID)
	}

	return s.discount.GetDiscountByPriceID(ctx, merchantID, discountID, priceID)
}

func (s *callback) handleWebhook(
	ctx context.Context,
	cb dto.CallBack,
	m *dto.MerchantKey,
	pd *dto.PaymentIntent,
	us *dto.UserSubscription,
	discount *dto.Discount,
) error {
	var customer *dto.Customer
	if pd != nil {
		customer = pd.Customer
	} else if us != nil {
		customer = &us.Customer
	}

	e, err := s.GenerateWebhookEvent(&cb, pd, us, discount, customer)
	if err != nil {
		return err
	}

	payload, err := json.Marshal(e)
	if err != nil {
		s.logger.Error(ctx, "error marshalling webhook event",
			zap.Error(errors.ErrInternalServerError.Wrap(err, "marshalling error")))

		return err
	}

	s.SendWebhookEvent(ctx, payload, cb, m)

	return nil
}
func (s *callback) GenerateWebhookEvent(
	cb *dto.CallBack,
	pi *dto.PaymentIntent,
	us *dto.UserSubscription,
	discount *dto.Discount,
	c *dto.Customer,
) (*dto.Event, error) {
	baseEvent := dto.Event{
		Source:      cb.Source,
		Type:        cb.CallBackAction,
		PaymentType: string(cb.PaymentType),
		ID:          cb.ID.String(),
		CreatedAt:   cb.CreatedAt,
		Livemode:    false, // TODO: determine live mode
	}

	if pi != nil {
		baseEvent.MerchantName = pi.Merchant.MerchantName
	}

	var payload dto.EventPayload

	switch cb.PaymentType {
	case constant.PaymentTypeOneTime, constant.PaymentTypeBiller:
		payload = s.buildStandardPayload(c, discount, pi, cb)
	case constant.PaymentTypeRecurring:
		payload = s.buildRecurringPayload(c, discount, pi, us, cb)
	case constant.PaymentTypeCancel:
		payload = s.buildCancellationPayload(c, us, cb)
	default:
		err := errors.ErrInternalServerError.New("unknown payment type")
		s.logger.Error(context.Background(), "unknown payment type",
			zap.Error(err),
			zap.String("payment-type", string(cb.PaymentType)))

		return nil, err
	}

	baseEvent.Data = payload

	return &baseEvent, nil
}

func (s *callback) buildStandardPayload(
	c *dto.Customer,
	discount *dto.Discount,
	pi *dto.PaymentIntent,
	cb *dto.CallBack,
) dto.EventPayload {
	return dto.EventPayload{
		Customer: c,
		Confirmation: &dto.Confirmation{
			ThirdPartyRefID:  pi.ThirdPartyPaymentID,
			PaymentIntentID:  pi.ID.String(),
			PaymentMethods:   []string{string(cb.PaymentProvider)},
			TransactionRefID: []string{cb.TransactionID.String()},
			Status:           string(pi.Status),
			Amount:           pi.Amount,
			PaidAt:           pi.UpdatedAt,
			CreatedAt:        pi.CreatedAt,
			Currency:         pi.Currency,
			ReasonFailed:     pi.ReasonFailed,
			Extra:            pi.Extra,
		},
		Discount: discount,
	}
}

func (s *callback) buildRecurringPayload(
	c *dto.Customer,
	discount *dto.Discount,
	pi *dto.PaymentIntent,
	us *dto.UserSubscription,
	cb *dto.CallBack,
) dto.EventPayload {
	payload := s.buildStandardPayload(c, discount, pi, cb)
	payload.Price = &us.Price
	payload.Confirmation.UserSubscriptionID = us.ID.String()

	return payload
}

func (s *callback) buildCancellationPayload(
	c *dto.Customer,
	us *dto.UserSubscription,
	cb *dto.CallBack,
) dto.EventPayload {
	return dto.EventPayload{
		Customer: c,
		Price:    &us.Price,
		Confirmation: &dto.Confirmation{
			ThirdPartyRefID:    us.ThirdPartyID,
			UserSubscriptionID: us.ID.String(),
			PaymentMethods:     []string{string(cb.PaymentProvider)},
			Status:             string(us.Status),
			Extra:              us.Extra,
		},
		CancellationDetails: &dto.CancellationDetails{
			CancelAt:          us.CancelledAt,
			CancelAtPeriodEnd: string(us.CancelAtPeriodEnd),
			CancellationDetails: dto.FeedBack{
				Feedback: us.CancellationDetail.Feedback,
				Reason:   us.CancellationDetail.Reason,
			},
		},
	}
}

func (s *callback) SendWebhookEvent(
	ctx context.Context,
	payload []byte,
	cb dto.CallBack,
	m *dto.MerchantKey) {
	promise.PushJobWithLimitedCount(ctx, s.logger, s.promiseConfig, promise.Job[*string]{
		Name: "send webhook event",
		Operation: func(ctx context.Context) (*string, error) {
			ht := time.Now()

			h, err := utils.GenerateEventHash(payload, m.WebhookSecret, ht)
			if err != nil {
				err := errors.ErrHashError.Wrap(err, "unable to create for the event")
				s.logger.Error(ctx, "error during writing payload to hmac", zap.Error(err))
				return nil, err
			}
			s.logger.Info(ctx, "webhook-event", zap.String("payload", string(payload)),
				zap.String("time", fmt.Sprintf("t=%d", ht.Unix())),
				zap.String("signature", h), zap.String("key", m.WebhookSecret))
			res, err := s.httpClinet.DoRequest(ctx,
				string(cb.Method),
				cb.URL,
				"application/json",
				func(r *http.Request) {
					r.Header.Set("Content-Type", "application/json")
					r.Header.Set("X-MP-SIGNATURE", h)
					r.Header.Set("X-MP-Time", fmt.Sprintf("t=%d", ht.Unix()))
				},
				payload,
				nil,
			)

			if res != nil {
				defer func() {
					err := res.Body.Close()
					if err != nil {
						s.logger.Error(ctx, "Failed to close the response body", zap.Error(err))
					}
				}()
			}

			if err != nil {
				err := errors.ErrWebHookSendError.Wrap(err, err.Error())
				s.logger.Error(
					ctx,
					"error during sending web hook",
					zap.Error(err),
					zap.String("event_id", cb.ID.String()),
				)
				webhookError := &response.WebhookError{
					Code: http.StatusServiceUnavailable,
					Err:  err,
				}
				return nil, webhookError
			} else if res.StatusCode != http.StatusOK {
				err := errors.ErrWebHookRejectedByMerchant.New(
					fmt.Sprintf("webhook rejected by merchant with status code %v", res.StatusCode))
				s.logger.Error(ctx,
					"merchant rejected web hook event",
					zap.String("event_id", cb.ID.String()),
					zap.Error(err))
				webhookError := &response.WebhookError{
					Code: res.StatusCode,
					Err:  err,
				}
				return nil, webhookError
			}

			success := string(constant.StatusSucceeded)
			return &success, nil
		},

		OnSuccess: func(ctx context.Context, result *string) error {
			cb.Trials++
			_, err := s.callBack.UpdateCallBack(ctx, dto.CallBack{
				Trials:           cb.Trials,
				ID:               cb.ID,
				Locked:           constant.StatusBoolNO,
				Status:           *result,
				LastResponseCode: http.StatusOK,
			})
			if err != nil {
				return err
			}

			retryCount := int64(1)
			lastCBHistory, err := s.callBack.GetLastCallbackHistory(ctx, cb.ID)
			if err == nil {
				retryCount = lastCBHistory.RetryCount + 1
			}

			if _, err := s.callBack.AddCallbackHistory(ctx, dto.CallbackHistory{
				CallbackID:   cb.ID,
				Status:       *result,
				ResponseCode: http.StatusOK,
				RetryCount:   retryCount,
			}); err != nil {
				s.logger.Error(ctx,
					"unable to create callback history",
					zap.Error(err),
					zap.String("callback-id", cb.ID.String()))
			}
			return nil
		},

		OnFailure: func(ctx context.Context, _ error) error {
			lastCBHistory, err := s.callBack.GetLastCallbackHistory(ctx, cb.ID)
			if err != nil {
				return err
			}
			cb.Trials++
			nextRetryAt := response.CalculateRedisExpiryTime(cb.Trials, s.callBackConfig)
			if time.Since(cb.CreatedAt) > 30*24*time.Hour {
				_, err := s.callBack.UpdateCallBack(ctx, dto.CallBack{
					ID:               cb.ID,
					Status:           string(constant.StatusArchieved),
					Trials:           cb.Trials,
					Locked:           constant.StatusBoolNO,
					ReasonFailed:     lastCBHistory.ReasonFailed,
					LastResponseCode: lastCBHistory.ResponseCode,
					NextRetryAt:      time.Now().Add(nextRetryAt),
				})

				return err
			}

			// set next retry time to redis
			if err := s.SetToRedis(cb.ID.String(), time.Now().Add(nextRetryAt)); err != nil {
				err = errors.ErrInternalServerError.Wrap(err, "unable to set retry time in redis")
				s.logger.Error(ctx,
					"unable to set retry time in redis",
					zap.Error(err),
					zap.String("callback-id", cb.ID.String()))
				return err
			}
			_, err = s.callBack.UpdateCallBack(ctx, dto.CallBack{
				ID:               cb.ID,
				Status:           string(constant.StatusFailed),
				Trials:           cb.Trials,
				Locked:           constant.StatusBoolNO,
				ReasonFailed:     lastCBHistory.ReasonFailed,
				LastResponseCode: lastCBHistory.ResponseCode,
				NextRetryAt:      time.Now().Add(nextRetryAt),
			})

			return err
		},

		OnRetry: func(ctx context.Context, er error) {
			var responseCode int
			if whErr, ok := er.(*response.WebhookError); ok {
				responseCode = whErr.Code
			}
			retryCount := int64(1)
			lastCBHistory, err := s.callBack.GetLastCallbackHistory(ctx, cb.ID)
			if err == nil {
				retryCount = lastCBHistory.RetryCount + 1
			}

			nextRetryAt := response.CalculateNextRetryTime(retryCount, s.promiseConfig)
			if _, err := s.callBack.AddCallbackHistory(ctx, dto.CallbackHistory{
				CallbackID:   cb.ID,
				Status:       string(constant.StatusFailed),
				ResponseCode: int64(responseCode),
				RetryCount:   retryCount,
				ReasonFailed: er.Error(),
				NextRetryAt:  time.Now().Add(nextRetryAt),
			}); err != nil {
				return
			}
		},
	}, 3)
}
