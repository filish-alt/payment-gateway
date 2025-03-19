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

func (s *callback) ProcessCallBack(
	ctx context.Context,
	cb dto.CallBack) error {

	switch cb.PaymentType {
	case constant.PaymentTypeOneTime, constant.PaymentTypeBiller:
		pd, err := s.paymentIntent.GetPaymentIntentDetail(ctx, cb.PaymentIntentID, uuid.Nil)
		if err != nil {
			return err
		}
		m, err := s.merchantPersistance.GetMerchantKeyByMerchantID(ctx, cb.MerchantID)
		if err != nil {
			return err
		}
		discount := &dto.Discount{}
		if pd.DiscountID != uuid.Nil {
			discount, err = s.discount.GetDiscountByID(ctx, pd.MerchantID, pd.DiscountID)
			if err != nil {
				return err
			}
		}
		e, err := s.GenerateWebhookEvent(&cb, pd, nil, discount, pd.Customer)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(&e)
		if err != nil {
			err := errors.ErrInternalServerError.Wrap(err, "error marshalling webhook event")
			s.logger.Error(ctx, "error marshalling webhook event", zap.Error(err))
			return err
		}

		s.SendWebhookEvent(ctx, payload, cb, m)

		return nil
	case constant.PaymentTypeRecurring:
		pd, err := s.paymentIntent.GetPaymentIntentDetail(ctx, cb.PaymentIntentID, uuid.Nil)
		if err != nil {
			return err
		}
		us, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
			ID: cb.UserSubscriptionID,
		})
		if err != nil {
			return err
		}
		m, err := s.merchantPersistance.GetMerchantKeyByMerchantID(ctx, cb.MerchantID)
		if err != nil {
			return err
		}
		discount := &dto.Discount{}
		if us.DiscountID != uuid.Nil {
			discount, err = s.discount.GetDiscountByPriceID(ctx, pd.Customer.MerchantID, us.DiscountID, us.Price.ID)
			if err != nil {
				return err
			}
		}
		e, err := s.GenerateWebhookEvent(&cb, pd, us, discount, pd.Customer)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(&e)
		if err != nil {
			err := errors.ErrInternalServerError.Wrap(err, "error marshalling webhook event")
			s.logger.Error(ctx, "error marshalling webhook event", zap.Error(err))
			return err
		}

		s.SendWebhookEvent(ctx, payload, cb, m)

		return nil
	case constant.PaymentTypeCancel:
		us, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
			ID: cb.UserSubscriptionID,
		})
		if err != nil {
			return err
		}
		m, err := s.merchantPersistance.GetMerchantKeyByMerchantID(ctx, cb.MerchantID)
		if err != nil {
			return err
		}
		e, err := s.GenerateWebhookEvent(&cb, nil, us, nil, &us.Customer)
		if err != nil {
			return err
		}
		payload, err := json.Marshal(&e)
		if err != nil {
			err := errors.ErrInternalServerError.Wrap(err, "error marshalling webhook event")
			s.logger.Error(ctx, "error marshalling webhook event", zap.Error(err))
			return err
		}

		s.SendWebhookEvent(ctx, payload, cb, m)

		return nil
	default:
		err := errors.ErrInternalServerError.New("unknown payment type")
		s.logger.Error(ctx, "unknown payment type", zap.Error(err),
			zap.String("payment-type", string(cb.PaymentType)))
		return err
	}
}

