package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/internal/storage/customer"
	"paymentgateway/internal/storage/merchant"
	price "paymentgateway/internal/storage/price"
	usersubsctription "paymentgateway/internal/storage/user_subsctription"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type PersistenceLayer struct {
	userSubscription storage.UserSubscription
	price            storage.Price
	customer         storage.Customer
	merchant         storage.Merchant
}

func InitPersistence(db persistencedb.PersistenceDB, log logit.Logger) PersistenceLayer {
	persistence := PersistenceLayer{
		userSubscription: usersubsctription.InitUserSubscription(db,
			log.Named("User Subscription Persistence")),
		price:    price.InitPrice(db, log.Named("Price Persistence")),
		customer: customer.InitCustomer(db, log.Named("Customer Persistence")),
		merchant: merchant.InitMerchant(db, log.Named("merchant-persistance")),
	}
	return persistence
}
