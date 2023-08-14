package domain

import (
	"time"

	"paymentgateway/internal/handler/rest"
	usersubscription "paymentgateway/internal/handler/rest/user_subscription"
	"paymentgateway/platform/logger"
)

type Handler struct {
	userSubscription rest.UserSubscription
}

func InitHandler(module Module, log logger.Logger, timeout time.Duration) Handler {
	return Handler{
		userSubscription: usersubscription.NewUserSubscription(log.Named("user-subscription-handler"),
			module.userSubscription, timeout),
	}
}