func (s *callback) GenerateWebhookEvent(
	cb *dto.CallBack,
	pi *dto.PaymentIntent,
	us *dto.UserSubscription,
	discount *dto.Discount,
	c *dto.Customer,
) (*dto.Event, error) {
	switch cb.PaymentType {
	case constant.PaymentTypeOneTime, constant.PaymentTypeBiller:
		return &dto.Event{
			Source:       cb.Source,
			Type:         cb.CallBackAction,
			PaymentType:  string(cb.PaymentType),
			MerchantName: pi.Merchant.MerchantName,
			ID:           cb.ID.String(),
			CreatedAt:    cb.CreatedAt,
			Data: dto.EventPayload{
				Metadata: dto.Metadata{},
				// Price:    &us.Price,
				Customer: c,
				Confirmation: &dto.Confirmation{
					ThirdPartyRefID: pi.ThirdPartyPaymentID,
					PaymentIntentID: pi.ID.String(),
					// UserSubscriptionID: us.ID.String(),
					PaymentMethods:   []string{string(cb.PaymentProvider)},
					TransactionRefID: []string{string(cb.TransactionID.String())},
					Status:           string(pi.Status),
					// TODO - add invoice ID here
					ReceiptID:    "",
					Amount:       pi.Amount,
					PaidAt:       pi.UpdatedAt,
					CreatedAt:    pi.CreatedAt,
					Currency:     pi.Currency,
					ReasonFailed: pi.ReasonFailed,
					Extra:        pi.Extra,
				},
				Discount: discount,
				// CancellationDetails: nil,
			},
			// TODO - add functionality to determine the live mode of the merchant
			Livemode: false,
		}, nil
	case constant.PaymentTypeRecurring:
		return &dto.Event{
			Source:       cb.Source,
			Type:         cb.CallBackAction,
			PaymentType:  string(cb.PaymentType),
			MerchantName: pi.Merchant.MerchantName,
			ID:           cb.ID.String(),
			CreatedAt:    cb.CreatedAt,
			Data: dto.EventPayload{
				Metadata: dto.Metadata{},
				Price:    &us.Price,
				Customer: c,
				Confirmation: &dto.Confirmation{
					ThirdPartyRefID:    pi.ThirdPartyPaymentID,
					PaymentIntentID:    pi.ID.String(),
					UserSubscriptionID: us.ID.String(),
					PaymentMethods:     []string{string(cb.PaymentProvider)},
					TransactionRefID:   []string{cb.TransactionID.String()},
					Status:             string(pi.Status),
					// TODO - add invoice ID here
					ReceiptID:    "",
					Amount:       pi.Amount,
					PaidAt:       pi.UpdatedAt,
					CreatedAt:    pi.CreatedAt,
					Currency:     pi.Currency,
					ReasonFailed: pi.ReasonFailed,
					Extra:        pi.Extra,
				},
				Discount:            discount,
				CancellationDetails: nil,
			},
			// TODO - add functionality to determine the live mode of the merchant
			Livemode: false,
		}, nil
	case constant.PaymentTypeCancel:
		return &dto.Event{
			Source:       cb.Source,
			Type:         cb.CallBackAction,
			PaymentType:  string(cb.PaymentType),
			MerchantName: pi.Merchant.MerchantName,
			ID:           cb.ID.String(),
			CreatedAt:    cb.CreatedAt,
			Data: dto.EventPayload{
				Metadata: dto.Metadata{},
				Price:    &us.Price,
				Customer: c,
				Confirmation: &dto.Confirmation{
					ThirdPartyRefID: us.ThirdPartyID,
					// PaymentIntentID:    pi.ID.String(),
					UserSubscriptionID: us.ID.String(),
					// PaymentMethods:     []string{string(cb.PaymentProvider)},
					// TransactionRefID:   []string{cb.TransactionID.String()},
					Status: string(us.Status),
					// TODO - add invoice ID here
					// ReceiptID:    "",
					// Amount:       pi.Amount,
					// PaidAt:       pi.UpdatedAt,
					// CreatedAt:    pi.CreatedAt,
					// Currency:     pi.Currency,
					// ReasonFailed: pi.ReasonFailed,
					Extra: us.Extra,
				},
				// Discount: discount,
				CancellationDetails: &dto.CancellationDetails{
					CancelAt:          us.CancelledAt,
					CancelAtPeriodEnd: string(us.CancelAtPeriodEnd),
					CancellationDetails: dto.FeedBack{
						Feedback: us.CancellationDetail.Feedback,
						Reason:   us.CancellationDetail.Reason,
					},
				},
			},
			// TODO - add functionality to determine the live mode of the merchant
			Livemode: false,
		}, nil
	default:
		err := errors.ErrInternalServerError.New("unknown payment type")
		s.logger.Error(context.Background(), "unknown payment type", zap.Error(err),
			zap.String("payment-type", string(cb.PaymentType)))
		return nil, err
	}
}

