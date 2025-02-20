package usersubscription

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *userSubscription) RetryFailedCallBacks(ctx context.Context) {
	callbacks, err := s.callBack.GetFailedCallbacks(ctx)
	if err != nil {
		s.logger.Error(ctx, "error getting failed callbacks", zap.Error(err))
	}

	for _, cb := range callbacks {
		c, err := s.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
			ID:     cb.ID,
			Locked: constant.StatusBoolYes,
		})
		if err != nil {
			continue
		}
		if c.Status == string(constant.StatusSucceeded) {
			continue
		}

		if cb.CallBackAction == string(constant.PaymentCompleted) ||
			cb.CallBackAction == string(constant.PaymentIncomplete) {
			continue
		}

		switch cb.Source {
		case string(constant.ChargeSuccess):
			pd, err := s.paymentIntent.GetPaymentIntentDetail(ctx, cb.PaymentIntentID, uuid.Nil)
			if err != nil {
				s.handleCallbackError(ctx, cb.ID)
				continue
			}

			us, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, pd.UserSubscriptionMethodID)
			if err != nil {
				s.handleCallbackError(ctx, cb.ID)
				continue
			}
			discount := &dto.Discount{}
			if us.DiscountID != uuid.Nil {
				discount, err = s.Discount.GetDiscountByPriceID(ctx, pd.Customer.MerchantID, us.DiscountID, us.Price.ID)
				if err != nil {
					s.handleCallbackError(ctx, cb.ID)
					continue
				}
			}
			e := s.GenerateUserSubscriptionEvent(cb, pd, us, discount, pd.Customer)

			m, err := s.merchantPersistance.GetMerchantKeyByMerchantID(ctx, pd.MerchantID)
			if err != nil {
				s.handleCallbackError(ctx, cb.ID)
				continue
			}

			payload, err := json.Marshal(&e)
			if err != nil {
				err := errors.ErrInternalServerError.Wrap(err, "error marshalling webhook event")
				s.logger.Error(ctx, "error marshalling webhook event", zap.Error(err))
				s.handleCallbackError(ctx, cb.ID)
				continue
			}

			s.SendWebhookEvent(ctx, payload, cb, m)

		case string(constant.SubscriptionSuspended), string(constant.SubscriptionCancelled):
			us, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
				ID: cb.UserSubscriptionID,
			})
			if err != nil {
				s.handleCallbackError(ctx, cb.ID)
				continue
			}

			e := s.GenerateCancelUserSubscriptionEvent(cb, &us.Customer, us, &us.Price)

			m, err := s.merchantPersistance.GetMerchantKeyByMerchantID(ctx, us.Customer.MerchantID)
			if err != nil {
				s.handleCallbackError(ctx, cb.ID)
				continue
			}

			payload, err := json.Marshal(&e)
			if err != nil {
				s.handleCallbackError(ctx, cb.ID)
				continue
			}

			s.SendWebhookEvent(ctx, payload, cb, m)
		}
	}
}

func (s *userSubscription) handleCallbackError(ctx context.Context, ID uuid.UUID) {
	if _, err := s.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
		Locked: constant.StatusBoolNO,
		ID:     ID,
	}); err != nil {
		s.logger.Error(ctx, "error updating callback status", zap.Error(err))
	}
}

func (s *userSubscription) AddUserSubscriptionPaymentEvent(
	ctx context.Context,
	paymentIntentID uuid.UUID) error {

	pd, err := s.paymentIntent.GetPaymentIntentDetail(ctx, paymentIntentID, uuid.Nil)
	if err != nil {
		return err
	}

	us, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, pd.UserSubscriptionMethodID)
	if err != nil {
		return err
	}

	cbs := s.TranslateSubscriptionPaymentStatus(pd, us)

	cb, err := s.callBack.AddCallBack(ctx, dto.CallBack{
		Status:          string(constant.StatusProcessing),
		URL:             pd.CallBackURL,
		CallBackAction:  cbs.Type,
		Source:          cbs.Source,
		PaymentIntentID: pd.ID,
		Locked:          constant.StatusBoolYes,
	})

	if err != nil {
		return err
	}

	m, err := s.merchantPersistance.GetMerchantKeyByMerchantID(ctx, pd.MerchantID)
	if err != nil {
		return err
	}
	discount := &dto.Discount{}
	if us.DiscountID != uuid.Nil {
		discount, err = s.Discount.GetDiscountByPriceID(ctx, pd.Customer.MerchantID, us.DiscountID, us.Price.ID)
		if err != nil {
			return err
		}
	}
	e := s.GenerateUserSubscriptionEvent(cb, pd, us, discount, pd.Customer)

	payload, err := json.Marshal(&e)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling webhook event")
		s.logger.Error(ctx, "error marshalling webhook event", zap.Error(err))
		return err
	}

	s.SendWebhookEvent(ctx, payload, cb, m)

	return nil
}

