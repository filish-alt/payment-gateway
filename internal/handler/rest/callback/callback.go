package callback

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

type callback struct {
	logger         logit.Logger
	module         module.Callback
	contextTimeout time.Duration
}

func NewCallback(logger logit.Logger,
	module module.Callback, contextTimeout time.Duration) rest.Callback {
	return &callback{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

// TriggerCallback
//
//	@Summary		Trigger a callback by its ID
//	@Description	Manually trigger a specific callback using its unique ID.
//	@Tags			callbacks
//	@Accept			json
//	@Produce		json
//	@param			merchant_id														path		string													false	"merchant id"
//	@param			callback_id														path		string													true	"Unique identifier of the callback to trigger"
//	@Success		200																{object}	doc.SuccessResponse{data=nil,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400,401,500														{object}	doc.ErrorResponse
//	@Router			/merchant/{merchant_id}/callbacks/{callback_id}/trigger [post]																																		"bad request"
//	@Router			/system/callbacks/{callback_id}/trigger [post]
//	@security		BearerAuth
func (cb *callback) TriggerCallback(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), cb.contextTimeout)
	defer cancel()

	_, domain, err := utils.GetMerchantIDFromContext(c, cb.contextTimeout)
	if err != nil {
		cb.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	err = cb.module.TiggerCallbackByID(ctx, c.Param("callback_id"), domain)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}

// GetCallbackList
//
//	@Summary		Get List of callbacks
//	@Description	Retrieve a list of callbacks.
//	@Tags			callbacks
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string															false	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams											false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.CallBack,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400,401,500		{object}	doc.ErrorResponse												"bad request"
//	@Router			/merchants/{merchant_id}/callbacks  [get]
//	@Router			/system/callbacks [get]
//	@Router			/internal/callbacks [get]
//	@security		BearerAuth
func (cb *callback) GetCallbackList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), cb.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind callback filter param data")
		cb.logger.Error(ctx, "unable to bind callback filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, domain, err := utils.GetMerchantIDFromContext(c, cb.contextTimeout)
	if err != nil {
		cb.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	param, err = utils.AddMerchantFilterToParam(param, mID, domain,
		utils.FilterableFlags{
			Merchant: true,
			Internal: true,
		})
	if err != nil {
		cb.logger.Error(ctx, "unable to add merchant filter to param",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, metadata, err := cb.module.GetCallbackList(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// GetCallbackHistoryList
//
//	@Summary		Get List of callback histories
//	@Description	Retrieve a list of callback histories.
//	@Tags			callbacks
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string																	false	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams													false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.CallbackHistory,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400,401,500		{object}	doc.ErrorResponse														"bad request"
//	@Router			/merchants/{merchant_id}/callback-histories  [get]
//	@Router			/system/callback-histories [get]
//	@Router			/internal/callback-histories [get]
//	@security		BearerAuth
func (cb *callback) GetCallbackHistoryList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), cb.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind callback filter param data")
		cb.logger.Error(ctx, "unable to bind callback filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, domain, err := utils.GetMerchantIDFromContext(c, cb.contextTimeout)
	if err != nil {
		cb.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	param, err = utils.AddMerchantFilterToParam(param, mID, domain,
		utils.FilterableFlags{
			Merchant: true,
			Internal: true,
		})
	if err != nil {
		cb.logger.Error(ctx, "unable to add merchant filter to param",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, metadata, err := cb.module.GetCallbackHistoryList(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}
