package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/internal/storage/customer"
	price "paymentgateway/internal/storage/price"
	usersubsctription "paymentgateway/internal/storage/user_subsctription"
	"paymentgateway/platform/errorsp"
	"paymentgateway/platform/logger"
)

type persistence struct {
	userSubscription storage.UserSubscription
	price            storage.Price
	customer         storage.Customer
}

func InitPersistence(db persistencedb.PersistenceDB, log logger.Logger, errorsp errorsp.Errors) persistence {
	persistenceLayer := persistence{
		userSubscription: usersubsctription.InitUserSubscription(db, log.Named("user-subscription-persistence")),
		price:            price.InitPrice(db, log.Named("price-persistence")),
		customer:         customer.InitCustomer(db, log.Named("customer-persistence")),
	}
	return persistenceLayer
}
