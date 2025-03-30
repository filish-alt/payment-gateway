package activitylog

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type activity struct {
	log                 logit.Logger
	activityPersistence storage.ActivityLog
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
func (a *activity) UpdateActivityLog(ctx context.Context,
	activity dto.UpdateActivityLog) (*dto.ActivityLog, error) {
	return a.activityPersistence.UpdateActivityLog(ctx, activity)
}
