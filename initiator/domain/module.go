package domain

import (
	"paymentgateway/internal/module"
	"paymentgateway/internal/module/merchant"
	usersubscription "paymentgateway/internal/module/user_subscription"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Module struct {
	userSubscription module.UserSubscription
	merchant         module.Merchant
}

func InitModule(persistence PersistenceLayer, log logit.Logger, _ platform.SSO) Module {

	userSubscription := usersubscription.InitUserSubscription(
		persistence.price,
		persistence.customer,
		persistence.userSubscription,
		log.Named("User Subscription Module"),
	)
	merchant := merchant.InitMerchant(
		persistence.merchant,
		log.Named("User Subscription Module"),
	)
	return Module{
		userSubscription: userSubscription,
		merchant:         merchant,
	}
}
