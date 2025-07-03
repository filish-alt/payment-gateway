package price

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
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type prices struct {
	module         module.PriceConfig
	logger         logit.Logger
	contextTimeout time.Duration
}

func InitPriceConfig(module module.PriceConfig,
	logger logit.Logger, contextTimeout time.Duration) rest.PriceConfig {
	return &prices{
		module:         module,
		logger:         logger,
		contextTimeout: contextTimeout,
	}
}

// CreatePriceConfig
//
//	@Summary		Create Price Configuration
//	@Description	Create a pricing plan for a product or subscription.
//	@Tags			pricing
//	@Accept			json
//	@Produce		json
//	@Param			product_id		path		string						true	"Product ID"
//	@param			merchant_id		path		string						true	"merchant id"
//	@param			price			body		dto.CreatePriceConfigParams	true	"price config detail"
//	@Success		201				{object}	doc.SuccessResponse{data=dto.PriceConfig,meta_data=interface{}}
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/products/{product_id}/prices [post]
//	@security		BearerAuth
func (p *prices) CreatePriceConfig(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	priceConfig := dto.CreatePriceConfigParams{}

	err := c.ShouldBindJSON(&priceConfig)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input to create price config")
		p.logger.Error(ctx, "unable to bind price config data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, err := p.module.CreatePriceConfig(ctx, mID, c.Param("product_id"), priceConfig)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}

// DeletePriceConfig
//
//	@Summary		delete Price Configuration
//	@Description	delete a pricing plan from.
//	@Tags			pricing
//	@Accept			json
//	@Produce		json
//	@Param			id			path	string	true	"ID"
//	@param			merchant_id	path	string	true	"merchant id"
//	@Success		204
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/prices/{id} [delete]
//	@security		BearerAuth
func (p *prices) DeletePriceConfig(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	err = p.module.DeletePriceConfig(ctx, mID, c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusNoContent, nil, nil)
}

// UpdatePriceConfig
//
//	@Summary		Update Price Configuration
//	@Description	Update a pricing plan for a product or subscription.
//	@Tags			pricing
//	@Accept			json
//	@Produce		json
//	@Param			id				path		string						true	"ID"
//	@param			merchant_id		path		string						true	"merchant id"
//	@param			price			body		dto.UpdatePriceConfigParams	true	"price config detail"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.Price,meta_data=interface{}}
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse
//	@Router			/merchants/{merchant_id}/prices/{id} [patch]
//	@security		BearerAuth
func (p *prices) UpdatePriceConfig(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	priceConfig := dto.UpdatePriceConfigParams{}

	err := c.ShouldBindJSON(&priceConfig)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input to create price config")
		p.logger.Error(ctx, "unable to bind price config data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := p.module.UpdatePriceConfig(ctx, c.Param("id"), priceConfig)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}
