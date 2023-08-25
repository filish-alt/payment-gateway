package domain

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant/model/dto"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"go.uber.org/zap"
)

type jobsOption struct {
	name          string
	scheduledFunc func(ctx context.Context)
	spec          string
	delay         time.Duration
	timeout       time.Duration
}
type Job struct {
	cron   *cron.Cron
	module Module
	log    logit.Logger
}

func InitCronWorker(module Module, log logit.Logger) Job {
	return Job{
		cron:   cron.New(cron.WithLogger(cron.DefaultLogger)),
		module: module,
		log:    log,
	}
}

func (j *Job) getCronJobRoutine(option jobsOption) promise.Routine {
	return promise.Routine{
		Name: fmt.Sprintf("cron-job-%s-(%s)", option.name, option.spec),
		Operation: func(ctx context.Context, log logit.Logger) {
			locked, err := j.module.cron.Lock(ctx, option.name)
			if err != nil {
				j.log.Error(ctx, "error locking cron lock",
					zap.Error(err),
					zap.String("cron-name", option.name))

				return
			}
			if locked {
				option.scheduledFunc(ctx)
				if err := j.module.cron.Unlock(ctx, option.name); err != nil {
					j.log.Error(ctx, "error unlocking cron lock",
						zap.Error(err),
						zap.String("cron-name", option.name))
				}
			} else {
				j.log.Info(ctx, "cron job is already running",
					zap.String("cron-name", option.name),
				)
			}
		},
		OnCancelled: func(ctx context.Context, log logit.Logger) {
			if err := j.module.cron.Unlock(ctx, option.name); err != nil {
				j.log.Error(ctx, "error unlocking cron lock on context cancellation",
					zap.Error(err),
					zap.String("cron-name", option.name))
			}
		},
		Timeout:        option.timeout,
		RandomDelayMax: option.delay,
	}
}

func (j *Job) RegisterJobs(options []jobsOption) error {
	for _, option := range options {
		// create lock install if not exist
		if err := j.module.cron.AddCron(context.Background(), option.name); err != nil {
			j.log.Error(context.Background(),
				"skipping cron job due to error while creating cron lock",
				zap.String("cron-name", option.name),
				zap.Error(err),
			)

			continue
		}

		_, err := j.cron.AddFunc(option.spec,
			promise.GetExecutableRoutine(
				context.WithValue(context.Background(),
					//TODO: check the use of ContextKey
					dto.ContextKey("x-request-id"), uuid.NewString()),
				j.getCronJobRoutine(option), j.log))
		if err != nil {
			return err
		}
	}
	return nil
}

// we should all register cron jobs here

func (j *Job) InitiateCronJobsFromModule() error {
	// add spec from config or according to the rule of cronV3

	err := j.RegisterJobs([]jobsOption{
		// initiate jobs
	})
	return err
}
