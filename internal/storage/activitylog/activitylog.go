package activitylog

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"go.uber.org/zap"
)

type activityLog struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func Init(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.ActivityLog {
	return &activityLog{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}
func (a *activityLog) CreateActivityLog(ctx context.Context,
	param dto.ActivityLog) (*dto.ActivityLog, error) {
	requestObjectJSON, err := json.Marshal(param.RequestObject)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling request object")
		a.logger.Error(ctx, "error while marshalling request object of the activity log", zap.Error(err))

		return nil, err
	}

	responseObjectJSON, err := json.Marshal(param.ResponseObject)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error unmarshalling response object")
		a.logger.Error(ctx, "error while unmarshalling response object of the activity log", zap.Error(err))

		return nil, err
	}

	savedLog, err := a.persistenceQueries.CreateActivityLog(ctx,
		db.CreateActivityLogParams{
			UserID:         sql.StringOrNull(param.UserID),
			MerchantID:     sql.UUIDOrNull(param.MerchantID),
			Domain:         param.Domain,
			Action:         param.Action,
			RequestObject:  utils.MapJSONOrNull(requestObjectJSON),
			ResponseObject: utils.MapJSONOrNull(responseObjectJSON),
			Url:            param.URL,
			IpAddress:      param.IPAddress,
			UserAgent:      sql.StringOrNull(param.UserAgent),
			Browser:        sql.StringOrNull(param.Browser),
			DeviceType:     sql.StringOrNull(param.DeviceType),
			DeviceModel:    sql.StringOrNull(param.DeviceModel),
			AppVersion:     sql.StringOrNull(param.AppVersion),
			Os:             sql.StringOrNull(param.OS),
			OsVersion:      sql.StringOrNull(param.OSVersion),
			Status:         param.Status,
			Error:          sql.StringOrNull(param.Error),
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create activity log")
		a.logger.Error(ctx, "error while creating activity log", zap.Error(err))

		return nil, err
	}

	return &dto.ActivityLog{
		ID:             savedLog.ID,
		UserID:         savedLog.UserID.String,
		Action:         savedLog.Action,
		RequestObject:  param.RequestObject,
		ResponseObject: param.ResponseObject,
		URL:            savedLog.Url,
		IPAddress:      savedLog.IpAddress,
		CreatedAt:      savedLog.CreatedAt,
		UpdatedAt:      savedLog.UpdatedAt,
		DeviceInfo: dto.DeviceInfo{
			UserAgent:   savedLog.UserAgent.String,
			Browser:     savedLog.Browser.String,
			DeviceType:  savedLog.DeviceType.String,
			DeviceModel: savedLog.DeviceModel.String,
			AppVersion:  savedLog.AppVersion.String,
			OS:          savedLog.Os.String,
			OSVersion:   savedLog.OsVersion.String,
		},
	}, nil
}

func (a *activityLog) GetMerchantActivityLogs(ctx context.Context,
	param pagewave.FilterParams) ([]dto.ActivityLog, *response.MetaData, error) {
	data, metadata, err := a.persistenceQueries.GetMerchantActivityLogs(ctx, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "error while fetching merchant activities")
		a.logger.Error(ctx, "unable to get merchant activities", zap.Error(err))

		return nil, nil, err
	}

	activityLog := []dto.ActivityLog{}

	for _, activity := range data {
		var requestObjectMap, responseObjectMap map[string]any
		if activity.RequestObject.Bytes != nil {
			err = json.Unmarshal([]byte(activity.RequestObject.Bytes), &requestObjectMap)
			if err != nil {
				err := errors.ErrInternalServerError.Wrap(err, "error unmarshalling request object")
				a.logger.Error(ctx, "error while unmarshalling request object of the activity log", zap.Error(err))

				return nil, nil, err
			}
		}

		if activity.ResponseObject.Bytes != nil {
			err = json.Unmarshal([]byte(activity.ResponseObject.Bytes), &responseObjectMap)
			if err != nil {
				err := errors.ErrInternalServerError.Wrap(err, "error unmarshalling response object")
				a.logger.Error(ctx, "error while unmarshalling response object of the activity log", zap.Error(err))

				return nil, nil, err
			}
		}

		activityLog = append(activityLog, dto.ActivityLog{
			ID:             activity.ID,
			UserID:         activity.UserID.String,
			MerchantID:     activity.MerchantID.UUID,
			Domain:         activity.Domain.String,
			Action:         activity.Action,
			URL:            activity.URL,
			RequestObject:  requestObjectMap,
			ResponseObject: responseObjectMap,
			IPAddress:      activity.IPAddress,
			DeviceInfo: dto.DeviceInfo{
				UserAgent:   activity.UserAgent.String,
				Browser:     activity.Browser.String,
				DeviceType:  activity.DeviceType.String,
				DeviceModel: activity.DeviceModel.String,
				AppVersion:  activity.AppVersion.String,
				OS:          activity.OS.String,
				OSVersion:   activity.OSVersion.String,
			},
			CreatedAt: activity.CreatedAt,
			UpdatedAt: activity.UpdatedAt,
			Status:    activity.Status,
			Error:     activity.Error.String,
		})
	}

	return activityLog, metadata, nil
}
