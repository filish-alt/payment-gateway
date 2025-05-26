package domain

import (
	"paymentgateway/internal/constant"
	"paymentgateway/platform/pubsub"
)

func RegisterPubSubHandler(pubsub pubsub.PubSub, module Module) {
	//Register handler for pubsub
	pubsub.RegisterHandler(module.UserSubscription.WritePaymentVerification, string(constant.PubSubPaymentConfirmation))
	pubsub.RegisterHandler(module.Callback.CallBackHandler, string(constant.PubSubCallbackNotify))
	pubsub.RegisterHandler(module.Callback.ListenExpiredCallback, string(constant.PubSubRedisKeyExpired))
}
