package callback

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	goredislib "github.com/redis/go-redis/v9"
	"go.uber.org/zap"
)

type callback struct {
	logger                      logit.Logger
	customerPersistance         storage.Customer
	currencyPersistance         storage.Currency
	paymentIntent               storage.PaymentIntent
	userSubscriptionPersistance storage.UserSubscription
	config                      storage.Config
	merchantPersistance         storage.Merchant
	paymentMethodPersistance    storage.PaymentMethod
	discount                    storage.Discount
	callBack                    storage.CallBack
	httpClinet                  platform.HTTPClient
	redisClient                 *goredislib.Client
	promiseConfig               promise.RetryParams
	callBackConfig              state.CallBackConfig
}

func NewCallback(logger logit.Logger,
	customerPersistance storage.Customer,
	currencyPersistance storage.Currency,
	paymentIntent storage.PaymentIntent,
	userSubscriptionPersistance storage.UserSubscription,
	config storage.Config,
	merchantPersistance storage.Merchant,
	paymentMethodPersistance storage.PaymentMethod,
	discount storage.Discount,
	callBack storage.CallBack,
	httpClinet platform.HTTPClient,
	redisClient *goredislib.Client,
	promiseConfig promise.RetryParams,
	callBackConfig state.CallBackConfig,
) module.Callback {
	return &callback{
		logger:                      logger,
		customerPersistance:         customerPersistance,
		currencyPersistance:         currencyPersistance,
		paymentIntent:               paymentIntent,
		userSubscriptionPersistance: userSubscriptionPersistance,
		config:                      config,
		merchantPersistance:         merchantPersistance,
		paymentMethodPersistance:    paymentMethodPersistance,
		discount:                    discount,
		callBack:                    callBack,
		httpClinet:                  httpClinet,
		redisClient:                 redisClient,
		promiseConfig:               promiseConfig,
		callBackConfig:              callBackConfig,
	}
}
func (c *callback) CallBackHandler(ctx context.Context, payload []byte) {
	data := string(payload)

	id, err := uuid.Parse(data)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error parsing callback id")
		c.logger.Error(ctx, "error parsing uuid", zap.Error(err))

		return
	}

	cb, err := c.callBack.GetCallBack(ctx, dto.CallBack{
		ID: id,
	})
	if err != nil {
		return
	}

	if cb.Locked == constant.StatusBoolYes {
		err = errors.ErrBadRequest.New("callback is currently locked and cannot be triggered")
		c.logger.Warn(ctx, "callback is currently locked and cannot be triggered",
			zap.Error(err), zap.String("callback-id", cb.ID.String()))

		return
	}

	if cb.Status == string(constant.StatusSucceeded) {
		err = errors.ErrInternalServerError.New("callback is already succeeded")
		c.logger.Error(ctx, "callback is already succeeded", zap.Error(err),
			zap.String("callback-status", cb.Status))

		return
	}

	cb, err = c.callBack.UpdateCallBack(ctx, dto.CallBack{
		ID:     cb.ID,
		Locked: constant.StatusBoolYes,
	})
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error updating callback")
		c.logger.Error(ctx, "error updating callback ", zap.Error(err))

		return
	}

	if err := c.ProcessCallBack(ctx, cb); err != nil {
		return
	}
}

func (c *callback) SetToRedis(callbackID string, retryTime time.Time) error {
	ctx := context.Background()

	var nextRetryTime time.Duration
	if time.Now().After(retryTime) {
		nextRetryTime = time.Until(time.Now().Add(time.Minute))
	} else {
		nextRetryTime = time.Until(retryTime)
	}

	callbackKey := fmt.Sprintf("%v%v%v", constant.EventCallbackExpired, constant.SplitterColon, callbackID)

	err := c.redisClient.Set(ctx, callbackKey, callbackKey, nextRetryTime).Err()
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error setting callback to redis")
		c.logger.Error(ctx, "error setting callback to redis", zap.Error(err))

		return err
	}

	return nil
}

