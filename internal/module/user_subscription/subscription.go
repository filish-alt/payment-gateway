package usersubscription

import (
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type userSubscription struct {
	userSubscriptionPersistance              storage.UserSubscription
	pricePersistance                         storage.Price
	customerPersistance                      storage.Customer
	paymentMethodPersistance                 storage.PaymentMethod
	mandatePersistance                       storage.Mandate
	userSubscriptionPaymentMethodPersistance storage.UserSubscriptionPaymentMethod
	logger                                   logit.Logger
}

func InitUserSubscription(
	pricePersistance storage.Price,
	customerPersistance storage.Customer,
	userSubscriptionPersistance storage.UserSubscription,
	paymentMethodPersistance storage.PaymentMethod,
	mandatePersistance storage.Mandate,
	userSubscriptionPaymentMethodPersistance storage.UserSubscriptionPaymentMethod,
	logger logit.Logger) module.UserSubscription {
	return &userSubscription{
		userSubscriptionPersistance:              userSubscriptionPersistance,
		pricePersistance:                         pricePersistance,
		customerPersistance:                      customerPersistance,
		paymentMethodPersistance:                 paymentMethodPersistance,
		mandatePersistance:                       mandatePersistance,
		userSubscriptionPaymentMethodPersistance: userSubscriptionPaymentMethodPersistance,
		logger:                                   logger,
	}
}
