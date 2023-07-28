package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/platform/errorsp"
	"paymentgateway/platform/logger"
)

type Persistence struct {
}

func InitPersistence(db persistencedb.PersistenceDB, log logger.Logger, errorsp errorsp.Errors) Persistence {
	return Persistence{}
}
