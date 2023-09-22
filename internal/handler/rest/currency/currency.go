package currency

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

type currency struct {
	logger         logit.Logger
	module         module.Currency
	contextTimeout time.Duration
}

func InitCurrency(logger logit.Logger,
	module module.Currency,
	contextTimeout time.Duration) rest.Currency {
	return &currency{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}
func (cr *currency) GetAllCurrencies(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), cr.contextTimeout)
	defer cancel()
	currencies, err := cr.module.GetAllCurrencies(ctx)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusCreated, currencies, nil)
}
