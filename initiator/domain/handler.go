package domain

import (
	
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/handler/rest/asset"
	"paymentgateway/internal/handler/rest/auth"
	"paymentgateway/internal/handler/rest/biller"
	"paymentgateway/internal/handler/rest/config"
	"paymentgateway/internal/handler/rest/currency"
	"paymentgateway/internal/handler/rest/customer"
	"paymentgateway/internal/handler/rest/discount"
	"paymentgateway/internal/handler/rest/merchant"
	paymentprovider "paymentgateway/internal/handler/rest/paymentProvider"
	paymentintent "paymentgateway/internal/handler/rest/payment_intent"
	paymentmethod "paymentgateway/internal/handler/rest/payment_method"
	"paymentgateway/internal/handler/rest/payout"
	"paymentgateway/internal/handler/rest/permission"
	"paymentgateway/internal/handler/rest/price"
	"paymentgateway/internal/handler/rest/product"
	"paymentgateway/internal/handler/rest/role"
	"paymentgateway/internal/handler/rest/transfer"
	"paymentgateway/internal/handler/rest/user"
	usersubscription "paymentgateway/internal/handler/rest/user_subscription"
	zemenbank "paymentgateway/internal/handler/rest/zemen_bank"
	"paymentgateway/internal/sandbox"

	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Handler struct {
	userSubscription rest.UserSubscription
	priceconfig      rest.PriceConfig
	merchant         rest.Merchant
	product          rest.Product
	paymentMethod    rest.PaymentMethod
	zemenbank        rest.ZemenBank
	customer         rest.Customer
	currency         rest.Currency
	payout           rest.PayOut
	Auth             rest.Auth
	Discount         rest.Discount
	Permission       rest.Permission
	role             rest.Role
	user             rest.User
	paymentintent    rest.PaymentIntent
	asset            rest.Asset
	transfer         rest.Transfer
	config           rest.Config
	paymentProvider  rest.PaymentProvider
	biller           rest.Biller
}

func InitHandler(module Module, log logit.Logger, timeout time.Duration) Handler {
	return Handler{
		userSubscription: usersubscription.NewUserSubscription(log.Named("user-subscription-handler"),
			module.UserSubscription, timeout),
		priceconfig: price.InitPriceConfig(module.priceConfig,
			log.Named("price-config-handler"), timeout),
		merchant:      merchant.NewMerchant(log.Named("merchant-handler"), module.merchant, timeout),
		product:       product.Init(module.product, log.Named("product-handler"), timeout),
		paymentMethod: paymentmethod.Init(log.Named("payment-method-handler"), module.paymentMethod, timeout),
		zemenbank:     zemenbank.Init(module.zemenbank, log.Named("zemen-bank-handler"), timeout),
		customer:      customer.Init(module.customer, log.Named("customer-handler"), timeout),
		currency:      currency.InitCurrency(log.Named("currency-handler"), module.currency, timeout),
		payout:        payout.Init(log.Named("payout-handler"), module.PayOut, timeout),
		Auth:          auth.Init(log.Named("auth-handler"), module.Auth, timeout),
		Discount:      discount.Init(module.Discount, log.Named("discount-handler"), timeout),
		Permission:    permission.Init(log.Named("permission-handler"), module.Permission, timeout),
		role:          role.Init(log.Named("role-handler"), module.role, timeout),
		user:          user.Init(log.Named("user-handler"), module.user, timeout),
		paymentintent: paymentintent.Init(log.Named("payment-intent-handler"), module.PaymentIntent, timeout),
		asset:         asset.Init(log.Named("asset-handler"), module.asset, timeout),
		transfer:      transfer.Init(module.transfer, log.Named("transfer-handler"), timeout),
		config:        config.Init(log.Named("config-handler"), module.config, timeout),
		paymentProvider: paymentprovider.Init(module.paymentProvider,
			log.Named("payment-provider-handler"), timeout),
		biller: biller.NewBiller(log.Named("biller-handler"), module.Biller,
			module.merchant, timeout),
	}
}

func InitSandBoxHandler(module Module, log logit.Logger, timeout time.Duration) Handler {
	return Handler{
		userSubscription: usersubscription.NewUserSubscription(log.Named("user-subscription-handler"),
			module.UserSubscription, timeout),
		priceconfig: price.InitPriceConfig(module.priceConfig,
			log.Named("price-config-handler"), timeout),
		merchant:      merchant.NewMerchant(log.Named("merchant-handler"), sandbox.Init(module.merchant), timeout),
		product:       product.Init(module.product, log.Named("product-handler"), timeout),
		paymentMethod: paymentmethod.Init(log.Named("payment-method-handler"), module.paymentMethod, timeout),
		zemenbank:     zemenbank.Init(module.zemenbank, log.Named("zemen-bank-handler"), timeout),
		customer:      customer.Init(module.customer, log.Named("customer-handler"), timeout),
		currency:      currency.InitCurrency(log.Named("currency-handler"), module.currency, timeout),
		payout:        payout.Init(log.Named("payout-handler"), module.PayOut, timeout),
		Auth:          auth.Init(log.Named("auth-handler"), module.Auth, timeout),
		Discount:      discount.Init(module.Discount, log.Named("discount-handler"), timeout),
		Permission:    permission.Init(log.Named("permission-handler"), module.Permission, timeout),
		role:          role.Init(log.Named("role-handler"), module.role, timeout),
		user:          user.Init(log.Named("user-handler"), module.user, timeout),
		paymentintent: paymentintent.Init(log.Named("payment-intent-handler"), module.PaymentIntent, timeout),
		asset:         asset.Init(log.Named("asset-handler"), module.asset, timeout),
		transfer:      transfer.Init(module.transfer, log.Named("transfer-handler"), timeout),
		config:        config.Init(log.Named("config-handler"), module.config, timeout),
		paymentProvider: paymentprovider.Init(module.paymentProvider,
			log.Named("payment-provider-handler"), timeout),
		biller: biller.NewBiller(log.Named("biller-handler"), module.Biller,
			module.merchant, timeout),
	}
}
