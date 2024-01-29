package usersubscription

import (
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
	"paymentgateway/platform/pubsub"
	"time"

	"dev.azure.com/2f-capital/go-packages/accounting_client.git"
	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/nexus.git"
)

type userSubscription struct {
	// States
	accountingParams state.AccountingParams
	enatBankParams   state.EnatBankConfig
	etSwitchConfig   state.EtSwitchConfig
	teleBirrConfig   telebirr.TLConfig

	// Storage
	userSubscriptionPersistance storage.UserSubscription
	pricePersistance            storage.Price
	merchantPersistance         storage.Merchant
	productPersistance          storage.Product
	customerPersistance         storage.Customer
	paymentMethodPersistance    storage.PaymentMethod
	paymentIntent               storage.PaymentIntent
	callBack                    storage.CallBack
	Discount                    storage.Discount
	config                      storage.Config

	// Platform
	telebirrPlatform platform.Telebirr
	enatBankPlatform platform.EnatBank
	httpClient       platform.HTTPClient
	etswitch         platform.EtSwitch

	// logger
	logger logit.Logger

	// Clients
	acc accounting_client.AccountingClient

	// TopayURl string
	topayURL        string
	eventType       string
	manager         nexus.NexusManager
	pubsub          pubsub.PubSub
	ExpireTime      string
	paymentProvider storage.PaymentProvider
	cleanUp         CleanUpDurationsOptions
}
type CleanUpDurationsOptions struct {
	ExpiredSubscriptions Boundaries
}

type Boundaries struct {
	UpperLimit time.Duration
	LowerLimit time.Duration
}

func InitUserSubscription(
	teleBirrConfig telebirr.TLConfig,
	pricePersistance storage.Price,
	merchantPersistance storage.Merchant,
	productPersistance storage.Product,
	customerPersistance storage.Customer,
	userSubscriptionPersistance storage.UserSubscription,
	paymentMethodPersistance storage.PaymentMethod,
	telebirrPlatform platform.Telebirr,
	paymentIntent storage.PaymentIntent,
	enatBankPlatform platform.EnatBank,
	logger logit.Logger,
	acc accounting_client.AccountingClient,
	aacountingParams state.AccountingParams,
	enatBankParams state.EnatBankConfig,
	cbs storage.CallBack,
	Discount storage.Discount,
	hc platform.HTTPClient,
	topayURL string,
	etswitch platform.EtSwitch,
	manager nexus.NexusManager,
	etSwitchConfig state.EtSwitchConfig,
	config storage.Config,
	pubsub pubsub.PubSub,
	eventType string,
	ExpireTime string,
	paymentProvider storage.PaymentProvider,
	cleanUp CleanUpDurationsOptions,
) module.UserSubscription {
	return &userSubscription{
		teleBirrConfig:              teleBirrConfig,
		userSubscriptionPersistance: userSubscriptionPersistance,
		pricePersistance:            pricePersistance,
		customerPersistance:         customerPersistance,
		paymentMethodPersistance:    paymentMethodPersistance,
		telebirrPlatform:            telebirrPlatform,
		paymentIntent:               paymentIntent,
		enatBankPlatform:            enatBankPlatform,
		logger:                      logger,
		merchantPersistance:         merchantPersistance,
		productPersistance:          productPersistance,
		acc:                         acc,
		accountingParams:            aacountingParams,
		callBack:                    cbs,
		httpClient:                  hc,
		Discount:                    Discount,
		enatBankParams:              enatBankParams,
		topayURL:                    topayURL,
		etswitch:                    etswitch,
		manager:                     manager,
		etSwitchConfig:              etSwitchConfig,
		config:                      config,
		pubsub:                      pubsub,
		eventType:                   eventType,
		ExpireTime:                  ExpireTime,
		paymentProvider:             paymentProvider,
		cleanUp:                     cleanUp,
	}
}
