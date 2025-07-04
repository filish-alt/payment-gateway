package callbacks

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"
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

func (c *callbacks) AddCallBack(ctx context.Context,
	param dto.CreateCallbackParams) (*dto.CallBack, error) {
	cb, err := c.persistenceQueries.CreateCallback(ctx, db.CreateCallbackParams{
		MerchantID:         param.MerchantID,
		TransactionID:      sql.UUIDOrNull(param.TransactionID),
		PaymentType:        db.PaymentType(param.PaymentType),
		PaymentProvider:    sql.StringOrNull(string(param.PaymentProvider)),
		Trials:             0,
		Status:             db.CallBackStatuses(param.Status),
		Url:                sql.StringOrNull(param.URL),
		Method:             db.Methods(param.Method),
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

		return nil, err
	}

	return &dto.CallBack{
		ID:                 cb.ID,
		MerchantID:         cb.MerchantID,
		TransactionID:      cb.TransactionID.UUID,
		PaymentType:        constant.PaymentType(cb.PaymentType),
		PaymentProvider:    constant.PaymentProvider(cb.PaymentProvider.String),
		Trials:             cb.Trials,
		Status:             string(cb.Status),
		URL:                cb.Url.String,
		Method:             constant.Method(cb.Method),
		CallBackAction:     cb.CallBackAction.String,
		PaymentIntentID:    cb.PaymentIntentID.UUID,
		UserSubscriptionID: cb.UserSubscriptionID.UUID,
		Source:             cb.Source.String,
		CreatedAt:          cb.CreatedAt,
		Locked:             constant.StatusBool(cb.Locked),
	}, nil
}

func (c *callbacks) UpdateCallBack(ctx context.Context, param dto.CallBack) (dto.CallBack, error) {
	cbdb, err := c.persistenceQueries.UpdateCallBack(ctx, db.UpdateCallBackParams{
		ID: param.ID,
		Status: db.NullCallBackStatuses{
			CallBackStatuses: db.CallBackStatuses(param.Status),
			Valid:            param.Status != "",
		},
		Trials:           sql.PositiveInt64OrNull(param.Trials),
		ReasonFailed:     sql.StringOrNull(param.ReasonFailed),
		LastResponseCode: sql.Int64OrNull(param.LastResponseCode),
		NextRetryAt:      sql.TimeOrNull(param.NextRetryAt),
		Locked: db.NullStatusBool{
			StatusBool: db.StatusBool(param.Locked),
			Valid:      param.Locked != constant.StatusBool(""),
		},
		TriggerCount: sql.PositiveInt64OrNull(param.TriggerCount),
	})

	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "call back not found")
			c.logger.Error(ctx,
				"call back not found",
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
		MerchantID:         cbdb.MerchantID,
		TransactionID:      cbdb.TransactionID.UUID,
		PaymentType:        constant.PaymentType(cbdb.PaymentType),
		PaymentProvider:    constant.PaymentProvider(cbdb.PaymentProvider.String),
		Trials:             cbdb.Trials,
		Status:             string(cbdb.Status),
		URL:                cbdb.Url.String,
		Method:             constant.Method(cbdb.Method),
		CallBackAction:     cbdb.CallBackAction.String,
		Source:             cbdb.Source.String,
		PaymentIntentID:    cbdb.PaymentIntentID.UUID,
		UserSubscriptionID: cbdb.UserSubscriptionID.UUID,
		ReasonFailed:       cbdb.ReasonFailed.String,
		LastResponseCode:   cbdb.LastResponseCode.Int64,
		NextRetryAt:        cbdb.NextRetryAt.Time,
		CreatedAt:          cbdb.CreatedAt,
		UpdatedAt:          cbdb.UpdatedAt,
		Locked:             constant.StatusBool(cbdb.Locked),
		TriggerCount:       cbdb.TriggerCount,
	}, nil
}

