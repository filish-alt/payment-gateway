package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	usersubsctription "paymentgateway/internal/storage/user_subsctription"
	"paymentgateway/platform/errorsp"
	"paymentgateway/platform/logger"
)

type persistence struct {
	userSubscription storage.UserSubscription
}

func InitPersistence(db persistencedb.PersistenceDB, log logger.Logger, errorsp errorsp.Errors) persistence {
	persistenceLayer := persistence{
		userSubscription: usersubsctription.InitUserSubscription(db, log.Named("program-persistence")),
	}
	return persistenceLayer
}
