package domain

import (
	"paymentgateway/initiator/platform"
	"paymentgateway/internal/module"
	usersubscription "paymentgateway/internal/module/user_subscription"
	"paymentgateway/platform/logger"
)

type Module struct {
	userSubscription module.UserSubscription
}

func InitModule(persistence persistence, log logger.Logger, sso platform.PlatformLayer) Module {

	userSubscription := usersubscription.InitUserSubscription(
		persistence.price,
		persistence.customer,
		persistence.userSubscription,
		log.Named("user-subscription-module"),
	)
	return Module{
		userSubscription: userSubscription,
	}
}
