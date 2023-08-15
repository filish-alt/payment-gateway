package domain

import (
	"paymentgateway/initiator/platform"
	"paymentgateway/internal/module"
	usersubscription "paymentgateway/internal/module/user_subscription"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Module struct {
	userSubscription module.UserSubscription
}

func InitModule(persistence PersistenceLayer, log logit.Logger, sso platform.PltLayer) Module {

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
