package domain

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type Persistence struct {
}

func InitPersistence(db persistencedb.PersistenceDB, log logger.Logger, errorsp platform.Errors) Persistence {
	return Persistence{}
}
