package mpesa

import (
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type mpesa struct {
	log logit.Logger
	db  persistencedb.PersistenceDB
}

func Init(log logit.Logger, db persistencedb.PersistenceDB) storage.MPesa {
	return &mpesa{
		log: log,
		db:  db,
	}
}
