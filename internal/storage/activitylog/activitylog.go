package activitylog

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/logit.git"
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
	param dto.CreateActivityLog) (*dto.ActivityLog, error) {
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
			UserID:         sql.UUIDOrNull(param.UserID),
			Action:         param.Action,
			RequestObject:  utils.MapJSONOrNull(requestObjectJSON),
			ResponseObject: utils.MapJSONOrNull(responseObjectJSON),
			Url:            param.URL,
			IpAddress:      param.IPAddress,
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create activity log")
		a.logger.Error(ctx, "error while creating activity log", zap.Error(err))
		return nil, err
	}
	return &dto.ActivityLog{
		ID:             savedLog.ID,
		UserID:         savedLog.UserID.UUID,
		Action:         savedLog.Action,
		RequestObject:  param.RequestObject,
		ResponseObject: param.ResponseObject,
		URL:            savedLog.Url,
		IPAddress:      savedLog.IpAddress,
		CreatedAt:      savedLog.CreatedAt,
	}, nil
}
func (c *activityLog) UpdateActivityLog(ctx context.Context,
	param dto.UpdateActivityLog) (*dto.ActivityLog, error) {
	activityLog, err := c.persistenceQueries.UpdateActivityLog(ctx,
		db.UpdateActivityLogParams{
			ID:             param.ID,
			UserID:         sql.UUIDOrNull(param.UserID),
			Action:         param.Action,
			RequestObject:  utils.MapJSONOrNull(param.RequestObject),
			ResponseObject: utils.MapJSONOrNull(param.ResponseObject),
			Url:            param.URL,
			IpAddress:      param.IPAddress,
		})
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update activity log")
		c.logger.Error(ctx, "error while updating activity log", zap.Error(err))
		return nil, err
	}
	return &dto.ActivityLog{
		ID:             activityLog.ID,
		UserID:         activityLog.UserID.UUID,
		Action:         activityLog.Action,
		RequestObject:  param.RequestObject,
		ResponseObject: param.ResponseObject,
		URL:            activityLog.Url,
		IPAddress:      activityLog.IpAddress,
	}, nil
}
