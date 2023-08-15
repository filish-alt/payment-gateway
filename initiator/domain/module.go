package domain

import (
	"paymentgateway/internal/module"
	"paymentgateway/internal/module/price"
	usersubscription "paymentgateway/internal/module/user_subscription"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Module struct {
	userSubscription module.UserSubscription
	priceConfig      module.PriceConfig
}

func InitModule(persistence PersistenceLayer, log logit.Logger, _ platform.SSO) Module {

	userSubscription := usersubscription.InitUserSubscription(
		persistence.price,
		persistence.customer,
		persistence.userSubscription,
		log.Named("User Subscription Module"),
	)
	priceconfg := price.InitPrice(persistence.price, log)
	return Module{
		userSubscription: userSubscription,
		priceConfig:      priceconfg,
	}
}
