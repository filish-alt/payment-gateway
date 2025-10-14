package domain

import (
	"context"
	"fmt"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/promise.git"
	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
	"github.com/spf13/viper"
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
	Cron   *cron.Cron
	Module Module
	Log    logit.Logger
}

func InitCronWorker(module Module, log logit.Logger) Job {
	return Job{
		Cron:   cron.New(cron.WithLogger(cron.DefaultLogger)),
		Module: module,
		Log:    log,
	}
}

func (j *Job) getCronJobRoutine(option jobsOption) promise.Routine {
	return promise.Routine{
		Name: fmt.Sprintf("cron-job-%s-(%s)", option.name, option.spec),
		Operation: func(ctx context.Context, log logit.Logger) {
			locked, err := j.Module.cron.Lock(ctx, option.name)
			if err != nil {
				log.Error(ctx, "error locking cron lock",
					zap.Error(err),
					zap.String("cron-name", option.name))

				return
			}

			if !locked {
				log.Info(ctx, "cron job is already running",
					zap.String("cron-name", option.name))

				return
			}

			defer func() {
				if err := j.Module.cron.Unlock(ctx, option.name); err != nil {
					log.Error(ctx, "error unlocking cron lock",
						zap.Error(err),
						zap.String("cron-name", option.name))
				}
			}()

			option.scheduledFunc(ctx)
		},
		OnCancelled: func(ctx context.Context, log logit.Logger) {
			if err := j.Module.cron.Unlock(ctx, option.name); err != nil {
				log.Error(ctx, "error unlocking cron lock on context cancellation",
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
		if err := j.Module.cron.AddCron(context.Background(), option.name); err != nil {
			j.Log.Error(context.Background(),
				"skipping cron job due to error creating cron lock",
				zap.String("cron-name", option.name),
				zap.Error(err),
			)

			continue
		}

		_, err := j.Cron.AddFunc(option.spec, func() {
			ctx := context.WithValue(context.Background(), promise.ContextKey("x-request-id"), uuid.NewString())
			routine := j.getCronJobRoutine(option)
			promise.GetExecutableRoutine(ctx, routine, j.Log)()
		})
		if err != nil {
			return fmt.Errorf("failed to register cron job %s: %w", option.name, err)
		}
	}

	return nil
}

// we should all register cron jobs here

func (j *Job) InitiateCronJobsFromModule() error {
	// Initiating all failed callbacks on startup...
	j.Module.Callback.InitiateFailedCallbacks(context.Background())

	recurringPaymentSchedule := viper.GetString("cron.spec.recurring_payment")
	if recurringPaymentSchedule == "" {
		recurringPaymentSchedule = "@every 30m"
	}

	cancelUserSubscription := viper.GetString("cron.spec.cancel_user_subscription")
	if cancelUserSubscription == "" {
		cancelUserSubscription = "@every 5m"
	}

	payOutSchedule := viper.GetString("cron.spec.payout")
	if payOutSchedule == "" {
		payOutSchedule = "0 0 * * *"
	}

	cancelUserSubscriptionAtPeriodEnd := viper.GetString("cron.spec.cancel_user_subscription_at_period_end")
	if cancelUserSubscriptionAtPeriodEnd == "" {
		cancelUserSubscriptionAtPeriodEnd = "0 0 * * *"
	}

	expireUserSubscription := viper.GetString("cron.spec.expire_user_subscription.timer")
	if expireUserSubscription == "" {
		expireUserSubscription = "@every 30m"
	}

	var airtimeFirstpayment = viper.GetString("cron.spec.airtime_first_payment")
	if airtimeFirstpayment == "" {
		airtimeFirstpayment = "@every 30m"
	}

	var CleanUpExpiredMandates = viper.GetString("cron.spec.clean_up_expired_mandates")
	if CleanUpExpiredMandates == "" {
		CleanUpExpiredMandates = "@every 30m"
	}

	var expirePaymentIntents = viper.GetString("cron.spec.expire_payment_intents")
	if expirePaymentIntents == "" {
		expirePaymentIntents = "@every 30m"
	}

	jobs := []jobsOption{
		{
			name:          "recurring-payment-initiator",
			spec:          recurringPaymentSchedule,
			scheduledFunc: j.Module.UserSubscription.InitiateRecurringPayment,
			delay:         2 * time.Second,
		},
		{
			name:          "cancel-user-subscriptions-with-status-cancelling",
			spec:          cancelUserSubscription,
			scheduledFunc: j.Module.UserSubscription.CancelUserSubscriptionWithStatusCancelling,
			delay:         2 * time.Second,
		},
		{
			name:          "payout-cron",
			spec:          payOutSchedule,
			scheduledFunc: j.Module.PayOut.Payout,
			delay:         2 * time.Second,
		},
		{
			name:          "cancel-user-subscriptions-with-cancel-at-period-end",
			spec:          cancelUserSubscriptionAtPeriodEnd,
			scheduledFunc: j.Module.UserSubscription.InitiateRecurringCancellSubscription,
			delay:         2 * time.Second,
		},
		{
			name:          "Expire-timed-out-subscriptions",
			spec:          expireUserSubscription,
			scheduledFunc: j.Module.UserSubscription.ExpireSubscription,
			delay:         2 * time.Second,
		},
		{
			name:          "airtime-first-payment",
			spec:          airtimeFirstpayment,
			scheduledFunc: j.Module.UserSubscription.AirtimeRecurringFirstPayment,
			delay:         2 * time.Second,
		},
		{
			name:          "clean up expired mandates",
			spec:          CleanUpExpiredMandates,
			scheduledFunc: j.Module.UserSubscription.CleanUpExpiredMandates,
			delay:         2 * time.Second,
		},
		{
			name:          "expire-payment-intents",
			spec:          expirePaymentIntents,
			scheduledFunc: j.Module.PaymentIntent.ExpirePaymentIntents,
			delay:         2 * time.Second,
		},
	}

	return j.RegisterJobs(jobs)
}
