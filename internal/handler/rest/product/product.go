package product

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant"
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

type product struct {
	contextTimeout time.Duration
	productModule  module.Product
	log            logit.Logger
}

func Init(productModule module.Product, log logit.Logger, timeout time.Duration) rest.Product {
	return &product{
		contextTimeout: timeout,
		productModule:  productModule,
		log:            log,
	}
}

func (p *product) CreateProduct(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	product := dto.CreateProduct{}
	err := c.ShouldBind(&product)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind product data")
		p.log.Info(c, "unable to bind product data", zap.Error(err))
		_ = c.Error(er)
		return
	}

	result, err := p.productModule.CreateProduct(ctx, c.Param("merchant_id"), product)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, result, nil)
}

func (p *product) GetAllProducts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}
	err := c.ShouldBind(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		p.log.Info(c, "unable to bind filter param data", zap.Error(err))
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
	result, metadata, err := p.productModule.GetAllProducts(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, metadata)
}
func (p *product) GetProductByID(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	result, err := p.productModule.GetProductByID(ctx, c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, nil)
}
func (p *product) GetProductPriceslist(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()
	param := pagewave.PgnFltQueryParams{}
	err := c.ShouldBind(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		p.log.Info(c, "unable to bind filter param data", zap.Error(err))
		_ = c.Error(er)
		return
	}
	// ToDo: refactor the module to accept the param
	data, metadata, err := p.productModule.GetProductPriceslist(ctx, param, c.Param("merchant_id"), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusCreated, data, metadata)
}
func (p *product) UpdateProduct(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	product := dto.UpdateProduct{}
	err := c.ShouldBind(&product)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind product data")
		p.log.Info(c, "unable to bind product data", zap.Error(err))
		_ = c.Error(er)
		return
	}

	result, err := p.productModule.UpdateProduct(ctx, c.Param("merchant_id"), c.Param("id"), product)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, nil)
}
