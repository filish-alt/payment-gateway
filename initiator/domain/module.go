package domain

import (
	"paymentgateway/internal/module"
	usersubscription "paymentgateway/internal/module/user_subscription"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Module struct {
	userSubscription module.UserSubscription
}

func InitModule(persistence PersistenceLayer, log logit.Logger, _ platform.SSO) Module {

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
