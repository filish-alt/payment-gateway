package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/internal/storage/customer"
	paymentintent "paymentgateway/internal/storage/payment_intent"
	paymentmethod "paymentgateway/internal/storage/payment_method"
	price "paymentgateway/internal/storage/price"
	usersubsctription "paymentgateway/internal/storage/user_subsctription"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type PersistenceLayer struct {
	userSubscription storage.UserSubscription
	price            storage.Price
	customer         storage.Customer
	PaymentIntent    storage.PaymentIntent
	paymentMethod    storage.PaymentMethod
}

func InitPersistence(db persistencedb.PersistenceDB, log logit.Logger) PersistenceLayer {
	persistence := PersistenceLayer{
		userSubscription: usersubsctription.InitUserSubscription(db,
			log.Named("user-subscription-persistance")),
		price:    price.InitPrice(db, log.Named("price-persistance")),
		customer: customer.InitCustomer(db, log.Named("customer-persistance")),
		paymentMethod: paymentmethod.InitPaymentMethod(db,
			log.Named("payment-method-persistance")),
		PaymentIntent: paymentintent.InitPaymentIntent(db,
			log.Named("payment-intent-persistance")),
	}
	return persistence
}
