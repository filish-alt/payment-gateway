




package usersubscription

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"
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
	teleBirrConfig   state.TLConfig
	airtimeConfig    state.AirtimeConfig
	smsConfig        state.SMSCred
	userPersistence  storage.Users

	// Storage
	userSubscriptionPersistence storage.UserSubscription
	pricePersistence            storage.Price
	merchantPersistence         storage.Merchant
	productPersistence          storage.Product
	customerPersistence         storage.Customer
	paymentMethodPersistence    storage.PaymentMethod
	paymentIntent               storage.PaymentIntent
	callBack                    storage.CallBack
	Discount                    storage.Discount
	config                      storage.Config

	// Platform
	telebirrPlatform platform.Telebirr
	enatBankPlatform platform.EnatBank
	httpClient       platform.HTTPClient
	etswitch         platform.EtSwitch
	airtimeplatform  platform.Airtime
	sms              platform.SMS

	// logger
	logger logit.Logger

	// Clients
	acc accounting_client.AccountingClient

	// TopayURl string
	topayURL        string
	manager         nexus.NexusManager
	pubsub          platform.PubSub
	ExpireTime      string
	paymentProvider storage.PaymentProvider
	cleanUp         CleanUpDurationsOptions
	accounting      storage.Accounts
	wallet          storage.Wallet

	retryConfig RetryConfig

	sso platform.SSO
}
type CleanUpDurationsOptions struct {
	ExpiredSubscriptions Boundaries
}

type Boundaries struct {
	UpperLimit time.Duration
	LowerLimit time.Duration
}

func InitUserSubscription(
	teleBirrConfig state.TLConfig,
	pricePersistence storage.Price,
	merchantPersistence storage.Merchant,
	productPersistence storage.Product,
	customerPersistence storage.Customer,
	userSubscriptionPersistence storage.UserSubscription,
	paymentMethodPersistence storage.PaymentMethod,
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
	pubsub platform.PubSub,
	paymentProvider storage.PaymentProvider,
	cleanUp CleanUpDurationsOptions,
	accounting storage.Accounts,
	airtimeConfig state.AirtimeConfig,
	airtimeplatform platform.Airtime,
	sms platform.SMS,
	smsConfig state.SMSCred,
	wallet storage.Wallet,
	retryConfig RetryConfig,
	sso platform.SSO,
	userPersistence storage.Users,
) module.UserSubscription {
	return &userSubscription{
		teleBirrConfig:              teleBirrConfig,
		userSubscriptionPersistence: userSubscriptionPersistence,
		pricePersistence:            pricePersistence,
		customerPersistence:         customerPersistence,
		paymentMethodPersistence:    paymentMethodPersistence,
		telebirrPlatform:            telebirrPlatform,
		paymentIntent:               paymentIntent,
		enatBankPlatform:            enatBankPlatform,
		logger:                      logger,
		merchantPersistence:         merchantPersistence,
		productPersistence:          productPersistence,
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
		paymentProvider:             paymentProvider,
		cleanUp:                     cleanUp,
		accounting:                  accounting,
		airtimeConfig:               airtimeConfig,
		airtimeplatform:             airtimeplatform,
		sms:                         sms,
		smsConfig:                   smsConfig,
		wallet:                      wallet,
		retryConfig:                 retryConfig,
		sso:                         sso,
		userPersistence:             userPersistence,
	}
}
