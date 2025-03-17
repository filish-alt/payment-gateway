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
	redisClient                 *redis.Client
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
	redisClient *redis.Client,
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
	//Todo: send callBack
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
func (c *callback) ListenExpiredCallback(ctx context.Context, payload []byte) {
	res := string(payload)
	callBackID, err := uuid.Parse(res)
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error parsing callback id")
		c.logger.Error(ctx, "error parsing uuid", zap.Error(err))
		return
	}
	c.logger.Error(ctx, "callback expired", zap.String("callback_id", callBackID.String()))
	_, err = c.callBack.GetCallBack(ctx, dto.CallBack{
		ID: callBackID,
	})
	if err != nil {
		err = errors.ErrInternalServerError.Wrap(err, "error get callback")
		c.logger.Error(ctx, "error ", zap.Error(err))
		return
	}
	//Todo: send callBack
	//implement the logic here
}
