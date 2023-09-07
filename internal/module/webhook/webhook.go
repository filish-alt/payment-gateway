package callback

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/platform"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type webhook struct {
	customer         storage.Customer
	paymentIntent    storage.PaymentIntent
	userSubscription storage.UserSubscription
	callBack         storage.CallBack
	price            storage.Price
	merchant         storage.Merchant
	logger           logit.Logger
	httpClient       platform.HTTPClient
}

func InitWebhook(
	customer storage.Customer,
	paymentIntent storage.PaymentIntent,
	cb storage.CallBack,
	us storage.UserSubscription,
	p storage.Price,
	m storage.Merchant,
	hc platform.HTTPClient,
	logger logit.Logger) module.Webhook {
	return &webhook{
		customer:         customer,
		paymentIntent:    paymentIntent,
		callBack:         cb,
		userSubscription: us,
		logger:           logger,
		price:            p,
		merchant:         m,
		httpClient:       hc,
	}
}

func (w *webhook) AddPaymentWebhook(
	ctx context.Context,
	paymentIntentID uuid.UUID) error {

	var us *dto.UserSubscription
	var p *dto.Price

	pd, err := w.paymentIntent.GetPaymentIntentDetail(ctx, paymentIntentID)
	if err != nil {
		return err
	}

	if pd.UserSubscriptionMethodID != uuid.Nil {
		//get user subscription
		us, err = w.userSubscription.GetUserSubscriptionsByMethodID(ctx, pd.UserSubscriptionMethodID)
		if err != nil {
			return err
		}
	}

	cbs := w.TranslateStatus(&pd.PaymentIntent, us)

	cb, err := w.callBack.AddCallBack(ctx, dto.CallBack{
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

	c, err := w.customer.GetCustomerByID(ctx, pd.Customer.ID)
	if err != nil {
		return err
	}

	m, err := w.merchant.GetMerchantKeyByMerchantID(ctx, pd.MerchantID)
	if err != nil {
		return err
	}

	if us != nil {
		p = us.Price
	}
	e := w.GeneratePaymentEvent(cb, pd, us, p, c)

	payload, err := json.Marshal(&e)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling webhook event")
		w.logger.Error(ctx, "error marshalling webhook event", zap.Error(err))
		return err
	}

	w.SendWebhookEvent(ctx, payload, cb, m)

	return nil
}

func (w *webhook) TranslateStatus(
	p *dto.PaymentIntent,
	us *dto.UserSubscription) dto.StatusResult {

	sr := dto.StatusResult{}
	switch p.StatusCode {
	case string(constant.StatusSucceeded):
		sr.Source = string(constant.ChargeSuccess)
	default:
		sr.Source = string(constant.ChargeFailed)
	}

	if p.UserSubscriptionMethodID != uuid.Nil && us != nil {
		switch {
		case us.TotalCyclesPaid == 1 && constant.Status(p.StatusCode) == constant.StatusSucceeded:
			sr.Type = string(constant.AddSubscriptionConfirmed)
		case us.TotalCyclesPaid == 1 && constant.Status(p.StatusCode) == constant.StatusFailed:
			sr.Type = string(constant.AddSubscriptionFailed)
		case us.TotalCyclesPaid > 1 && constant.Status(p.StatusCode) == constant.StatusSucceeded:
			sr.Type = string(constant.SubscriptionRenewed)
		case us.TotalCyclesPaid > 1 && constant.Status(p.StatusCode) == constant.StatusFailed:
			sr.Type = string(constant.FailedToRenewSubscription)
		}
	} else if p.UserSubscriptionMethodID == uuid.Nil {
		switch p.StatusCode {
		case string(constant.StatusSucceeded):
			sr.Type = string(constant.PaymentCompleted)
		default:
			sr.Type = string(constant.PaymentIncomplete)
		}
	}

	return sr
}

func (w *webhook) GeneratePaymentEvent(
	cb dto.CallBack,
	pi *dto.PaymentIntentDetail,
	us *dto.UserSubscription,
	p *dto.Price,
	c *dto.Customer) *dto.Event {
	usID := ""
	if us != nil {
		usID = us.ID.String()
	}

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
				ThirdPartyRefID:    pi.ThirdPartyPaymentID,
				PaymentIntentID:    pi.ID.String(),
				UserSubscriptionID: usID,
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

func (w *webhook) GenerateHash(ctx context.Context, payload []byte, sk string, t time.Time) (string, error) {
	mac := hmac.New(sha256.New, []byte(sk))

	_, err := mac.Write([]byte(fmt.Sprintf("%d", t.Unix())))
	if err != nil {
		err := errors.ErrHashError.Wrap(err, "internal server error")
		w.logger.Error(ctx, "error during writing payload to hmac", zap.Error(err))
		return "", err
	}

	_, err = mac.Write([]byte("."))
	if err != nil {
		err := errors.ErrHashError.Wrap(err, "internal server error")
		w.logger.Error(ctx, "error during writing payload to hmac", zap.Error(err))
		return "", err
	}

	_, err = mac.Write(payload)
	if err != nil {
		err := errors.ErrHashError.Wrap(err, "internal server error")
		w.logger.Error(ctx, "error during writing payload to hmac", zap.Error(err))
		return "", err
	}

	return hex.EncodeToString(mac.Sum(nil)), nil
}

func (w *webhook) AddCancelUserSubscriptionWebhook(ctx context.Context, userSubscriptionID uuid.UUID) error {

	us, err := w.userSubscription.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
		ThirdPartyID: "",
		ID:           userSubscriptionID,
	})

	if err != nil {
		return err
	}

	if us.Status != constant.StatusCancelled {
		return errors.ErrInvalidUserSubscriptionStatus.Wrap(err, "user subscription is not cancelled")
	}

	cb, err := w.callBack.AddCallBack(ctx, dto.CallBack{
		Status:             string(constant.StatusProcessing),
		URL:                us.CallBackURL,
		CallBackAction:     string(constant.UserSubscriptionCancelled),
		Source:             string(constant.SubscriptionCancelled),
		Locked:             true,
		UserSubscriptionID: userSubscriptionID,
	})

	if err != nil {
		return err
	}

	e := w.GenerateCancellationSubscriptionEvent(cb, us.Customer, us, us.Price)

	m, err := w.merchant.GetMerchantKeyByMerchantID(ctx, us.Customer.MerchantID)
	if err != nil {
		return err
	}

	payload, err := json.Marshal(&e)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling webhook event")
		w.logger.Error(ctx, "error marshalling webhook event", zap.Error(err))
		return err
	}

	w.SendWebhookEvent(ctx, payload, cb, m)

	return nil
}

