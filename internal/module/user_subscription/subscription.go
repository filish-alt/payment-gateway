package usersubscription

import (
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/logger"
)

type userSubscription struct {
	userSubscriptionPersistance storage.UserSubscription
	pricePersistance            storage.Price
	customerPersistance         storage.Customer
	logger                      logger.Logger
}

func InitUserSubscription(
	pricePersistance storage.Price,
	customerPersistance storage.Customer,
	userSubscriptionPersistance storage.UserSubscription,
	logger logger.Logger) module.UserSubscription {
	return &userSubscription{
		userSubscriptionPersistance: userSubscriptionPersistance,
		pricePersistance:            pricePersistance,
		customerPersistance:         customerPersistance,
		logger:                      logger,
	}
}
