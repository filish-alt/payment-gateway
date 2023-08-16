package domain

import (
	"paymentgateway/initiator/platform"
	"paymentgateway/internal/module"
	"paymentgateway/internal/module/mpesa"
	usersubscription "paymentgateway/internal/module/user_subscription"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Module struct {
	userSubscription module.UserSubscription
	mpesa            module.MPesa
}

func InitModule(persistence PersistenceLayer, log logit.Logger, platform platform.Layer) Module {

	return Module{
		userSubscription: usersubscription.InitUserSubscription(
			persistence.price,
			persistence.customer,
			persistence.userSubscription,
			persistence.paymentMethod,
			persistence.mandate,
			persistence.userSubscriptionPaymentMethod,
			platform.Telebirr,
			persistence.PaymentIntent,
			log.Named("user-subscription-module"),
		),
		mpesa: mpesa.Init(log.Named("mpesa-module"), persistence.mpesa, platform.MPesa),
	}
}
