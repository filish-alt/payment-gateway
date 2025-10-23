package domain

import (
	"paymentgateway/initiator/foundation"
	"paymentgateway/initiator/platform"
	"paymentgateway/internal/module"
	"paymentgateway/internal/module/account"
	"paymentgateway/internal/module/activitylog"
	"paymentgateway/internal/module/asset"
	"paymentgateway/internal/module/auth"
	"paymentgateway/internal/module/bill_share"
	"paymentgateway/internal/module/biller"
	"paymentgateway/internal/module/callback"
	"paymentgateway/internal/module/config"
	"paymentgateway/internal/module/cron"
	"paymentgateway/internal/module/currency"
	"paymentgateway/internal/module/customer"
	"paymentgateway/internal/module/discount"
	"paymentgateway/internal/module/merchant"
	paymentprovider "paymentgateway/internal/module/paymentProvider"
	paymentintent "paymentgateway/internal/module/payment_intent"
	paymentrequest "paymentgateway/internal/module/payment_request"
	"paymentgateway/internal/module/paymentlink"
	"paymentgateway/internal/module/wallet"

	paymentmethods "paymentgateway/internal/module/payment_methods"
	"paymentgateway/internal/module/payout"
	"paymentgateway/internal/module/permission"
	"paymentgateway/internal/module/price"
	"paymentgateway/internal/module/product"
	"paymentgateway/internal/module/role"
	"paymentgateway/internal/module/transfer"
	"paymentgateway/internal/module/user"
	usersubscription "paymentgateway/internal/module/user_subscription"
	zemenbank "paymentgateway/internal/module/zemen_bank"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/nexus.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	goredislib "github.com/redis/go-redis/v9"
	"github.com/spf13/viper"
)

type Module struct {
	UserSubscription module.UserSubscription
	priceConfig      module.PriceConfig
	merchant         module.Merchant
	product          module.Product
	paymentMethod    module.PaymentMethod
	cron             module.Cron
	zemenbank        module.ZemenBank
	customer         module.Customer
	currency         module.Currency
	PayOut           module.PayOut
	Auth             module.Auth
	Discount         module.Discount
	role             module.Role
	user             module.User
	Permission       module.Permission
	PaymentIntent    module.PaymentIntent
	asset            module.Asset
	transfer         module.Transfer
	config           module.Config
	paymentProvider  module.PaymentProvider
	Biller           module.Biller
	Callback         module.Callback
	Account          module.Account
	Wallet           module.Wallet
	ActivityLog      module.ActivityLog
	PaymentLink      module.PaymentLink
	billShare        module.BillShare
	PaymentRequest   module.PaymentRequest
	ephemeralQR      module.EphemeralQR
	userEphemeralQR  module.UserEphemeralQR
}

