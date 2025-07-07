package platform

import (
	"paymentgateway/internal/constant"
	mock "paymentgateway/mock/platform/pubsub"
	"paymentgateway/platform"
	"paymentgateway/platform/pubsub"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

func InitPubSub(client *redis.Client, log logit.Logger) platform.PubSub {
	return pubsub.NewPubSub(client, log, uuid.New(), []string{
		string(constant.PubSubPaymentConfirmation),
		string(constant.PubSubCallbackNotify),
		string(constant.PubSubRedisKeyExpired),
	})
}

func InitPubSubMock(client *redis.Client, log logit.Logger) platform.PubSub {
	return mock.NewPubSubMock(client, log, uuid.New(), []string{
		string(constant.PubSubPaymentConfirmation),
		string(constant.PubSubCallbackNotify),
		string(constant.PubSubRedisKeyExpired),
	})
}
