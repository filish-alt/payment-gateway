package cron

import (
	"context"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type cron struct {
	log  logit.Logger
	cron storage.Cron
}

func Init(log logit.Logger, cronStorage storage.Cron) module.Cron {
	return &cron{
		log:  log,
		cron: cronStorage,
	}
}

func (c *cron) AddCron(ctx context.Context, name string) error {
	return c.cron.AddCron(ctx, name)
}

func (c *cron) Lock(ctx context.Context, name string) (bool, error) {
	return c.cron.Lock(ctx, name)
}

func (c *cron) Unlock(ctx context.Context, name string) error {
	return c.cron.Unlock(ctx, name)
}
