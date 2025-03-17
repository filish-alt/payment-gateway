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
	paymentIntentID uuid.UUID) error {

	pd, err := s.paymentIntent.GetPaymentIntentDetail(ctx, paymentIntentID, uuid.Nil)
	if err != nil {
		return err
	}

	uspm, err := s.userSubscriptionPersistance.GetUserSubscriptionPaymentMethodByID(ctx, pd.UserSubscriptionMethodID)
	if err != nil {
		return err
	}

	pm, err := s.paymentMethodPersistance.GetPaymentMethodByID(ctx, uspm.PaymentMethodID)
	if err != nil {
		return err
	}

	us, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, pd.UserSubscriptionMethodID)
	if err != nil {
		return err
	}

	cbs := s.TranslateSubscriptionPaymentStatus(pd, us)

	cb, err := s.callBack.AddCallBack(ctx, dto.CreateCallbackParams{
		URL:                pd.CallBackURL,
		Method:             constant.MethodPost,
		PaymentType:        constant.PaymentTypeRecurring,
		Status:             constant.StatusProcessing,
		CallBackAction:     cbs.Type,
		Source:             cbs.Source,
		MerchantID:         us.Customer.MerchantID,
		PaymentIntentID:    pd.ID,
		UserSubscriptionID: us.ID,
		Locked:             constant.StatusBoolYes,
		PaymentProvider:    pm.Name,
	}, nil)

	if err != nil {
		return err
	}

	m, err := s.merchantPersistance.GetMerchantKeyByMerchantID(ctx, pd.MerchantID)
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
	e := s.GenerateUserSubscriptionEvent(cb, pd, us, discount, pd.Customer, pm)

	payload, err := json.Marshal(&e)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling webhook event")
		s.logger.Error(ctx, "error marshalling webhook event", zap.Error(err))
		return err
	}

	s.SendWebhookEvent(ctx, payload, *cb, m)

	return nil
}
func (s *callback) TranslateSubscriptionPaymentStatus(
	p *dto.PaymentIntent,
	us *dto.UserSubscription) dto.StatusResult {

	sr := dto.StatusResult{}
	switch p.Status {
	case constant.StatusSucceeded:
		sr.Source = string(constant.ChargeSuccess)
	default:
		sr.Source = string(constant.ChargeFailed)
	}

	switch {
	case us.TotalCyclesPaid == 1 && constant.Status(p.Status) == constant.StatusSucceeded:
		sr.Type = string(constant.AddSubscriptionConfirmed)
	case us.TotalCyclesPaid > 1 && constant.Status(p.Status) == constant.StatusSucceeded:
		sr.Type = string(constant.SubscriptionRenewed)
	}

	return sr
}
func (s *callback) GenerateUserSubscriptionEvent(
	cb *dto.CallBack,
	pi *dto.PaymentIntent,
	us *dto.UserSubscription,
	discount *dto.Discount,
	c *dto.Customer,
	pm *dto.PaymentMethod) *dto.Event {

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
				PaymentMethods:     []string{string(pm.Name)},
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
		MaxInterval:         time.Hour * 1,
		MaxElapsedTime:      time.Hour * 24,
	}
	promise.PushJob(ctx, s.logger, retryParams, promise.Job[*string]{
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
			_, err := s.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				ID:               cb.ID,
				Status:           string(constant.StatusFailed),
				Trials:           cb.Trials,
				Locked:           constant.StatusBoolNO,
				ReasonFailed:     er.Error(),
				LastResponseCode: int64(responseCode),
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
			if err := s.SetToRedis(cb.ID.String(), cb.NextRetryAt); err != nil {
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
	})
}

type WebhookError struct {
	Code int
	Err  error
}

func (e *WebhookError) Error() string {
	return e.Err.Error()
}
