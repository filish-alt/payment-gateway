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
	merchantPersistance         storage.Merchant
	productPersistance          storage.Product
	customerPersistance         storage.Customer
	paymentMethodPersistance    storage.PaymentMethod
	telebirrPlatform            platform.Telebirr
	paymentIntent               storage.PaymentIntent
	logger                      logit.Logger
	enatbank                    platform.EnatBank
}

func InitUserSubscription(
	pricePersistance storage.Price,
	merchantPersistance storage.Merchant,
	productPersistance storage.Product,
	customerPersistance storage.Customer,
	userSubscriptionPersistance storage.UserSubscription,
	paymentMethodPersistance storage.PaymentMethod,
	enatbank platform.EnatBank,
	telebirrPlatform platform.Telebirr,
	paymentIntent storage.PaymentIntent,
	logger logit.Logger) module.UserSubscription {
	return &userSubscription{
		userSubscriptionPersistance: userSubscriptionPersistance,
		pricePersistance:            pricePersistance,
		customerPersistance:         customerPersistance,
		paymentMethodPersistance:    paymentMethodPersistance,
		enatbank:                    enatbank,
		telebirrPlatform:            telebirrPlatform,
		paymentIntent:               paymentIntent,
		logger:                      logger,
		merchantPersistance:         merchantPersistance,
		productPersistance:          productPersistance,
	}
}
