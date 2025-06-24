package customer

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

type customer struct {
	contextTimeout time.Duration
	customerModule module.Customer
	log            logit.Logger
}

func Init(customerModule module.Customer, log logit.Logger, timeout time.Duration) rest.Customer {
	return &customer{
		contextTimeout: timeout,
		customerModule: customerModule,
		log:            log,
	}
}

// GetAllCustomers
//
//	@Summary		Get Customers List
//	@Description	Retrieve a list of customers.
//	@Tags			Customers
//	@Accept			json
//	@Produce		json
//	@param			filter_param	query		doc.PgnFltQueryParams	false	"filters"
//	@param			merchant_id		path		string					false	"merchant id"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.CustomerList,meta_data=doc.MetaData}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/customers [get]
//	@Router			/system/customers [get]
//	@Router			/merchants/{merchant_id}/customers [get]
//	@security		BearerAuth
func (cu *customer) GetAllCustomers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), cu.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		cu.log.Error(ctx, "unable to bind filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, err := utils.GetMerchantIDFromContext(c, cu.contextTimeout)
	if err != nil {
		cu.log.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	if param.Filter != "" {
		param.Filter = pagewave.AddFilter(param.Filter, "merchant_id", "=", `"`+mID+`"`)
	} else {
		param.Filter = pagewave.CreateFilter("merchant_id", "=", mID)
	}

	result, metadata, err := cu.customerModule.GetAllCustomers(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, metadata)
}

// GetIncomingCustomerMetrics
//
//	@Summary		Get Incoming Customer Metrics
//	@Description	Compute current and previous window metrics for new customers.
//	@Tags			Customers
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string	true	"Merchant ID"
//	@param			time_label		query		string	true	"Time label (e.g. '1 day', '7 days', '15 days', '1 month', '1 year')"
//	@Success		200	{object}	doc.SuccessResponse{data=dto.GetIncomingCustomerMetrics}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request or server error"
//	@Router			/merchants/{merchant_id}/customers/incoming-metrics [get]
//	@security		BearerAuth
func (c *customer) GetIncomingCustomerMetrics(ctx *gin.Context) {
	reqCtx, cancel := context.WithTimeout(ctx.Request.Context(), c.contextTimeout)
	defer cancel()

	merchantID := ctx.Param("merchant_id")
	timeLabel := ctx.Query("time_label")

	data, err := c.customerModule.GetIncomingCustomerMetrics(reqCtx, merchantID, timeLabel)
	if err != nil {
		_ = ctx.Error(err)
		return
	}

	response.SendSuccessResponse(ctx, http.StatusOK, data, nil)
}
