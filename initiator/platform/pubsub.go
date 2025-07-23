package platform

import (
	"paymentgateway/internal/constant"
	mock "paymentgateway/mock/platform/pubsub"
	"paymentgateway/platform"
	"paymentgateway/platform/pubsub"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/go-redsync/redsync/v4"
	"github.com/google/uuid"
	goredislib "github.com/redis/go-redis/v9"
)

func InitPubSub(client *goredislib.Client, res *redsync.Redsync,
	log logit.Logger) platform.PubSub {
	return pubsub.NewPubSub(client, log, uuid.New(), []string{
		string(constant.PubSubPaymentConfirmation),
		string(constant.PubSubCallbackNotify),
		string(constant.PubSubRedisKeyExpired),
	}, res)
}

func InitPubSubMock(client *goredislib.Client, log logit.Logger) platform.PubSub {
	return mock.NewPubSubMock(client, log, uuid.New(), []string{
		string(constant.PubSubPaymentConfirmation),
		string(constant.PubSubCallbackNotify),
		string(constant.PubSubRedisKeyExpired),
	})
}
