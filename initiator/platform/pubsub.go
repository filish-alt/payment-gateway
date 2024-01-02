package platform

import (
	"paymentgateway/platform/pubsub"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/go-redis/redis/v8"
	"github.com/google/uuid"
	"github.com/spf13/viper"
)

func InitPubSub(client *redis.Client, log logit.Logger) pubsub.PubSub {
	return pubsub.NewSubPub(client, log, uuid.New(), viper.GetString("redis.subscriber"))
}
