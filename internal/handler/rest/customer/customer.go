package customer

import (
	"context"
	"fmt"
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

// GetTopSpendingCustomers
//
//	@Summary		Get top spending customers
//	@Description	Retrieves customers ordered by total spending with pagination support.
//	@Tags			Customers
//	@Accept			json
//	@Produce		json
//	@param			payment_type	query		string					false	"Filter by payment type (ONETIME/RECURRING)"
//	@param			page			query		int						false	"Page number"		default(1)
//	@param			per_page		query		int						false	"Items per page"	default(10)
//	@param			start_time		query		string					true	"Start time (RFC3339 format)"
//	@param			end_time		query		string					true	"End time (RFC3339 format)"
//	@param			merchant_id		path		string					true	"merchant id"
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

	fmt.Println("##############################################################")
	fmt.Println("##############################################################")
	fmt.Println("##############################################################")
	fmt.Println("err: ", err, "result: ", result)
	fmt.Println("##############################################################")
	fmt.Println("request: ", param)

	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, metadata)
}
