package paymentintent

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

func (p *paymentintent) AddWebPaymentEvent(
	ctx context.Context,
	paymentIntentID uuid.UUID) error {

	pd, err := p.paymentPersistance.GetPaymentIntentDetail(ctx, paymentIntentID, uuid.Nil)
	if err != nil {
		return err
	}
	cbs := p.TranslatePaymentStatus(pd)
	cb, err := p.callBack.AddCallBack(ctx, dto.CallBack{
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

	m, err := p.merchantPersistance.GetMerchantKeyByMerchantID(ctx, pd.MerchantID)
	if err != nil {
		return err
	}

	e := p.GenerateWebEvent(cb, pd, pd.Customer)

	payload, err := json.Marshal(&e)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling webhook event")
		p.logger.Error(ctx, "error marshalling webhook event", zap.Error(err))
		return err
	}

	p.SendWebhookEvent(ctx, payload, cb, m)

	return nil
}

func (p *paymentintent) TranslatePaymentStatus(
	pi *dto.PaymentIntent) dto.StatusResult {

	sr := dto.StatusResult{}
	switch pi.Status {
	case constant.StatusSucceeded:
		sr.Source = string(constant.ChargeSuccess)
		sr.Type = string(constant.PaymentCompleted)
	default:
		sr.Source = string(constant.ChargeFailed)
		sr.Type = string(constant.PaymentIncomplete)
	}
	return sr
}

func (p *paymentintent) GenerateWebEvent(
	cb dto.CallBack,
	pi *dto.PaymentIntent,
	c *dto.Customer) *dto.Event {

	return &dto.Event{
		Source:    cb.Source,
		Type:      cb.CallBackAction,
		ID:        cb.ID.String(),
		CreatedAt: cb.CreatedAt,
		Data: dto.EventPayload{
			Metadata: dto.Metadata{},
			Customer: c,
			Confirmation: &dto.Confirmation{
				ThirdPartyRefID:  pi.ThirdPartyPaymentID,
				PaymentIntentID:  pi.ID.String(),
				TransactionRefID: pi.TransactionIDS,
				Status:           string(pi.Status),
				// TODO - add invoice ID here
				ReceiptID:    "",
				Amount:       pi.Amount,
				PaidAt:       pi.UpdatedAt,
				CreatedAt:    pi.CreatedAt,
				ReasonFailed: pi.ReasonFailed,
				Extra:        pi.Extra,
			},
			CancellationDetails: nil,
		},
		// TODO - add functionality to determine the live mode of the merchant
		Livemode: false,
	}
}

func (p *paymentintent) SendWebhookEvent(
	ctx context.Context,
	payload []byte,
	cb dto.CallBack,
	m *dto.MerchantKey) {

	promise.PushJob(ctx, p.logger, promise.RetryParams{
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
				p.logger.Error(ctx, "error during writing payload to hmac", zap.Error(err))
				return nil, err
			}

			res, err := p.httpClinet.DoRequest(ctx,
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
				err := errors.ErrWebHookSendError.Wrap(err, err.Error())
				p.logger.Error(
					ctx,
					"error during sending web hook",
					zap.Error(err),
					zap.String("event_id", cb.ID.String()))
				return nil, err
			} else if res.StatusCode != http.StatusOK {
				err := errors.ErrWebHookRejectedByMerchat.New(
					fmt.Sprintf("webhook rejected by merchant with status code %v", res.StatusCode))
				p.logger.Error(ctx,
					"merchant rejected web hook event",
					zap.String("event_id", cb.ID.String()),
					zap.Error(err))
				return nil, err
			}

			success := string(constant.StatusSucceeded)
			return &success, nil
		},

		OnSuccess: func(ctx context.Context, result *string) error {
			if _, err := p.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				ID:     cb.ID,
				Status: *result,
				Locked: false,
				Trials: cb.Trials + 1,
			}); err != nil {
				return err
			}
			_, err := p.paymentPersistance.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
				ID:     cb.PaymentIntentID,
				Status: constant.StatusSucceeded,
			})

			return err
		},
		OnFailure: func(ctx context.Context, _ error) error {
			_, err := p.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				ID:     cb.ID,
				Status: string(constant.StatusFailed),
				Trials: cb.Trials + 1,
				Locked: false,
			})
			return err
		},

		OnRetry: func(ctx context.Context, _ error) {
			_, err := p.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				ID:     cb.ID,
				Status: string(constant.StatusFailed),
				Trials: cb.Trials + 1,
			})
			if err != nil {
				return
			}
		},
	})
}
