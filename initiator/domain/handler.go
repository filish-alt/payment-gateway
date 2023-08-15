package domain

import (
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/handler/rest/mpesa"
	"paymentgateway/internal/handler/rest/price"
	usersubscription "paymentgateway/internal/handler/rest/user_subscription"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Handler struct {
	userSubscription rest.UserSubscription
	priceconfig      rest.PriceConfig
	mpesa            rest.MPesa
}

func InitHandler(module Module, log logit.Logger, timeout time.Duration) Handler {
	return Handler{
		userSubscription: usersubscription.NewUserSubscription(log.Named("user-subscription-handler"),
			module.userSubscription, timeout),
		priceconfig: price.InitPriceConfig(module.priceConfig, log.Named("price-config-handler"), timeout),

		mpesa: mpesa.Init(module.mpesa, log.Named("mpesa-handler"), timeout),
	}
}
