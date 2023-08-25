package domain

import (
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/handler/rest/mpesa"
	usersubscription "paymentgateway/internal/handler/rest/user_subscription"
	zemenbank "paymentgateway/internal/handler/rest/zemen_bank"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Handler struct {
	userSubscription rest.UserSubscription
	mpesa            rest.MPesa
	zemenbank        rest.ZemenBank
}

func InitHandler(module Module, log logit.Logger, timeout time.Duration) Handler {
	return Handler{
		userSubscription: usersubscription.NewUserSubscription(log.Named("user-subscription-handler"),
			module.userSubscription, timeout),

		mpesa:     mpesa.Init(module.mpesa, log.Named("mpesa-handler"), timeout),
		zemenbank: zemenbank.Init(module.zemenbank, log.Named("zemen-bank-handler"), timeout),
	}
}
