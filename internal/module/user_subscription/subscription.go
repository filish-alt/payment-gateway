package usersubscription

import (
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type userSubscription struct {
	teleBirrConfig              telebirr.TLConfig
	userSubscriptionPersistance storage.UserSubscription
	pricePersistance            storage.Price
	merchantPersistance         storage.Merchant
	productPersistance          storage.Product
	customerPersistance         storage.Customer
	paymentMethodPersistance    storage.PaymentMethod
	telebirrPlatform            platform.Telebirr
	enatBankPlatform            platform.EnatBank
	paymentIntent               storage.PaymentIntent
	logger                      logit.Logger
	enatbank                    platform.EnatBank
}

func InitUserSubscription(
	teleBirrConfig telebirr.TLConfig,
	pricePersistance storage.Price,
	merchantPersistance storage.Merchant,
	productPersistance storage.Product,
	customerPersistance storage.Customer,
	userSubscriptionPersistance storage.UserSubscription,
	paymentMethodPersistance storage.PaymentMethod,
	enatbank platform.EnatBank,
	telebirrPlatform platform.Telebirr,
	paymentIntent storage.PaymentIntent,
	enatBankPlatform platform.EnatBank,
	logger logit.Logger) module.UserSubscription {
	return &userSubscription{
		teleBirrConfig:              teleBirrConfig,
		userSubscriptionPersistance: userSubscriptionPersistance,
		pricePersistance:            pricePersistance,
		customerPersistance:         customerPersistance,
		paymentMethodPersistance:    paymentMethodPersistance,
		enatbank:                    enatbank,
		telebirrPlatform:            telebirrPlatform,
		paymentIntent:               paymentIntent,
		enatBankPlatform:            enatBankPlatform,
		logger:                      logger,
		merchantPersistance:         merchantPersistance,
		productPersistance:          productPersistance,
	}
}
