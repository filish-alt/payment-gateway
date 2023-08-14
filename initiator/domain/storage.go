package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/internal/storage/customer"
	price "paymentgateway/internal/storage/price"
	usersubsctription "paymentgateway/internal/storage/user_subsctription"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type PersistenceLayer struct {
	userSubscription storage.UserSubscription
	price            storage.Price
	customer         storage.Customer
}

func InitPersistence(db persistencedb.PersistenceDB, log logit.Logger) PersistenceLayer {
	persistence := PersistenceLayer{
		userSubscription: usersubsctription.InitUserSubscription(db,
			log.Named("User Subscription Persistence")),
		price:    price.InitPrice(db, log.Named("Price Persistence")),
		customer: customer.InitCustomer(db, log.Named("Customer Persistence")),
	}
	return persistence
}
