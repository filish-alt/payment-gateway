package domain

import (
	"paymentgateway/internal/module"
	usersubscription "paymentgateway/internal/module/user_subscription"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type Module struct {
	userSubscription module.UserSubscription
}

func InitModule(persistence PersistenceLayer, log logger.Logger, sso platform.SSO) Module {

	userSubscription := usersubscription.InitUserSubscription(
		persistence.price,
		persistence.customer,
		persistence.userSubscription,
		log.Named("User Subscription Module"),
	)
	return Module{
		userSubscription: userSubscription,
	}
}
