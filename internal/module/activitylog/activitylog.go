package activitylog

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type activity struct {
	log                 logit.Logger
	activityPersistence storage.ActivityLog
	sso                 platform.SSO
}

func InitActivityLog(log logit.Logger, activityPersistence storage.ActivityLog) module.ActivityLog {
	return &activity{
		log:                 log,
		activityPersistence: activityPersistence,
	}
}

func (a *activity) CreateActivityLog(ctx context.Context, activity dto.CreateActivityLog) (*dto.ActivityLog, error) {
	return a.activityPersistence.CreateActivityLog(ctx, activity)
}
