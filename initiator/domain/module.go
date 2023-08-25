package domain

import (
	"paymentgateway/initiator/platform"
	"paymentgateway/internal/module"
	"paymentgateway/internal/module/cron"
	"paymentgateway/internal/module/merchant"
	"paymentgateway/internal/module/mpesa"
	paymentmethods "paymentgateway/internal/module/payment_methods"
	"paymentgateway/internal/module/price"
	"paymentgateway/internal/module/product"
	usersubscription "paymentgateway/internal/module/user_subscription"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Module struct {
	userSubscription module.UserSubscription
	priceConfig      module.PriceConfig
	mpesa            module.MPesa
	merchant         module.Merchant
	product          module.Product
	paymentMethod    module.PaymentMethod
	cron             module.Cron
}

func InitModule(persistence PersistenceLayer, log logit.Logger, platform platform.Layer) Module {

	return Module{
		userSubscription: usersubscription.InitUserSubscription(
			persistence.price,
			persistence.customer,
			persistence.userSubscription,
			persistence.paymentMethod,
			platform.Enatbank,
			platform.Telebirr,
			persistence.PaymentIntent,
			log.Named("user-subscription-module"),
		),
		priceConfig: price.InitPrice(persistence.price, persistence.currency,
			persistence.product,
			log.Named("price-config-module")),
		merchant: merchant.InitMerchant(
			persistence.merchant,
			log.Named("merchant-module"),
		),
		mpesa:         mpesa.Init(log.Named("mpesa-module"), persistence.mpesa, platform.MPesa),
		product:       product.Init(log.Named("product-module"), persistence.product),
		paymentMethod: paymentmethods.Init(persistence.paymentMethod, log.Named("payment-method-module")),
		cron:          cron.Init(log.Named("cron-module"), persistence.cron),
	}
}
