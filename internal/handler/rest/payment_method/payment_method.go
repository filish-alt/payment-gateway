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

func (p *paymentMethod) GetAllPaymentMethods(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.BindQuery(&param)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.logger.Info(c, "unable to bind filter params", zap.Error(err))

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