func (s *userSubscription) AddCancelUserSubscriptionWebhook(ctx context.Context, userSubscriptionID uuid.UUID) error {
	us, err := s.userSubscriptionPersistance.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
		ID: userSubscriptionID,
	})

	if err != nil {
		return err
	}

	if !(us.Status == constant.StatusCancelled || us.Status == constant.StatusPassDue) {
		err := errors.ErrInvalidUserSubscriptionStatus.New("user subscription is not cancelled")
		s.logger.Error(ctx, "user subscription is not cancelled", zap.Error(err))
		return err
	}

	sr := s.TranslateSubscriptionStatus(us)

	cb, err := s.callBack.AddCallBack(ctx, dto.CallBack{
		Status:             string(constant.StatusProcessing),
		URL:                us.CallBackURL,
		CallBackAction:     sr.Type,
		Source:             sr.Source,
		Locked:             constant.StatusBoolYes,
		UserSubscriptionID: userSubscriptionID,
	})

	if err != nil {
		return err
	}
	e := s.GenerateCancelUserSubscriptionEvent(cb, &us.Customer, us, &us.Price)

	m, err := s.merchantPersistance.GetMerchantKeyByMerchantID(ctx, us.Customer.MerchantID)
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
}

func (s *userSubscription) TranslateSubscriptionPaymentStatus(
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

func (s *userSubscription) TranslateSubscriptionStatus(
	us *dto.UserSubscription) dto.StatusResult {

	sr := dto.StatusResult{}

	switch {
	case us.Status == constant.StatusPassDue:
		sr.Type = string(constant.FailedToRenewSubscription)
		sr.Source = string(constant.SubscriptionSuspended)
	case us.Status == constant.StatusCancelled:
		sr.Type = string(constant.UserSubscriptionCancelled)
		sr.Source = string(constant.SubscriptionCancelled)
	}

	return sr
}

func (s *userSubscription) GenerateUserSubscriptionEvent(
	cb dto.CallBack,
	pi *dto.PaymentIntent,
	us *dto.UserSubscription,
	discount *dto.Discount,
	c *dto.Customer) *dto.Event {

	return &dto.Event{
		Source:    cb.Source,
		Type:      cb.CallBackAction,
		ID:        cb.ID.String(),
		CreatedAt: cb.CreatedAt,
		Data: dto.EventPayload{
			Metadata: dto.Metadata{},
			Price:    &us.Price,
			Customer: c,
			Confirmation: &dto.Confirmation{
				ThirdPartyRefID:    pi.ThirdPartyPaymentID,
				PaymentIntentID:    pi.ID.String(),
				UserSubscriptionID: us.ID.String(),
				Status:             string(pi.Status),
				// TODO - add invoice ID here
				ReceiptID:    "",
				Amount:       pi.Amount,
				PaidAt:       pi.UpdatedAt,
				CreatedAt:    pi.CreatedAt,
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

func (s *userSubscription) GenerateCancelUserSubscriptionEvent(
	cb dto.CallBack,
	c *dto.Customer,
	us *dto.UserSubscription,
	p *dto.Price) *dto.Event {

	return &dto.Event{
		Source:    cb.Source,
		Type:      cb.CallBackAction,
		ID:        cb.ID.String(),
		CreatedAt: cb.CreatedAt,
		Data: dto.EventPayload{
			Metadata: dto.Metadata{},
			Price:    p,
			Customer: c,
			Confirmation: &dto.Confirmation{
				ThirdPartyRefID:    us.ThirdPartyID,
				UserSubscriptionID: us.ID.String(),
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
		},
		Livemode: false,
	}
}

func (s *userSubscription) SendWebhookEvent(
	ctx context.Context,
	payload []byte,
	cb dto.CallBack,
	m *dto.MerchantKey) {

	promise.PushJob(ctx, s.logger, promise.RetryParams{
		InitialInterval:     time.Second * 2,
		RandomizationFactor: 0,
		Multiplier:          5,
		MaxInterval:         time.Hour * 1,
		MaxElapsedTime:      time.Hour * 24,
	}, promise.Job[*string]{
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
			res, err := s.httpClient.DoRequest(ctx,
				http.MethodPost,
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
					zap.String("event_id", cb.ID.String()))
				return nil, err
			} else if res.StatusCode != http.StatusOK {
				err := errors.ErrWebHookRejectedByMerchant.New(
					fmt.Sprintf("webhook rejected by merchant with status code %v", res.StatusCode))
				s.logger.Error(ctx,
					"merchant rejected web hook event",
					zap.String("event_id", cb.ID.String()),
					zap.Error(err))
				return nil, err
			}

			success := string(constant.StatusSucceeded)
			return &success, nil

		},

		OnSuccess: func(ctx context.Context, result *string) error {
			_, err := s.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				Trials: cb.Trials + 1,
				ID:     cb.ID,
				Locked: constant.StatusBoolNO,
				Status: *result,
			})
			if err != nil {
				return err
			}
			return nil
		},
		OnFailure: func(ctx context.Context, er error) error {
			cb.Trials++
			_, err := s.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				ID:           cb.ID,
				Status:       string(constant.StatusFailed),
				Trials:       cb.Trials,
				Locked:       constant.StatusBoolNO,
				ReasonFailed: er.Error(),
			})

			return err
		},

		OnRetry: func(ctx context.Context, er error) {
			cb.Trials++
			_, err := s.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				ID:           cb.ID,
				Status:       string(constant.StatusFailed),
				Trials:       cb.Trials,
				ReasonFailed: er.Error(),
			})
			if err != nil {
				return
			}
		},
	})
}
