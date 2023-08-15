package domain

import (
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/handler/rest/price"
	usersubscription "paymentgateway/internal/handler/rest/user_subscription"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Handler struct {
	userSubscription rest.UserSubscription
	priceconfig      rest.PriceConfig
}

func InitHandler(module Module, log logit.Logger, timeout time.Duration) Handler {
	return Handler{
		userSubscription: usersubscription.NewUserSubscription(log.Named("User Subscription Handler"),
			module.userSubscription, timeout),
		priceconfig: price.InitPriceConfig(module.priceConfig, log.Named("price-config-handler"), timeout),
	}
}