func (c *callbacks) GetCallBack(ctx context.Context, cb dto.CallBack) (dto.CallBack, error) {
	cbdb, err := c.persistenceQueries.GetCallBackByID(ctx, db.GetCallBackByIDParams{
		ID:                 cb.ID,
		PaymentIntentID:    sql.UUIDOrNull(cb.PaymentIntentID),
		UserSubscriptionID: sql.UUIDOrNull(cb.UserSubscriptionID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "call back not found")
			c.logger.Error(ctx,
				"call back not found",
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
		MerchantID:         cbdb.MerchantID,
		TransactionID:      cbdb.TransactionID.UUID,
		PaymentType:        constant.PaymentType(cbdb.PaymentType),
		PaymentProvider:    constant.PaymentProvider(cbdb.PaymentProvider.String),
		Trials:             cbdb.Trials,
		Status:             string(cbdb.Status),
		URL:                cbdb.Url.String,
		Method:             constant.Method(cbdb.Method),
		CallBackAction:     cbdb.CallBackAction.String,
		Source:             cbdb.Source.String,
		PaymentIntentID:    cbdb.PaymentIntentID.UUID,
		UserSubscriptionID: cbdb.UserSubscriptionID.UUID,
		ReasonFailed:       cbdb.ReasonFailed.String,
		LastResponseCode:   cbdb.LastResponseCode.Int64,
		NextRetryAt:        cbdb.NextRetryAt.Time,
		Locked:             constant.StatusBool(cbdb.Locked),
		CreatedAt:          cbdb.CreatedAt,
		UpdatedAt:          cbdb.UpdatedAt,
		TriggerCount:       cbdb.TriggerCount,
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
			MerchantID:         v.MerchantID,
			TransactionID:      v.TransactionID.UUID,
			PaymentType:        constant.PaymentType(v.PaymentType),
			PaymentProvider:    constant.PaymentProvider(v.PaymentProvider.String),
			Trials:             v.Trials,
			Status:             string(v.Status),
			URL:                v.Url.String,
			Method:             constant.Method(v.Method),
			CallBackAction:     v.CallBackAction.String,
			Source:             v.Source.String,
			PaymentIntentID:    v.PaymentIntentID.UUID,
			UserSubscriptionID: v.UserSubscriptionID.UUID,
			ReasonFailed:       v.ReasonFailed.String,
			LastResponseCode:   v.LastResponseCode.Int64,
			NextRetryAt:        v.NextRetryAt.Time,
			Locked:             constant.StatusBool(v.Locked),
			CreatedAt:          v.CreatedAt,
			UpdatedAt:          v.UpdatedAt,
			TriggerCount:       v.TriggerCount,
		})
	}

	return result, nil
}

func (c *callbacks) AddCallbackHistory(ctx context.Context, param dto.CallbackHistory) (*dto.CallbackHistory, error) {
	cbHistory, err := c.persistenceQueries.CreateCallbackHistory(ctx, db.CreateCallbackHistoryParams{
		CallbackID:   param.CallbackID,
		Status:       db.CallBackStatuses(param.Status),
		ResponseCode: param.ResponseCode,
		RetryCount:   param.RetryCount,
		ReasonFailed: sql.StringOrNull(param.ReasonFailed),
		NextRetryAt:  sql.TimeOrNull(param.NextRetryAt),
	})

	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create callback history")
		c.logger.Error(ctx,
			"unable to create callback history",
			zap.Error(err),
			zap.String("callback-id", param.CallbackID.String()))

		return nil, err
	}

	return &dto.CallbackHistory{
		ID:           cbHistory.ID,
		CallbackID:   cbHistory.CallbackID,
		Status:       string(cbHistory.Status),
		ResponseCode: cbHistory.ResponseCode,
		RetryCount:   cbHistory.RetryCount,
		ReasonFailed: cbHistory.ReasonFailed.String,
		NextRetryAt:  cbHistory.NextRetryAt.Time,
		CreatedAt:    cbHistory.CreatedAt,
		UpdatedAt:    cbHistory.UpdatedAt,
	}, nil
}

