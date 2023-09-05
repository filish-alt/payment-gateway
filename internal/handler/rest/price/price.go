package price

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type prices struct {
	module         module.PriceConfig
	logger         logit.Logger
	contextTimeout time.Duration
}

func InitPriceConfig(module module.PriceConfig, logger logit.Logger, contextTimeout time.Duration) rest.PriceConfig {
	return &prices{
		module:         module,
		logger:         logger,
		contextTimeout: contextTimeout,
	}
}
func (p *prices) CreatePriceConfig(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	priceConfig := dto.CreatePriceConfigParams{}
	err := c.ShouldBindJSON(&priceConfig)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input to create price config")
		p.logger.Error(c,
			"unable to bind price config data", zap.Error(err))
		_ = c.Error(er)
		return
	}

	data, err := p.module.CreatePriceConfig(ctx, priceConfig)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}
func (p *prices) GetPriceListByProduct(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()
	param := pagewave.PgnFltQueryParams{}
	err := c.ShouldBind(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		p.logger.Info(c, "unable to bind filter param data", zap.Error(err))
		_ = c.Error(er)
		return
	}
	if param.Filter != "" {
		param.Filter = pagewave.AddFilter(param.Filter, "product_id", "=", `"`+c.Param("product_id")+`"`)
	} else {
		param.Filter = pagewave.CreateFilter("product_id", "=", c.Param("product_id"))
	}
	// ToDo: refactor the module to accept the param
	data, metadata, err := p.module.GetPricesByProductID(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusCreated, data, metadata)
}