func (c *callback) ListenExpiredCallback(ctx context.Context, payload []byte) {
	res := string(payload)

	callBackID, err := uuid.Parse(res)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error parsing callback id")
		c.logger.Error(ctx, "error parsing uuid", zap.Error(err))

		return
	}

	c.logger.Info(ctx, "callback expired", zap.String("callback_id", callBackID.String()))

	cb, err := c.callBack.GetCallBack(ctx, dto.CallBack{
		ID: callBackID,
	})
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error get callback")
		c.logger.Error(ctx, "error get callback ", zap.Error(err))

		return
	}

	if cb.Locked == constant.StatusBoolYes {
		err = errors.ErrBadRequest.New("callback is currently locked and cannot be triggered")
		c.logger.Warn(ctx, "callback is currently locked and cannot be triggered",
			zap.Error(err), zap.String("callback-id", callBackID.String()))

		return
	}

	if cb.Status != string(constant.StatusFailed) && cb.Status != string(constant.StatusArchieved) {
		err = errors.ErrInternalServerError.New("callback status must be either failed or archived")
		c.logger.Error(ctx, "callback status must be either failed or archived", zap.Error(err),
			zap.String("callback-status", cb.Status))

		return
	}

	cb, err = c.callBack.UpdateCallBack(ctx, dto.CallBack{
		ID:     cb.ID,
		Locked: constant.StatusBoolYes,
	})
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error updating callback")
		c.logger.Error(ctx, "error updating callback ", zap.Error(err))

		return
	}

	if err := c.ProcessCallBack(ctx, cb); err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error while processing callback")
		c.logger.Error(ctx, "error while processing callback", zap.Error(err),
			zap.String("callback-id", cb.ID.String()))

		return
	}
}

func (c *callback) InitiateFailedCallbacks(ctx context.Context) {
	callbacks, err := c.callBack.GetFailedCallbacks(ctx)
	if err != nil {
		c.logger.Error(ctx, "error getting failed callbacks", zap.Error(err))
	}

	for _, cb := range callbacks {
		if _, err := c.callBack.UpdateCallBack(ctx, dto.CallBack{
			ID:     cb.ID,
			Locked: constant.StatusBoolNO,
		}); err != nil {
			continue
		}

		if err := c.SetToRedis(cb.ID.String(), cb.NextRetryAt); err != nil {
			continue
		}
	}
}

func (c *callback) TiggerCallbackByID(ctx context.Context, callbackID string, domain string) error {
	cID, err := uuid.Parse(callbackID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "unable to parse callback id")
		c.logger.Error(ctx, "error while parsing callback id",
			zap.Error(err), zap.String("callback-id", callbackID))

		return err
	}

	callback, err := c.callBack.GetCallBack(ctx, dto.CallBack{
		ID: cID,
	})
	if err != nil {
		return err
	}

	if callback.Status == string(constant.StatusSucceeded) {
		err = errors.ErrBadRequest.Wrap(err, "callback has already succeeded and cannot be triggered again")
		c.logger.Error(ctx,
			"callback has already succeeded and cannot be triggered again",
			zap.Error(err), zap.String("callback-id", callbackID))

		return err
	}

	if callback.Locked == constant.StatusBoolYes {
		err = errors.ErrBadRequest.New("callback is currently locked and cannot be triggered")
		c.logger.Error(ctx,
			"callback is currently locked and cannot be triggered",
			zap.Error(err), zap.String("callback-id", callbackID))

		return err
	}

	if domain == string(constant.Merchant) {
		// Check if the callback trigger count has exceeded the limit
		if callback.TriggerCount >= c.callBackConfig.TriggerLimit {
			err = errors.ErrBadRequest.New("callback trigger limit exceeded")
			c.logger.Error(ctx, "callback trigger limit exceeded",
				zap.Error(err), zap.String("callback-id", callbackID),
				zap.Int64("trigger-count", callback.TriggerCount),
				zap.Int64("trigger-limit", c.callBackConfig.TriggerLimit))

			return err
		}
		// Update the callback trigger count
		if _, err := c.callBack.UpdateCallBack(ctx, dto.CallBack{
			ID:           callback.ID,
			TriggerCount: callback.TriggerCount + 1,
		}); err != nil {
			err = errors.ErrUnableToUpdate.Wrap(err, "error updating callback")
			c.logger.Error(ctx, "error updating callback",
				zap.Error(err), zap.String("callback-id", callbackID))

			return err
		}
	}

	return c.SetToRedis(callbackID, time.Now().Add(1*time.Second))
}