func (c *callbacks) GetLastCallbackHistory(ctx context.Context, callbackID uuid.UUID) (*dto.CallbackHistory, error) {
	cbHistory, err := c.persistenceQueries.GetLastCallbackHistory(ctx, callbackID)
	if err != nil {
		err := errors.ErrUnableToGet.Wrap(err, "unable to get last callback history")
		c.logger.Warn(ctx,
			"unable to get last callback history",
			zap.Error(err))

		return nil, err
	}

	return &dto.CallbackHistory{
		ID:           cbHistory.ID,
		CallbackID:   cbHistory.CallbackID,
		Status:       string(cbHistory.Status),
		ResponseCode: cbHistory.ResponseCode,
		RetryCount:   cbHistory.RetryCount,
		ReasonFailed: cbHistory.ReasonFailed.String,
		NextRetryAt:  cbHistory.NextRetryAt.Time,
		CreatedAt:    cbHistory.CreatedAt,
		UpdatedAt:    cbHistory.UpdatedAt,
	}, nil
}

func (c *callbacks) GetCallbackList(ctx context.Context,
	param pagewave.FilterParams) ([]dto.CallBack, *response.MetaData, error) {
	callbacks, metadata, err := c.persistenceQueries.GetCallbackList(ctx, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get callbacks")
		c.logger.Error(ctx, "unable to get callbacks", zap.Error(err))

		return nil, nil, err
	}

	res := []dto.CallBack{}
	for _, callback := range callbacks {
		res = append(res, dto.CallBack{
			ID:                 callback.ID,
			MerchantID:         callback.MerchantID,
			TransactionID:      callback.TransactionID.UUID,
			PaymentType:        constant.PaymentType(callback.PaymentType),
			PaymentProvider:    constant.PaymentProvider(callback.PaymentProvider.String),
			Trials:             callback.Trials,
			Status:             string(callback.Status),
			URL:                callback.Url.String,
			Method:             constant.Method(callback.Method),
			CallBackAction:     callback.CallBackAction.String,
			Source:             callback.Source.String,
			PaymentIntentID:    callback.PaymentIntentID.UUID,
			UserSubscriptionID: callback.UserSubscriptionID.UUID,
			Locked:             constant.StatusBool(callback.Locked),
			ReasonFailed:       callback.ReasonFailed.String,
			LastResponseCode:   callback.LastResponseCode.Int64,
			NextRetryAt:        callback.NextRetryAt.Time,
			CreatedAt:          callback.CreatedAt,
			UpdatedAt:          callback.UpdatedAt,
			TriggerCount:       callback.TriggerCount,
		})
	}

	return res, metadata, nil
}

func (c *callbacks) GetCallbackHistoryList(ctx context.Context,
	param pagewave.FilterParams) ([]dto.CallbackHistory, *response.MetaData, error) {
	callbackHistories, metadata, err := c.persistenceQueries.GetCallbackHistoryList(ctx, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get callback histories")
		c.logger.Error(ctx, "unable to get callback histories", zap.Error(err))

		return nil, nil, err
	}

	res := []dto.CallbackHistory{}

	for _, ch := range callbackHistories {
		callback := dto.CallBack{}
		if ch.Callback.Bytes != nil {
			if err := json.Unmarshal(ch.Callback.Bytes, &callback); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal callback fields")
				c.logger.Error(ctx,
					"unable to unmarshal callback fields", zap.Error(err),
					zap.String("callback", string(ch.Callback.Bytes)))

				return nil, nil, err
			}
		}

		res = append(res, dto.CallbackHistory{
			ID:           ch.ID,
			CallbackID:   ch.CallbackID,
			Callback:     callback,
			Status:       string(ch.Status),
			ResponseCode: ch.ResponseCode,
			RetryCount:   ch.RetryCount,
			ReasonFailed: ch.ReasonFailed.String,
			NextRetryAt:  ch.NextRetryAt.Time,
			CreatedAt:    ch.CreatedAt,
			UpdatedAt:    ch.UpdatedAt,
		})
	}

	return res, metadata, nil
}
