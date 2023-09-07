package customer

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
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
func (cu *customer) GetAllCustomers(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), cu.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}
	err := c.ShouldBind(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		cu.log.Info(c, "unable to bind filter param data", zap.Error(err))
		_ = c.Error(er)
		return
	}

	if c.GetString("x-domain") == string(constant.Merchant) {
		id := c.Param("merchant_id")
		if param.Filter != "" {
			param.Filter = pagewave.AddFilter(param.Filter, "merchant_id", "=", `"`+id+`"`)
		} else {
			param.Filter = pagewave.CreateFilter("merchant_id", "=", id)
		}
	}
	result, metadata, err := cu.customerModule.GetAllCustomers(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, metadata)
}
