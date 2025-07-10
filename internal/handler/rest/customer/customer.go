package customer

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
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
//	@Router			/system/customers [get]
//	@Router			/internal/customers [get]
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

	mID, domain, err := utils.GetMerchantIDFromContext(c, cu.contextTimeout)
	if err != nil {
		cu.log.Error(ctx, "unable to get merchant id from context",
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
		cu.log.Error(ctx, "unable to add merchant filter to param",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	result, metadata, err := cu.customerModule.GetAllCustomers(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, metadata)
}

// GetActiveSubscribersMetrics
//
//	@Summary		Get Active Subscribers Metrics
//	@Description	Compute current and previous window metrics for active subscribers.
//	@Tags			Customers
//	@Accept			json
//	@Produce		json
//	@param			merchant_id			path		string	true	"merchant id"
//	@Param			interval			query		int		true	"Days between start/end"
//	@Param			curr_window_start	query		string	true	"Current window start (RFC3339)"
//	@Param			curr_window_end		query		string	true	"Current window end (RFC3339)"
//	@Param			prev_window_start	query		string	true	"Previous window start (RFC3339)"
//	@Param			prev_window_end		query		string	true	"Previous window end (RFC3339)"
//	@Success		200					{object}	doc.SuccessResponse{data=dto.GetActiveSubscribersMetricsResponse,meta_data=interface{}}
//	@Failure		400,401,500			{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/customers/active-subscribers-metrics [get]
//	@Security		BearerAuth
func (cu *customer) GetActiveSubscribersMetrics(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), cu.contextTimeout)
	defer cancel()

	merchantID := c.Param("merchant_id")

	var q dto.ActiveSubscribersMetricsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind missing query parameters")
		cu.log.Error(ctx, "query binding failed", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := cu.customerModule.GetActiveSubscribersMetrics(ctx, merchantID, q.ToRequest())
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// GetIncomingCustomerMetrics
//
//	@Summary		Get Incoming Customer Metrics
//	@Description	Compute current and previous window metrics for new customers.
//	@Tags			Customers
//	@Accept			json
//	@Produce		json
//	@param			merchant_id			path		string	true	"merchant id"
//	@Param			interval			query		int		true	"Days between start/end"
//	@Param			curr_window_start	query		string	true	"Current window start (RFC3339)"
//	@Param			curr_window_end		query		string	true	"Current window end (RFC3339)"
//	@Param			prev_window_start	query		string	true	"Previous window start (RFC3339)"
//	@Param			prev_window_end		query		string	true	"Previous window end (RFC3339)"
//	@Success		200					{object}	doc.SuccessResponse{data=dto.GetIncomingCustomerMetricsResponse,meta_data=interface{}}
//	@Failure		400,401,500			{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/customers/incoming-metrics [get]
//	@Security		BearerAuth
func (cu *customer) GetIncomingCustomerMetrics(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), cu.contextTimeout)
	defer cancel()

	merchantID := c.Param("merchant_id")

	var q dto.IncomingCustomerMetricsQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind missing query parameters")
		cu.log.Error(ctx, "query binding failed", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := cu.customerModule.GetIncomingCustomerMetrics(ctx, merchantID, q.ToRequest())
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// GetTopSpendingCustomers
//
//	@Summary		Get top spending customers
//	@Description	Retrieves customers ordered by total spending with pagination support.
//	@Tags			Customers
//	@Accept			json
//	@Produce		json
//	@param			payment_type	query		string	false	"Filter by payment type (ONETIME/RECURRING)"
//	@param			page			query		int		false	"Page number"		default(1)
//	@param			per_page		query		int		false	"Items per page"	default(10)
//	@param			start_time		query		string	true	"Start time (RFC3339 format)"
//	@param			end_time		query		string	true	"End time (RFC3339 format)"
//	@param			merchant_id		path		string	true	"merchant id"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.GetTopSpendingCustomersRow,meta_data=doc.MetaData}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/customers/top-spenders [get]
//	@security		BearerAuth
func (cu *customer) GetTopSpendingCustomers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), cu.contextTimeout)
	defer cancel()

	var param dto.TopSpendingCustomersQueryParams
	if err := c.ShouldBindQuery(&param); err != nil {
		er := errors.ErrBadRequest.Wrap(err, "invalid query parameters")
		cu.log.Error(ctx, "invalid query parameters", zap.Error(err))
		_ = c.Error(er)

		return
	}

	merchantID := c.Param("merchant_id")

	result, metadata, err := cu.customerModule.GetTopSpendingCustomers(ctx, merchantID, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, metadata)
}

// GetPaymentTypeSummaryByMerchant
//
//	@Summary		Get payment type summary
//	@Description	Returns payment type distribution summary for a merchant
//	@Tags			Customers
//	@Accept			json
//	@Produce		json
//	@param			merchant_id			path		string	true	"merchant id"
//	@Param			curr_window_start	query		string	true	"Current window start (RFC3339)"
//	@Param			curr_window_end		query		string	true	"Current window end (RFC3339)"
//	@Success		200					{object}	doc.SuccessResponse{data=dto.PaymentTypeSummaryByMerchantResponse,meta_data=interface{}}
//	@Failure		400,401,500			{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/customers/payment-type-summary [get]
//	@Security		BearerAuth
func (cu *customer) GetPaymentTypeSummaryByMerchant(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), cu.contextTimeout)
	defer cancel()

	merchantID := c.Param("merchant_id")

	var q dto.PaymentTypeSummaryByMerchantQuery
	if err := c.ShouldBindQuery(&q); err != nil {
		er := errors.ErrBadRequest.Wrap(err, "invalid query parameters")
		cu.log.Error(ctx, "query binding failed", zap.Error(err))
		_ = c.Error(er)
		return
	}

	data, err := cu.customerModule.GetPaymentTypeSummaryByMerchant(ctx, merchantID, q.ToRequest())
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}
