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

func (s *userSubscription) AddUserSubscriptionPaymentEvent(
	ctx context.Context,
	paymentIntentID uuid.UUID) error {

	pd, err := s.paymentIntent.GetPaymentIntentDetail(ctx, paymentIntentID)
	if err != nil {
		return err
	}

	us, err := s.userSubscriptionPersistance.GetUserSubscriptionsByMethodID(ctx, pd.UserSubscriptionMethodID)
	if err != nil {
		return err
	}

	cbs := s.TranslateSubscriptionPaymentStatus(&pd.PaymentIntent, us)

	cb, err := s.callBack.AddCallBack(ctx, dto.CallBack{
		Status:          string(constant.StatusProcessing),
		URL:             pd.CallBackURL,
		CallBackAction:  cbs.Type,
		Source:          cbs.Source,
		PaymentIntentID: pd.ID,
		Locked:          true,
	})

	if err != nil {
		return err
	}

	c, err := s.customerPersistance.GetCustomerByID(ctx, pd.Customer.ID)
	if err != nil {
		return err
	}

	m, err := s.merchantPersistance.GetMerchantKeyByMerchantID(ctx, pd.MerchantID)
	if err != nil {
		return err
	}

	e := s.GenerateUserSubscriptionEvent(cb, pd, us, c)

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
		Locked:             true,
		UserSubscriptionID: userSubscriptionID,
	})

	if err != nil {
		return err
	}

	e := s.GenerateCancelUserSubscriptionEvent(cb, us.Customer, us, us.Price)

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
	switch p.StatusCode {
	case string(constant.StatusSucceeded):
		sr.Source = string(constant.ChargeSuccess)
	default:
		sr.Source = string(constant.ChargeFailed)
	}

	switch {
	case us.TotalCyclesPaid == 1 && constant.Status(p.StatusCode) == constant.StatusSucceeded:
		sr.Type = string(constant.AddSubscriptionConfirmed)
	case us.TotalCyclesPaid == 1 && constant.Status(p.StatusCode) == constant.StatusFailed:
		sr.Type = string(constant.AddSubscriptionFailed)
	case us.TotalCyclesPaid > 1 && constant.Status(p.StatusCode) == constant.StatusSucceeded:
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
	pi *dto.PaymentIntentDetail,
	us *dto.UserSubscription,
	c *dto.Customer) *dto.Event {

	return &dto.Event{
		Source:    cb.Source,
		Type:      cb.CallBackAction,
		ID:        cb.ID.String(),
		CreatedAt: cb.CreatedAt,
		Data: dto.EventPayload{
			Metadata: dto.Metadata{},
			Price:    us.Price,
			Customer: c,
			Confirmation: &dto.Confirmation{
				ThirdPartyRefID:    pi.ThirdPartyPaymentID,
				PaymentIntentID:    pi.ID.String(),
				UserSubscriptionID: us.ID.String(),
				TransactionRefID:   pi.TransactionIDS,
				Status:             pi.StatusCode,
				// TODO - add invoice ID here
				ReceiptID:            "",
				Amount:               pi.Amount,
				BalanceTransactionID: pi.AccountingTransactionID.String(),
				PaidAt:               pi.UpdatedAt,
				CreatedAt:            pi.CreatedAt,
				ReasonFailed:         pi.ReasonFailed,
				Extra:                pi.Extra,
			},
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
				CancellationDetails: dto.CancellationDetailsFromUser{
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

			if err != nil {
				err := errors.ErrWebHookSendError.Wrap(err, "unable to send web hook")
				s.logger.Error(
					ctx,
					"error during sending web hook",
					zap.Error(err),
					zap.String("event_id", cb.ID.String()))
				return nil, err
			} else if res.StatusCode != http.StatusOK {
				err := errors.ErrWebHookRejectedByMerchat.Wrap(err,
					fmt.Sprintf("webhook rejected by merchant with status code %v", res.StatusCode))
				s.logger.Error(ctx,
					"merchant rejected web hook event",
					zap.String("event_id", cb.ID.String()),
					zap.Error(err))
				return nil, err
			} else {
				success := string(constant.StatusSucceeded)
				return &success, nil
			}
		},

		OnSuccess: func(ctx context.Context, result *string) error {
			cb.Trials++
			cb.Status = *result
			cb.Locked = false
			_, err := s.callBack.UpdateCallBackStatus(ctx, cb)
			if err != nil {
				return err
			}
			return nil
		},
		OnFailure: func(ctx context.Context, err error) error {
			if err != nil {
				cb.Trials++
				cb.Status = string(constant.StatusFailed)
				cb.Locked = true

				_, err = s.callBack.UpdateCallBackStatus(ctx, cb)
				if err != nil {
					s.logger.Error(ctx, "unable to update call back", zap.String("event_id", cb.ID.String()))
					return err
				}

			}
			return nil
		},

		OnRetry: func(ctx context.Context, err error) {
			if err != nil {
				cb.Trials++
				cb.Status = string(constant.StatusFailed)
				cb.Locked = true

				_, err = s.callBack.UpdateCallBackStatus(ctx, cb)
				if err != nil {
					s.logger.Error(ctx, "unable to update call back", zap.String("event_id", cb.ID.String()))
					return
				}
			}
		},
	})
}