func InitModule(persistence PersistenceLayer, manager nexus.NexusManager,
	log logit.Logger, platform platform.Layer,
	promiseConfig promise.RetryParams,
	state foundation.State, redisClient *goredislib.Client) Module {
	return Module{
		UserSubscription: usersubscription.InitUserSubscription(
			state.TelebirrConfig,
			persistence.price,
			persistence.merchant,
			persistence.product,
			persistence.customer,
			persistence.UserSubscription,
			persistence.PaymentMethod,
			platform.Telebirr,
			persistence.PaymentIntent,
			platform.Enatbank,
			log.Named("user-subscription-module"),
			platform.Acc,
			state.AccountingParams,
			state.EnatbankConfig,
			persistence.Callback,
			persistence.Discount,
			platform.HTTPClient,
			viper.GetString("platforms.checkout_base_url")+viper.GetString("platforms.recurring_checkout_page"),
			platform.EtSwitch, manager,
			state.EtSwitch,
			persistence.config,
			platform.Pubsub,
			persistence.paymentProvider,
			usersubscription.CleanUpDurationsOptions{

				ExpiredSubscriptions: usersubscription.Boundaries{
					UpperLimit: viper.GetDuration("cron.spec.expire_user_subscription.upper_limit"),
					LowerLimit: viper.GetDuration("cron.spec.expire_user_subscription.lower_limit"),
				},
			},
			persistence.accounts,
			state.AirtimeConfig,
			platform.Airtime,
			platform.SMS,
			state.SMSCred,
			persistence.wallet,
			usersubscription.RetryConfig{
				BaseDelay:   viper.GetDuration("retry_config.base_delay"),
				MaxDelay:    viper.GetDuration("retry_config.max_delay"),
				MaxAttempts: viper.GetInt32("retry_config.max_attempts"),
			},
			platform.SSO,
			persistence.Users,
		),
		priceConfig: price.InitPrice(persistence.price, persistence.currency,
			persistence.product,
			persistence.UserSubscription,
			log.Named("price-config-module")),
		merchant: merchant.InitMerchant(
			persistence.merchant,
			log.Named("merchant-module"),
			state.TokenConfig,
			platform.Acc,
			platform.Token,
			state.AccountingParams,
			persistence.PaymentMethod,
			platform.Opa,
			state.AuthDomains,
			persistence.accounts,
			persistence.wallet,
			platform.SMS,
			state.PartnerMerchantConfigs,
		),
		product: product.Init(log.Named("product-module"), persistence.product,
			persistence.UserSubscription),
		paymentMethod: paymentmethods.Init(persistence.PaymentMethod,
			log.Named("payment-method-module")),
		cron:      cron.Init(log.Named("cron-module"), persistence.cron),
		zemenbank: zemenbank.Init(persistence.zemenbank, log.Named("zemen-bank-module")),
		customer: customer.Init(log.Named("customer-module"), persistence.customer,
			persistence.merchant, platform.SSO, platform.Acc),
		currency: currency.InitCurrency(log.Named("currency-module"), persistence.currency),
		PayOut: payout.Init(
			persistence.payOut,
			log.Named("payout-module"),
			platform.Acc,
			state.AccountingParams,
			persistence.merchant,
			platform.Telebirr,
			platform.Enatbank,
			persistence.PaymentMethod,
			persistence.paymentProvider,
			persistence.wallet,
		),
		Auth: auth.Init(
			log.Named("auth-module"),
			state.AuthConfig,
			state.BiometricConfig,
			redisClient,
			persistence.Users,
			platform.SSO,
			platform.Acc,
			persistence.accounts,
			state.AccountingParams,
			platform.SMS,
			platform.WebAuthn,
		),

		Discount: discount.INIT(persistence.Discount, persistence.price,
			persistence.UserSubscription, persistence.PaymentIntent, log.Named("discount-module")),
		role: role.Init(log.Named("role-module"), platform.Opa),
		user: user.Init(
			log.Named("user-module"), platform.Opa, persistence.Users,
			platform.SSO, platform.SMS, state.SMSMessage.UserURL,
			state.SMSMessage.MerchantURL,
			state.SMSMessage.Message,
		),

		Permission: permission.Init(
			log.Named("permission-module"), platform.Opa, persistence.merchant, state.AuthDomains),
		PaymentIntent: paymentintent.Init(log.Named("payment-intent-module"),
			persistence.PaymentIntent,
			persistence.PaymentMethod,
			persistence.customer,
			persistence.currency,
			platform.Enatbank,
			platform.MPesa,
			persistence.wallet,
			platform.SSO,
			persistence.Users,
			platform.Acc,
			state.AccountingParams,
			platform.Telebirr,
			platform.AmharaBank,
			platform.ZemenBank,
			persistence.merchant,
			persistence.Callback,
			platform.HTTPClient,
			state.Mpesa,
			persistence.Discount,
			platform.EtSwitch,
			viper.GetString("platforms.checkout_base_url")+viper.GetString("platforms.one_time_checkout_page"),
			manager,
			platform.Pubsub,
			persistence.paymentProvider,
			persistence.config,
			persistence.accounts,
			persistence.wallet,
			persistence.billShare,
			viper.GetString("ride_plus.pg_call_back_url"),
			viper.GetString("ride_plus.portal_checkout_url"),
			viper.GetDuration("cron.spec.intent_timeout"),
			platform.Awash,
			persistence.paymentRequest,
			
		),
		asset: asset.Init(log.Named("asset-module"), platform.Asset, state.UploadParams),
		transfer: transfer.Init(
			persistence.transfer,
			persistence.PaymentMethod,
			persistence.merchant,
			persistence.PaymentIntent,
			log.Named("transfer-module"),
			platform.Acc,
			state.AccountingParams,
			platform.Telebirr,
			platform.Enatbank,
			persistence.paymentProvider,
			persistence.wallet,
		),
		config: config.Init(log.Named("config-module"), persistence.config),
		paymentProvider: paymentprovider.Init(log.Named("payment-provider-module"),
			persistence.paymentProvider, persistence.PaymentMethod,
			persistence.merchant, persistence.accounts, platform.Acc),
		Biller: biller.Init(log.Named("biller-module"), state.Cbemobile, platform.Token,
			persistence.customer, persistence.currency, persistence.PaymentIntent,
			persistence.config, persistence.merchant, persistence.PaymentMethod,
			persistence.Discount, state.AccountingParams, persistence.accounts,
			platform.Acc, persistence.Callback, platform.HTTPClient, platform.Pubsub, persistence.wallet),
		Callback: callback.NewCallback(log.Named("callback-module"), persistence.customer, persistence.currency,
			persistence.PaymentIntent, persistence.UserSubscription, persistence.config, persistence.merchant,
			persistence.PaymentMethod, persistence.Discount,
			persistence.Callback, platform.HTTPClient, redisClient, promiseConfig, state.CallBackConfig),
		Account: account.Init(log.Named("account-module"), platform.Acc, persistence.merchant,
			persistence.Users, persistence.wallet),
		Wallet: wallet.Init(log.Named("wallet-module"),
			platform.Acc,
			persistence.merchant,
			persistence.wallet,
			state.AccountingParams,
			persistence.PaymentMethod,
			state.QRCode,
			persistence.PaymentIntent,
			persistence.customer,
			persistence.config,
			persistence.currency,
			persistence.Discount,
			persistence.Users,
			platform.Enatbank,
			platform.Telebirr,
			platform.MPesa,
			platform.Awash,
		),
		ActivityLog: activitylog.InitActivityLog(log.Named("activity-log-module"), persistence.activityLog),
		PaymentLink: paymentlink.InitPaymentLink(log.Named("payment-link-log-module"),
			persistence.paymentLink,
			persistence.product,
			viper.GetString("platforms.checkout_base_url")+viper.GetString("platforms.payment_link_page"),
			persistence.PaymentMethod,
			persistence.currency,
			persistence.merchant,
			persistence.customer,
			persistence.wallet,
			persistence.config,
			persistence.PaymentIntent,
			viper.GetString("platforms.checkout_base_url")+viper.GetString("platforms.one_time_checkout_page"),
			redisClient,
		),
		billShare: bill_share.Init(
			log.Named("bill-sharing-module"),
			platform.SSO,
			persistence.PaymentIntent,
			persistence.wallet,
			persistence.billShare,
			persistence.config,
			persistence.Users,
			persistence.currency,
		),
		PaymentRequest: paymentrequest.Init(
			log.Named("payment-request-module"),
			platform.SSO,
			persistence.PaymentIntent,
			persistence.paymentRequest,
			persistence.config,
			persistence.Users,
			persistence.currency,
		),
		ephemeralQR: paymentlink.NewEphemeralQRService(
			log.Named("ephemeralQR-module"),
			persistence.wallet,
			persistence.merchant,
			persistence.PaymentMethod,
			persistence.customer,
			persistence.PaymentIntent,
			persistence.config,
			persistence.currency,
			viper.GetString("platforms.checkout_base_url")+viper.GetString("platforms.ephemeral_link_page"),
			viper.GetString("platforms.checkout_base_url")+viper.GetString("platforms.one_time_checkout_page"),
			redisClient,
		),
		userEphemeralQR: bill_share.NewUserEphemeralQRService(
			log.Named("user-ephemeralQR-module"),
			persistence.PaymentMethod,
			persistence.PaymentIntent,
			persistence.config,
			persistence.currency,
			redisClient,
		),
	}
}
