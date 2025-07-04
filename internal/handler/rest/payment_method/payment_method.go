package paymentmethod

import (
	"context"
	"net/http"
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

type paymentMethod struct {
	logger         logit.Logger
	module         module.PaymentMethod
	contextTimeout time.Duration
}

func Init(logger logit.Logger,
	module module.PaymentMethod,
	contextTimeout time.Duration) rest.PaymentMethod {
	return &paymentMethod{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

// GetAllPaymentMethods
//
//	@Summary		Get List of payment methods
//	@Description	Retrieve a list of payment methods.
//	@Tags			payment-methods
//	@Accept			json
//	@Produce		json
//	@param			filter_param	query		doc.PgnFltQueryParams													false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.PaymentMethod,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400,401,500		{object}	doc.ErrorResponse														"bad request"
//	@Router			/merchants/{merchant_id}/payment-methods [get]
//	@Router			/payment-methods [get]
//	@Router			/internal/payment-methods [get]
//	@Router			/checkout/payment-methods [get]
//	@Router			/system/payment-methods [get]
func (p *paymentMethod) GetAllPaymentMethods(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.logger.Error(ctx, "unable to bind filter params", zap.Error(err))

		_ = c.Error(er)

		return
	}

	data, metadata, err := p.module.GetAllPaymentMethods(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}
