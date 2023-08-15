package persistencedb

import (
	"paymentgateway/internal/constant/model/db"

	"github.com/jackc/pgx/v4/pgxpool"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type PersistenceDB struct {
	*db.Queries
	pool *pgxpool.Pool
	log  logit.Logger
}

type Sibling string

func New(pool *pgxpool.Pool, log logit.Logger) PersistenceDB {
	return PersistenceDB{
		Queries: db.New(pool),
		pool:    pool,
		log:     log,
	}
}
