package callbacks

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"go.uber.org/zap"
)

type callbacks struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func Init(
	persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.CallBack {
	return &callbacks{
		persistenceQueries: persistenceQueries,
		logger:             logger,
	}
}

func (c *callbacks) AddCallBack(ctx context.Context, param dto.CallBack) (dto.CallBack, error) {

	cbdb, err := c.persistenceQueries.Queries.CreateCallback(ctx, db.CreateCallbackParams{
		Trials:             0,
		Status:             db.CallBackStatuses(param.Status),
		Url:                sql.StringOrNull(param.URL),
		Source:             sql.StringOrNull(param.Source),
		CallBackAction:     sql.StringOrNull(param.CallBackAction),
		PaymentIntentID:    sql.UUIDOrNull(param.PaymentIntentID),
		UserSubscriptionID: sql.UUIDOrNull(param.UserSubscriptionID),
		CreatedAt:          time.Now(),
		Locked:             db.StatusBool(param.Locked),
	})

	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create call back")
		c.logger.Error(ctx,
			"unable to create call back", zap.Error(err))
		return dto.CallBack{}, err
	}

	return dto.CallBack{
		ID:              cbdb.ID,
		Trials:          cbdb.Trials,
		Status:          string(cbdb.Status),
		URL:             cbdb.Url.String,
		CallBackAction:  cbdb.CallBackAction.String,
		PaymentIntentID: cbdb.PaymentIntentID.UUID,
		Source:          cbdb.Source.String,
		CreatedAt:       cbdb.CreatedAt,
		Locked:          constant.StatusBool(cbdb.Locked),
	}, nil
}

func (c *callbacks) UpdateCallBackStatus(ctx context.Context, param dto.CallBack) (dto.CallBack, error) {
	cbdb, err := c.persistenceQueries.Queries.UpdateCallBack(ctx, db.UpdateCallBackParams{
		Status: db.NullCallBackStatuses{
			CallBackStatuses: db.CallBackStatuses(param.Status),
			Valid:            param.Status != "",
		},
		Trials: sql.PositiveInt64OrNull(param.Trials),
		ID:     param.ID,
		Locked: db.NullStatusBool{
			StatusBool: db.StatusBool(param.Locked),
			Valid:      param.Locked != constant.StatusBool(""),
		},
		ReasonFailed: sql.StringOrNull(param.ReasonFailed),
	})

	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "call back is not found")
			c.logger.Error(ctx,
				"call back is not found",
				zap.Error(err),
				zap.String("call_back_id", param.ID.String()),
			)
			return dto.CallBack{}, err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update call back")
		c.logger.Error(ctx,
			"unable to update call back", zap.Error(err))
		return dto.CallBack{}, err
	}

	return dto.CallBack{
		ID:                 cbdb.ID,
		Trials:             cbdb.Trials,
		Status:             string(cbdb.Status),
		URL:                cbdb.Url.String,
		CallBackAction:     cbdb.CallBackAction.String,
		Source:             cbdb.Source.String,
		PaymentIntentID:    cbdb.PaymentIntentID.UUID,
		UserSubscriptionID: cbdb.UserSubscriptionID.UUID,
		CreatedAt:          cbdb.CreatedAt,
		UpdatedAt:          cbdb.UpdatedAt,
		Locked:             constant.StatusBool(cbdb.Locked),
	}, nil
}

func (c *callbacks) GetCallBack(ctx context.Context, cb dto.CallBack) (dto.CallBack, error) {
	cbdb, err := c.persistenceQueries.Queries.GetCallBackByID(ctx, db.GetCallBackByIDParams{
		ID:                 cb.ID,
		PaymentIntentID:    sql.UUIDOrNull(cb.PaymentIntentID),
		UserSubscriptionID: sql.UUIDOrNull(cb.UserSubscriptionID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "call back is not found")
			c.logger.Error(ctx,
				"call back is not found",
				zap.Error(err),
				zap.String("call_back_id", cb.ID.String()),
			)
			return dto.CallBack{}, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get call back")
		c.logger.Error(
			ctx,
			"unable to get call back",
			zap.String("call_back_id", cb.ID.String()),
			zap.Error(err))

		return dto.CallBack{}, err
	}

	return dto.CallBack{
		ID:                 cbdb.ID,
		Trials:             cbdb.Trials,
		Status:             string(cbdb.Status),
		URL:                cbdb.Url.String,
		CallBackAction:     cbdb.CallBackAction.String,
		Source:             cbdb.Source.String,
		PaymentIntentID:    cbdb.PaymentIntentID.UUID,
		UserSubscriptionID: cbdb.UserSubscriptionID.UUID,
		Locked:             constant.StatusBool(cbdb.Locked),
		CreatedAt:          cbdb.CreatedAt,
		UpdatedAt:          cbdb.UpdatedAt,
	}, nil
}

func (c *callbacks) GetFailedCallbacks(
	ctx context.Context) ([]dto.CallBack, error) {
	cb, err := c.persistenceQueries.GetFailedCallBacks(ctx)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get call back")
		c.logger.Error(
			ctx,
			"unable to get failed call back records",
			zap.Error(err))

		return nil, err
	}

	result := make([]dto.CallBack, 0, len(cb))
	for _, v := range cb {
		result = append(result, dto.CallBack{
			ID:                 v.ID,
			Trials:             v.Trials,
			Status:             string(v.Status),
			URL:                v.Url.String,
			CallBackAction:     v.CallBackAction.String,
			Source:             v.Source.String,
			PaymentIntentID:    v.PaymentIntentID.UUID,
			UserSubscriptionID: v.UserSubscriptionID.UUID,
			Locked:             constant.StatusBool(v.Locked),
			CreatedAt:          v.CreatedAt,
			UpdatedAt:          v.UpdatedAt,
		})
	}

	return result, nil
}
