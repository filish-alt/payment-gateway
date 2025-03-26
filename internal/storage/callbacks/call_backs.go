package callbacks

import (
	"context"
	customErr "errors"
	"net/url"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"strings"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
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

func (c *callbacks) AddCallBack(ctx context.Context, param dto.CreateCallbackParams,
	pi *dto.PaymentIntent) (*dto.CallBack, error) {
	var validationErrors []string

	// Validate URL
	if param.URL == "" {
		validationErrors = append(validationErrors, "callback url is required")
	} else if _, err := url.ParseRequestURI(param.URL); err != nil {
		validationErrors = append(validationErrors, "invalid callback url provided")
	}

	// Validate Method
	if param.Method == constant.Method("") {
		validationErrors = append(validationErrors, "callback method is required")
	}
	validMethods := map[constant.Method]bool{
		constant.MethodPost:  true,
		constant.MethodPut:   true,
		constant.MethodPatch: true,
	}
	if _, exists := validMethods[param.Method]; !exists {
		validationErrors = append(validationErrors, "callback method must be among POST,PUT and PATCH")
	}

	// Validate PaymentType
	if param.PaymentType == constant.PaymentType("") {
		validationErrors = append(validationErrors, "payment type is required")
	}
	validPaymentTypes := map[constant.PaymentType]bool{
		constant.PaymentTypeOneTime:   true,
		constant.PaymentTypeRecurring: true,
		constant.PaymentTypeBiller:    true,
		constant.PaymentTypeCancel:    true,
	}
	if _, exists := validPaymentTypes[param.PaymentType]; !exists {
		validationErrors = append(validationErrors, "payment type must be among ONETIME, RECURRING, BILLER, and CANCEL")
	}

	// Validate Status
	if param.Status == constant.Status("") {
		validationErrors = append(validationErrors, "callback status is required")
	}
	validCallackStatuses := map[constant.Status]bool{
		constant.StatusProcessing: true,
		constant.StatusSucceeded:  true,
		constant.StatusFailed:     true,
	}
	if _, exists := validCallackStatuses[param.Status]; !exists {
		validationErrors = append(validationErrors, "callback status must be among PROCESSING,SUCCEEDED and FAILED")
	}

	// Validate CallBackAction
	if param.CallBackAction == "" {
		validationErrors = append(validationErrors, "callback action is required")
	}

	// Validate Source
	if param.Source == "" {
		validationErrors = append(validationErrors, "callback source is required")
	}

	// Validate MerchantID
	if param.MerchantID == uuid.Nil {
		validationErrors = append(validationErrors, "merchant id must be valid UUID")
	}

	// Validate PaymentIntentID
	if param.PaymentType != constant.PaymentTypeCancel {
		if param.PaymentIntentID == uuid.Nil {
			validationErrors = append(validationErrors, "payment intent id is required")
		}
	} else {
		if param.PaymentIntentID != uuid.Nil {
			validationErrors = append(validationErrors, "payment intent id must be nil for cancellation")
		}
	}

	// Validate UserSubscriptionID
	if param.PaymentType == constant.PaymentTypeCancel || param.PaymentType == constant.PaymentTypeRecurring {
		if param.UserSubscriptionID == uuid.Nil {
			validationErrors = append(validationErrors, "user subscription id is required")
		}
	} else if param.PaymentType == constant.PaymentTypeBiller || param.PaymentType == constant.PaymentTypeOneTime {
		if param.UserSubscriptionID != uuid.Nil {
			validationErrors = append(validationErrors, "user subscription id must be nil for ONETIME and BILLER")
		}
	}

	// Validate PaymentProvider
	if param.PaymentType != constant.PaymentTypeCancel && param.PaymentProvider == "" {
		validationErrors = append(validationErrors, "payment provider is required")
	}

	// Validate TransactionID
	if pi != nil {
		if param.PaymentType != constant.PaymentTypeCancel && pi.Status == constant.StatusSucceeded {
			if param.TransactionID == uuid.Nil {
				validationErrors = append(validationErrors, "transaction id is required")
			}
		} else if pi.Status == constant.StatusFailed && param.TransactionID != uuid.Nil {
			validationErrors = append(validationErrors, "transaction id must be nil for failed payments")
		}
	} else {
		// If PaymentIntent is nil and PaymentType is NOT cancel, it is required
		if param.PaymentType != constant.PaymentTypeCancel {
			validationErrors = append(validationErrors, "payment intent is required")
		}

		// Ensure TransactionID is nil for cancellations
		if param.PaymentType == constant.PaymentTypeCancel && param.TransactionID != uuid.Nil {
			validationErrors = append(validationErrors, "transaction id must be nil for cancellations")
		}
	}

	// Validate Locked Status
	if param.Locked != constant.StatusBoolYes && param.Locked != constant.StatusBoolNO {
		validationErrors = append(validationErrors, "callback lock is required and must be YES or NO")
	}

	// Return validation errors as a single error
	if len(validationErrors) > 0 {
		return nil, customErr.New(strings.Join(validationErrors, "; "))
	}

	cb, err := c.persistenceQueries.Queries.CreateCallback(ctx, db.CreateCallbackParams{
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

func (c *callbacks) UpdateCallBackStatus(ctx context.Context, param dto.CallBack) (dto.CallBack, error) {
	cbdb, err := c.persistenceQueries.Queries.UpdateCallBack(ctx, db.UpdateCallBackParams{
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
		c.logger.Error(ctx,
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
