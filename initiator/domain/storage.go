package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/internal/storage/currency"
	"paymentgateway/internal/storage/customer"
	"paymentgateway/internal/storage/mandate"
	"paymentgateway/internal/storage/merchant"
	"paymentgateway/internal/storage/mpesa"
	paymentintent "paymentgateway/internal/storage/payment_intent"
	paymentmethod "paymentgateway/internal/storage/payment_method"
	price "paymentgateway/internal/storage/price"
	"paymentgateway/internal/storage/product"
	usersubscriptionpaymentmethod "paymentgateway/internal/storage/user_subscription_payment_method"
	usersubsctription "paymentgateway/internal/storage/user_subsctription"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type PersistenceLayer struct {
	userSubscription              storage.UserSubscription
	price                         storage.Price
	customer                      storage.Customer
	mpesa                         storage.MPesa
	PaymentIntent                 storage.PaymentIntent
	paymentMethod                 storage.PaymentMethod
	mandate                       storage.Mandate
	userSubscriptionPaymentMethod storage.UserSubscriptionPaymentMethod
	merchant                      storage.Merchant
	product                       storage.Product
	currency                      storage.Currency
}

func InitPersistence(db persistencedb.PersistenceDB, log logit.Logger) PersistenceLayer {
	return PersistenceLayer{
		userSubscription: usersubsctription.InitUserSubscription(db,
			log.Named("user-subscription-persistence")),
		price:    price.InitPrice(db, log.Named("price-persistence")),
		customer: customer.InitCustomer(db, log.Named("customer-persistence")),
		mpesa:    mpesa.Init(log.Named("mpesa-persistence"), db),
		paymentMethod: paymentmethod.InitPaymentMethod(db,
			log.Named("payment-method-persistence")),
		PaymentIntent: paymentintent.InitPaymentIntent(db,
			log.Named("payment-intent-persistence")),
		mandate: mandate.InitMandate(db, log.Named("mandate-persistence")),
		userSubscriptionPaymentMethod: usersubscriptionpaymentmethod.InitMandate(db,
			log.Named("user-subscription-payment-method-persistence")),
		merchant: merchant.InitMerchant(db,
			log.Named("merchant-persistence")),
		product:  product.Init(log.Named("product-persistence"), db),
		currency: currency.InitCurrenciesPersistance(db, log.Named("currency-persistence")),
	}
}
