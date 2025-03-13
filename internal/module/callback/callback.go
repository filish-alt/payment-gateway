package callback

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type callback struct {
	logger                   logit.Logger
	customerPersistance      storage.Customer
	currencyPersistance      storage.Currency
	paymentPersistance       storage.PaymentIntent
	config                   storage.Config
	merchantPersistance      storage.Merchant
	paymentMethodPersistance storage.PaymentMethod
	discount                 storage.Discount
	callBack                 storage.CallBack
	httpClinet               platform.HTTPClient
	redisClient              *redis.Client
}

func NewCallback(logger logit.Logger,
	customerPersistance storage.Customer,
	currencyPersistance storage.Currency,
	paymentPersistance storage.PaymentIntent,
	config storage.Config,
	merchantPersistance storage.Merchant,
	paymentMethodPersistance storage.PaymentMethod,
	discount storage.Discount,
	callBack storage.CallBack,
	httpClinet platform.HTTPClient,
	redisClient *redis.Client,
) module.Callback {
	return &callback{
		logger:                   logger,
		customerPersistance:      customerPersistance,
		currencyPersistance:      currencyPersistance,
		paymentPersistance:       paymentPersistance,
		config:                   config,
		merchantPersistance:      merchantPersistance,
		paymentMethodPersistance: paymentMethodPersistance,
		discount:                 discount,
		callBack:                 callBack,
		httpClinet:               httpClinet,
		redisClient:              redisClient,
	}
}
func (c *callback) CallBackHandler(data string) error {
	ctx := context.Background()
	id, err := uuid.Parse(data)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error parsing callback id")
		c.logger.Error(ctx, "error parsing uuid", zap.Error(err))
		return err
	}
	_, err = c.callBack.GetCallBack(ctx, dto.CallBack{
		ID: id,
	})
	if err != nil {
		return err
	}
	return nil
}
func (c *callback) SetToRedis(callbackID string, retryTime time.Time) error {
	ctx := context.Background()
	err := c.redisClient.Set(ctx, callbackID, retryTime, 0).Err()
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error setting callback to redis")
		c.logger.Error(ctx, "error setting callback to redis", zap.Error(err))
		return err
	}
	return nil
}
