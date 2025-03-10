package paymentintent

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

func (p *paymentintent) AddWebPaymentEvent(
	ctx context.Context,
	paymentIntentID uuid.UUID) error {

	pd, err := p.paymentPersistance.GetPaymentIntentDetail(ctx, paymentIntentID, uuid.Nil)
	if err != nil {
		return err
	}

	transactions, err := p.paymentPersistance.GetTransactionsByPaymentID(ctx, paymentIntentID)
	if err != nil {
		return err
	}
	paymentMethod, transactionID := []string{}, []string{}
	for _, v := range transactions {
		paymentMethod = append(paymentMethod, string(v.PaymentMethod.Name))
		transactionID = append(transactionID, v.ID.String())
	}

	cbs := p.TranslatePaymentStatus(pd)
	cb, err := p.callBack.AddCallBack(ctx, dto.CreateCallbackParams{
		URL:             pd.CallBackURL,
		Method:          constant.MethodPost,
		PaymentType:     constant.PaymentTypeOneTime,
		Status:          constant.StatusProcessing,
		CallBackAction:  cbs.Type,
		Source:          cbs.Source,
		MerchantID:      pd.MerchantID,
		PaymentIntentID: pd.ID,
		PaymentProvider: constant.PaymentProvider(paymentMethod[0]),
		TransactionID:   transactions[0].ID,
		Locked:          constant.StatusBoolYes,
	}, pd)

	if err != nil {
		return err
	}

	m, err := p.merchantPersistance.GetMerchantKeyByMerchantID(ctx, pd.MerchantID)
	if err != nil {
		return err
	}
	discount := &dto.Discount{}
	if pd.DiscountID != uuid.Nil {
		discount, err = p.discount.GetDiscountByID(ctx, pd.MerchantID, pd.DiscountID)
		if err != nil {
			return err
		}
	}

	e := p.GenerateWebEvent(cb, pd, discount, pd.Customer, paymentMethod, transactionID)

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
	cb *dto.CallBack,
	pi *dto.PaymentIntent,
	discount *dto.Discount,
	c *dto.Customer,
	pm []string,
	tID []string) *dto.Event {

	return &dto.Event{
		Source:       cb.Source,
		Type:         cb.CallBackAction,
		PaymentType:  string(cb.PaymentType),
		MerchantName: pi.Merchant.MerchantName,
		ID:           cb.ID.String(),
		CreatedAt:    cb.CreatedAt,
		Data: dto.EventPayload{
			Metadata: dto.Metadata{},
			Customer: c,
			Confirmation: &dto.Confirmation{
				ThirdPartyRefID:  pi.ThirdPartyPaymentID,
				PaymentIntentID:  pi.ID.String(),
				PaymentMethods:   pm,
				TransactionRefID: tID,
				SplitBill:        pi.SplitBill,
				Status:           string(pi.Status),
				ReceiptID:        "",
				Amount:           pi.Amount,
				PaidAt:           pi.UpdatedAt,
				CreatedAt:        pi.CreatedAt,
				ReasonFailed:     pi.ReasonFailed,
				Extra:            pi.Extra,
				Currency:         pi.Currency,
			},
			CancellationDetails: nil,
			Discount:            discount,
		},
		// TODO - add functionality to determine the live mode of the merchant
		Livemode: false,
	}
}

func (p *paymentintent) SendWebhookEvent(
	ctx context.Context,
	payload []byte,
	cb *dto.CallBack,
	m *dto.MerchantKey) {

	retryParams := promise.RetryParams{
		InitialInterval:     time.Second * 2,
		RandomizationFactor: 0,
		Multiplier:          5,
		MaxInterval:         time.Hour * 1,
		MaxElapsedTime:      time.Hour * 24,
	}
	promise.PushJob(ctx, p.logger, retryParams, promise.Job[*string]{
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
						p.logger.Error(ctx, "Failed to close the response body", zap.Error(err))
					}
				}()
			}

			if err != nil {
				err := errors.ErrWebHookSendError.Wrap(err, err.Error())
				p.logger.Error(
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
				p.logger.Error(ctx,
					"merchant rejected web hook event",
					zap.String("event_id", cb.ID.String()),
					zap.Error(err),
				)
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
			_, err := p.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				ID:               cb.ID,
				Status:           *result,
				Locked:           constant.StatusBoolNO,
				Trials:           cb.Trials,
				LastResponseCode: http.StatusOK,
			})

			if _, err := p.callBack.AddCallbackHistory(ctx, dto.CallbackHistory{
				CallbackID:   cb.ID,
				Status:       *result,
				ResponseCode: http.StatusOK,
				RetryCount:   cb.Trials,
			}); err != nil {
				p.logger.Error(ctx,
					"unable to create callback history",
					zap.Error(err),
					zap.String("callback-id", cb.ID.String()))
			}

			return err
		},
		OnFailure: func(ctx context.Context, er error) error {
			var responseCode int
			if whErr, ok := er.(*WebhookError); ok {
				responseCode = whErr.Code
			}
			cb.Trials++
			_, err := p.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				ID:               cb.ID,
				Status:           string(constant.StatusFailed),
				Trials:           cb.Trials,
				Locked:           constant.StatusBoolNO,
				ReasonFailed:     er.Error(),
				LastResponseCode: int64(responseCode),
			})

			if _, err := p.callBack.AddCallbackHistory(ctx, dto.CallbackHistory{
				CallbackID:   cb.ID,
				Status:       string(constant.StatusFailed),
				ResponseCode: int64(responseCode),
				RetryCount:   cb.Trials,
				ReasonFailed: er.Error(),
			}); err != nil {
				p.logger.Error(ctx,
					"unable to create callback history",
					zap.Error(err),
					zap.String("callback-id", cb.ID.String()))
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
			_, err := p.callBack.UpdateCallBackStatus(ctx, dto.CallBack{
				ID:               cb.ID,
				Status:           string(constant.StatusFailed),
				Trials:           cb.Trials,
				ReasonFailed:     er.Error(),
				LastResponseCode: int64(responseCode),
				NextRetryAt:      time.Now().Add(nextRetryAt),
			})

			if _, err := p.callBack.AddCallbackHistory(ctx, dto.CallbackHistory{
				CallbackID:   cb.ID,
				Status:       string(constant.StatusFailed),
				ResponseCode: int64(responseCode),
				RetryCount:   cb.Trials,
				ReasonFailed: er.Error(),
				NextRetryAt:  time.Now().Add(nextRetryAt),
			}); err != nil {
				p.logger.Error(ctx,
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
