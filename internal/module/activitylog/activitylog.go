package activitylog

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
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
func (a *activity) GetPersonalActivityList(ctx context.Context,
	merchantID string,
	param pagewave.PgnFltQueryParams) ([]dto.ActivityLog,
	*response.MetaData, error) {
	var err error
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name: "action",
			Type: pagewave.String,
		},
		{
			Name: "domain",
			Type: pagewave.String,
		},
		{
			Name: "url",
			Type: pagewave.String,
		},

		{
			Name: "ip_address",
			Type: pagewave.String,
		},
		{
			Name: "request_object",
			Type: pagewave.JSON,
		},
		{
			Name: "response_object",
			Type: pagewave.JSON,
		},

		{
			Name: "created_at",
			Type: pagewave.Date,
		},
		{
			Name: "user_agent",
			Type: pagewave.String,
		},
		{
			Name: "browser",
			Type: pagewave.String,
		},
		{
			Name: "device_type",
			Type: pagewave.String,
		},
		{
			Name: "device_model",
			Type: pagewave.String,
		},
		{
			Name: "app_version",
			Type: pagewave.String,
		},
		{
			Name: "os_version",
			Type: pagewave.String,
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})

	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		a.log.Info(ctx, "invalid filter params provided", zap.Error(err))
		return nil, nil, err
	}
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid id")
		a.log.Info(ctx, "unable to parse x-user id", zap.Error(err))
		return nil, nil, err
	}
	data, matadata, err := a.activityPersistence.GetPersonalActivityLogs(ctx, mID, filter)
	if err != nil {
		return nil, nil, err
	}
	return data, matadata, nil
}
func (a *activity) GetUsersActivityLogs(ctx context.Context,
	param pagewave.PgnFltQueryParams, id string) ([]dto.ActivityLog, *response.MetaData, error) {
	var err error
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name: "action",
			Type: pagewave.String,
		},
		{
			Name: "domain",
			Type: pagewave.String,
		},
		{
			Name: "url",
			Type: pagewave.String,
		},

		{
			Name: "ip_address",
			Type: pagewave.String,
		},
		{
			Name: "request_object",
			Type: pagewave.JSON,
		},
		{
			Name: "response_object",
			Type: pagewave.JSON,
		},

		{
			Name: "created_at",
			Type: pagewave.Date,
		},
		{
			Name: "user_agent",
			Type: pagewave.String,
		},
		{
			Name: "browser",
			Type: pagewave.String,
		},
		{
			Name: "device_type",
			Type: pagewave.String,
		},
		{
			Name: "device_model",
			Type: pagewave.String,
		},
		{
			Name: "app_version",
			Type: pagewave.String,
		},
		{
			Name: "os_version",
			Type: pagewave.String,
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		a.log.Info(ctx, "invalid filter params provided", zap.Error(err))
		return nil, nil, err
	}

	userID, err := uuid.Parse(id)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid id")
		a.log.Info(ctx, "unable to parse x-user id", zap.Error(err))
		return nil, nil, err
	}
	data, metadata, err := a.activityPersistence.GetUsersActivityLogs(ctx, userID, filter)
	if err != nil {
		return nil, nil, err
	}
	return data, metadata, nil
}
