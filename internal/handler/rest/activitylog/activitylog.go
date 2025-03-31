package activitylog

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type activityLog struct {
	logger         logit.Logger
	module         module.ActivityLog
	contextTimeout time.Duration
}

func NewActivityLog(logger logit.Logger,
	module module.ActivityLog,
	contextTimeout time.Duration) rest.ActivityLog {
	return &activityLog{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}
func (m *activityLog) GetActivityLogList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}
	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		m.logger.Error(ctx, "unable to bind filter param data", zap.Error(err))
		_ = c.Error(er)
		return
	}
	mID, err := utils.GetMerchantIDFromContext(c, m.contextTimeout)
	if err != nil {
		m.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))
		_ = c.Error(err)
		return
	}
	if param.Filter != "" {
		param.Filter = pagewave.AddFilter(param.Filter, "merchant_id", "=", `"`+mID+`"`)
	} else {
		param.Filter = pagewave.CreateFilter("merchant_id", "=", mID)
	}
	result, metadata, err := m.module.GetActivityLogList(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, result, metadata)
}
