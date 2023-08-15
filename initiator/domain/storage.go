package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/internal/storage/customer"
	"paymentgateway/internal/storage/mpesa"
	price "paymentgateway/internal/storage/price"
	usersubsctription "paymentgateway/internal/storage/user_subsctription"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type PersistenceLayer struct {
	userSubscription storage.UserSubscription
	price            storage.Price
	customer         storage.Customer
	mpesa            storage.MPesa
}

func InitPersistence(db persistencedb.PersistenceDB, log logit.Logger) PersistenceLayer {
	return PersistenceLayer{
		userSubscription: usersubsctription.InitUserSubscription(db,
			log.Named("user-subscription-storage")),
		price:    price.InitPrice(db, log.Named("price-storage")),
		customer: customer.InitCustomer(db, log.Named("customer-storage")),
		mpesa:    mpesa.Init(log.Named("mpesa-storage"), db),
	}
}
