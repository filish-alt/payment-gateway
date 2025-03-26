package platform

import (
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/pubsub"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
)

func InitPubSub(client *redis.Client, log logit.Logger, config state.RedisConfig) pubsub.PubSub {
	return pubsub.NewSubPub(client, log, uuid.New(), []string{
		string(constant.PubSubPaymentConfirmation),
		string(constant.PubSubCallbackNotify),
		string(constant.PubSubRedisKeyExpired),
	})
}
