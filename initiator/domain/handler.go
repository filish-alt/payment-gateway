package domain

import (
	"paymentgateway/internal/handler/rest"
	usersubscription "paymentgateway/internal/handler/rest/user_subscription"
	"paymentgateway/platform/logger"
	"time"
)

type Handler struct {
	userSubscription rest.UserSubscription
	//EnatSubscriptio  rest.EnatBankSubscription
}

func InitHandler(module Module, log logger.Logger, timeout time.Duration) Handler {
	return Handler{
		userSubscription: usersubscription.NewUserSubscription(log.Named("User Subscription Handler"),
			module.userSubscription, timeout),
		//EnatSubscriptio: subscription.InitSubscription(log.Named("enat-bank-subscription-handler"), timeout),
	}
}
