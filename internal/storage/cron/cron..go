package cron

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

type cron struct {
	log logit.Logger
	db  persistencedb.PersistenceDB
}

func Init(log logit.Logger, db persistencedb.PersistenceDB) storage.Cron {
	return &cron{
		log: log,
		db:  db,
	}
}

func (c *cron) AddCron(ctx context.Context, name string) error {
	err := c.db.CreateCron(ctx, name)
	if err != nil {
		err := errors.ErrUnableToCreate.Wrap(err, "error while creating cron")
		c.log.Error(ctx, "error while creating cron", zap.Error(err), zap.String("cron_name", name))

		return err
	}

	return nil
}

func (c *cron) Lock(ctx context.Context, name string) (bool, error) {
	locked, err := c.db.LockCron(ctx, name)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			return false, nil
		}

		err := errors.ErrUnableToUpdate.Wrap(err, "error while locking cron")
		c.log.Error(ctx, "error while locking cron", zap.Error(err), zap.String("cron_name", name))

		return false, err
	}

	return locked, nil
}

func (c *cron) Unlock(ctx context.Context, name string) error {
	err := c.db.UnlockCron(ctx, name)
	if err != nil {
		err := errors.ErrUnableToUpdate.Wrap(err, "error while unlocking cron")
		c.log.Error(ctx, "error while unlocking cron", zap.Error(err), zap.String("cron_name", name))

		return err
	}

	return nil
}
