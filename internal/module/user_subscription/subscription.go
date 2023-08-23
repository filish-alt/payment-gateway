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
	telebirrPlatform            platform.Telebirr
	enatBankPlatform            platform.EnatBank
	paymentIntent               storage.PaymentIntent
	logger                      logit.Logger
}

func InitUserSubscription(
	pricePersistance storage.Price,
	customerPersistance storage.Customer,
	userSubscriptionPersistance storage.UserSubscription,
	paymentMethodPersistance storage.PaymentMethod,
	telebirrPlatform platform.Telebirr,
	paymentIntent storage.PaymentIntent,
	enatBankPlatform platform.EnatBank,
	logger logit.Logger) module.UserSubscription {
	return &userSubscription{
		userSubscriptionPersistance: userSubscriptionPersistance,
		pricePersistance:            pricePersistance,
		customerPersistance:         customerPersistance,
		paymentMethodPersistance:    paymentMethodPersistance,
		telebirrPlatform:            telebirrPlatform,
		paymentIntent:               paymentIntent,
		enatBankPlatform:            enatBankPlatform,
		logger:                      logger,
	}
}