func (w *webhook) GenerateCancellationSubscriptionEvent(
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
			},
			CancellationDetails: nil,
		},
		Livemode: false,
	}
}

func (w *webhook) SendWebhookEvent(
	ctx context.Context,
	payload []byte,
	cb dto.CallBack,
	m *dto.MerchantKey) {

	promise.PushJob(ctx, w.logger, promise.RetryParams{
		InitialInterval:     time.Second * 2,
		RandomizationFactor: 0,
		Multiplier:          5,
		MaxInterval:         time.Hour * 1,
		MaxElapsedTime:      time.Hour * 24,
	}, promise.Job[*string]{
		Name: "send webhook event",
		Operation: func(ctx context.Context) (*string, error) {
			ht := time.Now()

			h, err := w.GenerateHash(ctx, payload, m.WebhookSecret, ht)
			if err != nil {
				return nil, err
			}

			res, err := w.httpClient.DoRequest(ctx,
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
				w.logger.Error(
					ctx,
					"error during sending web hook",
					zap.Error(err),
					zap.String("event_id", cb.ID.String()))
				return nil, err
			} else if res.StatusCode != http.StatusOK {
				err := errors.ErrWebHookRejectedByMerchat.Wrap(err,
					fmt.Sprintf("webhook rejected by merchant with status code %v", res.StatusCode))
				w.logger.Error(ctx,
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
			_, err := w.callBack.UpdateCallBackStatus(ctx, cb)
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

				_, err = w.callBack.UpdateCallBackStatus(ctx, cb)
				if err != nil {
					w.logger.Error(ctx, "unable to update call back", zap.String("event_id", cb.ID.String()))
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

				_, err = w.callBack.UpdateCallBackStatus(ctx, cb)
				if err != nil {
					w.logger.Error(ctx, "unable to update call back", zap.String("event_id", cb.ID.String()))
					return
				}
			}
		},
	})
}
