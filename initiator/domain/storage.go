package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/internal/storage/customer"
	"paymentgateway/internal/storage/mandate"
	"paymentgateway/internal/storage/mpesa"
	paymentintent "paymentgateway/internal/storage/payment_intent"
	paymentmethod "paymentgateway/internal/storage/payment_method"
	price "paymentgateway/internal/storage/price"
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
	}
}
