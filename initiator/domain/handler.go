package domain

import (
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/handler/rest/merchant"
	usersubscription "paymentgateway/internal/handler/rest/user_subscription"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Handler struct {
	userSubscription rest.UserSubscription
	merchant         rest.Merchant
}

func InitHandler(module Module, log logit.Logger, timeout time.Duration) Handler {
	return Handler{
		userSubscription: usersubscription.NewUserSubscription(log.Named("User Subscription Handler"),
			module.userSubscription, timeout),
		merchant: merchant.NewMerchant(log.Named("User Subscription Handler"),
			module.merchant, timeout),
	}
}