func (c *callback) GetCallbackList(ctx context.Context,
	param pagewave.PgnFltQueryParams) ([]dto.CallBack, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:          "merchant_id",
			Type:          pagewave.String,
			DisableSearch: true,
		},
		{
			Name:          "transaction_id",
			Type:          pagewave.String,
			DisableSearch: true,
		},
		{
			Name: "payment_type",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.PaymentTypeOneTime),
				string(constant.PaymentTypeRecurring),
				string(constant.PaymentTypeBiller),
				string(constant.PaymentTypeCancel),
			},
		},
		{
			Name: "payment_provider",
			Type: pagewave.String,
		},
		{
			Name: "trials",
			Type: pagewave.Number,
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusProcessing),
				string(constant.StatusSucceeded),
				string(constant.StatusFailed),
			},
		},
		{
			Name: "url",
			Type: pagewave.String,
		},
		{
			Name: "method",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.MethodPost),
				string(constant.MethodPatch),
				string(constant.MethodPut),
			},
		},
		{
			Name: "call_back_action",
			Type: pagewave.String,
		},
		{
			Name: "source",
			Type: pagewave.String,
		},
		{
			Name:          "payment_intent_id",
			Type:          pagewave.String,
			DisableSearch: true,
		},
		{
			Name:          "user_subscription_id",
			Type:          pagewave.String,
			DisableSearch: true,
		},
		{
			Name: "locked",
			Type: pagewave.Boolean,
		},
		{
			Name: "reason_failed",
			Type: pagewave.String,
		},
		{
			Name: "last_response_code",
			Type: pagewave.Number,
		},
		{
			Name: "next_retry_at",
			Type: pagewave.Date,
		},
		{
			Name: "created_at",
			Type: pagewave.Date,
		},
		{
			Name: "updated_at",
			Type: pagewave.Date,
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		c.logger.Error(ctx, "invalid filter params provided", zap.Error(err))

		return nil, nil, err
	}

	return c.callBack.GetCallbackList(ctx, filter)
}

func (c *callback) GetCallbackHistoryList(ctx context.Context,
	param pagewave.PgnFltQueryParams) ([]dto.CallbackHistory, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:          "callback_id",
			Type:          pagewave.String,
			DBName:        "ch.callback_id",
			DisableSearch: true,
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusFailed),
				string(constant.StatusSucceeded),
			},
			DBName: "ch.status",
		},
		{
			Name:   "response_code",
			Type:   pagewave.Number,
			DBName: "ch.response_code",
		},
		{
			Name:   "retry_count",
			Type:   pagewave.Number,
			DBName: "ch.retry_count",
		},
		{
			Name:   "reason_failed",
			Type:   pagewave.String,
			DBName: "ch.reason_failed",
		},
		{
			Name:   "next_retry_at",
			Type:   pagewave.Date,
			DBName: "ch.next_retry_at",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "ch.created_at",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "ch.updated_at",
		},
		{
			Name:          "merchant_id",
			Type:          pagewave.String,
			DBName:        "cb.merchant_id",
			DisableSearch: true,
		},
		{
			Name:          "transaction_id",
			Type:          pagewave.String,
			DBName:        "cb.transaction_id",
			DisableSearch: true,
		},
		{
			Name: "payment_type",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.PaymentTypeOneTime),
				string(constant.PaymentTypeRecurring),
				string(constant.PaymentTypeBiller),
				string(constant.PaymentTypeCancel),
			},
			DBName: "cb.payment_type",
		},
		{
			Name:   "payment_provider",
			Type:   pagewave.String,
			DBName: "cb.payment_provider",
		},
		{
			Name:   "trials",
			Type:   pagewave.Number,
			DBName: "cb.trials",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.StatusProcessing),
				string(constant.StatusSucceeded),
				string(constant.StatusFailed),
			},
			DBName: "cb.status",
		},
		{
			Name:   "url",
			Type:   pagewave.String,
			DBName: "cb.url",
		},
		{
			Name: "method",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.MethodPost),
				string(constant.MethodPatch),
				string(constant.MethodPut),
			},
			DBName: "cb.method",
		},
		{
			Name:   "call_back_action",
			Type:   pagewave.String,
			DBName: "cb.call_back_action",
		},
		{
			Name:   "source",
			Type:   pagewave.String,
			DBName: "cb.source",
		},
		{
			Name:          "payment_intent_id",
			Type:          pagewave.String,
			DBName:        "cb.payment_intent_id",
			DisableSearch: true,
		},
		{
			Name:          "user_subscription_id",
			Type:          pagewave.String,
			DBName:        "cb.user_subscription_id",
			DisableSearch: true,
		},
		{
			Name:   "locked",
			Type:   pagewave.Boolean,
			DBName: "cb.locked",
		},
		{
			Name:   "reason_failed",
			Type:   pagewave.String,
			DBName: "cb.reason_failed",
		},
		{
			Name:   "last_response_code",
			Type:   pagewave.Number,
			DBName: "cb.last_response_code",
		},
		{
			Name:   "next_retry_at",
			Type:   pagewave.Date,
			DBName: "cb.next_retry_at",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "cb.created_at",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "cb.updated_at",
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		c.logger.Error(ctx, "invalid filter params provided", zap.Error(err))

		return nil, nil, err
	}

	return c.callBack.GetCallbackHistoryList(ctx, filter)
}
