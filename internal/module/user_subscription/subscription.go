package usersubscription

import (
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type userSubscription struct {
	userSubscriptionPersistance storage.UserSubscription
	pricePersistance            storage.Price
	customerPersistance         storage.Customer
	paymentMethodPersistance    storage.PaymentMethod
	logger                      logit.Logger
	enatbank                    platform.EnatBank
	paymentIntent               storage.PaymentIntent
}

func InitUserSubscription(
	pricePersistance storage.Price,
	customerPersistance storage.Customer,
	userSubscriptionPersistance storage.UserSubscription,
	paymentMethodPersistance storage.PaymentMethod,
	enatbank platform.EnatBank,
	paymentIntent storage.PaymentIntent,
	logger logit.Logger) module.UserSubscription {
	return &userSubscription{
		userSubscriptionPersistance: userSubscriptionPersistance,
		pricePersistance:            pricePersistance,
		customerPersistance:         customerPersistance,
		paymentMethodPersistance:    paymentMethodPersistance,
		enatbank:                    enatbank,
		paymentIntent:               paymentIntent,
		logger:                      logger,
	}
}
