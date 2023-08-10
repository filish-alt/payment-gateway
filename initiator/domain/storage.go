package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/internal/storage/customer"
	paymentintent "paymentgateway/internal/storage/payment_intent"
	paymentmethod "paymentgateway/internal/storage/payment_method"
	price "paymentgateway/internal/storage/price"
	usersubsctription "paymentgateway/internal/storage/user_subsctription"
	"paymentgateway/platform/logger"
)

type persistence struct {
	userSubscription storage.UserSubscription
	price            storage.Price
	customer         storage.Customer
	PaymentIntent    storage.PaymentIntent
	paymentMethod    storage.PaymentMethod
}

func InitPersistence(db persistencedb.PersistenceDB, log logger.Logger) persistence {
	persistenceLayer := persistence{
		userSubscription: usersubsctription.InitUserSubscription(db,
			log.Named("User Subscription Persistance")),
		price:    price.InitPrice(db, log.Named("Price Persistance")),
		customer: customer.InitCustomer(db, log.Named("Customer Persistance")),
		paymentMethod: paymentmethod.InitPaymentMethod(db,
			log.Named("Payment Method Persistance")),
		PaymentIntent: paymentintent.InitPaymentIntent(db,
			log.Named("Payment Intent Persistance")),
	}
	return persistenceLayer
}
