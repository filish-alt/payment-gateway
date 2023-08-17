package usersubscription

import (
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type userSubscription struct {
	logger         logit.Logger
	module         module.UserSubscription
	contextTimeout time.Duration
}

func NewUserSubscription(logger logit.Logger,
	module module.UserSubscription,
	contextTimeout time.Duration) rest.UserSubscription {
	return &userSubscription{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}