func (s *callback) SendWebhookEvent(
	ctx context.Context,
	payload []byte,
	cb dto.CallBack,
	m *dto.MerchantKey) {

	retryParams := promise.RetryParams{
		InitialInterval:     time.Second * 2,
		RandomizationFactor: 0,
		Multiplier:          5,
		MaxInterval:         time.Hour * 24,
		MaxElapsedTime:      time.Minute * 5,
	}
	promise.PushJobWithLimitedCount(ctx, s.logger, retryParams, promise.Job[*string]{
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
				webhookError := &WebhookError{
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
				webhookError := &WebhookError{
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
			_, err := s.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				Trials:           cb.Trials,
				ID:               cb.ID,
				Locked:           constant.StatusBoolNO,
				Status:           *result,
				LastResponseCode: http.StatusOK,
			})
			if err != nil {
				return err
			}
			if _, err := s.callBack.AddCallbackHistory(ctx, dto.CallbackHistory{
				CallbackID:   cb.ID,
				Status:       *result,
				ResponseCode: http.StatusOK,
				RetryCount:   cb.Trials,
			}); err != nil {
				s.logger.Error(ctx,
					"unable to create callback history",
					zap.Error(err),
					zap.String("callback-id", cb.ID.String()))
			}
			return nil
		},
		OnFailure: func(ctx context.Context, er error) error {
			var responseCode int
			if whErr, ok := er.(*WebhookError); ok {
				responseCode = whErr.Code
			}
			cb.Trials++
			nextRetryAt := response.CalculateNextRetryTime(cb.Trials, retryParams)
			_, err := s.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				ID:               cb.ID,
				Status:           string(constant.StatusFailed),
				Trials:           cb.Trials,
				Locked:           constant.StatusBoolNO,
				ReasonFailed:     er.Error(),
				LastResponseCode: int64(responseCode),
				NextRetryAt:      time.Now().Add(nextRetryAt),
			})

			if _, err := s.callBack.AddCallbackHistory(ctx, dto.CallbackHistory{
				CallbackID:   cb.ID,
				Status:       string(constant.StatusFailed),
				ResponseCode: int64(responseCode),
				RetryCount:   cb.Trials,
				ReasonFailed: er.Error(),
			}); err != nil {
				s.logger.Error(ctx,
					"unable to create callback history",
					zap.Error(err),
					zap.String("callback-id", cb.ID.String()))
			}
			if time.Since(cb.CreatedAt) > 30*24*time.Hour {
				// update the callback status to archieved
			}
			if err := s.SetToRedis(cb.ID.String(), time.Now().Add(nextRetryAt)); err != nil {
				err = errors.ErrInternalServerError.Wrap(err, "unable to set retry time in redis")
				s.logger.Error(ctx,
					"unable to set retry time in redis",
					zap.Error(err),
					zap.String("callback-id", cb.ID.String()))
				return err
			}
			return err
		},

		OnRetry: func(ctx context.Context, er error) {
			var responseCode int
			if whErr, ok := er.(*WebhookError); ok {
				responseCode = whErr.Code
			}
			cb.Trials++
			nextRetryAt := response.CalculateNextRetryTime(cb.Trials, retryParams)
			_, err := s.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				ID:               cb.ID,
				Status:           string(constant.StatusFailed),
				Trials:           cb.Trials,
				ReasonFailed:     er.Error(),
				LastResponseCode: int64(responseCode),
				NextRetryAt:      time.Now().Add(nextRetryAt),
			})

			if _, err := s.callBack.AddCallbackHistory(ctx, dto.CallbackHistory{
				CallbackID:   cb.ID,
				Status:       string(constant.StatusFailed),
				ResponseCode: int64(responseCode),
				RetryCount:   cb.Trials,
				ReasonFailed: er.Error(),
				NextRetryAt:  time.Now().Add(nextRetryAt),
			}); err != nil {
				s.logger.Error(ctx,
					"unable to create callback history",
					zap.Error(err),
					zap.String("callback-id", cb.ID.String()))
			}
			if err != nil {
				return
			}
		},
	}, 3)
}

type WebhookError struct {
	Code int
	Err  error
}

func (e *WebhookError) Error() string {
	return e.Err.Error()
}
