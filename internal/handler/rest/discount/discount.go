package discount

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

type discount struct {
	contextTimeout time.Duration
	discountModule module.Discount
	logger         logit.Logger
}

func Init(discountModule module.Discount, log logit.Logger, timeout time.Duration) rest.Discount {
	return &discount{
		contextTimeout: timeout,
		discountModule: discountModule,
		logger:         log,
	}
}

// CreateMerchant
//
//	@Summary		Create Discount
//	@Description	Create a new Discount with the provided details.
//	@Tags			discounts
//	@Accept			json
//	@Produce		json
//	@param			discount	body		dto.CreateDiscountParams	true	"discount detail"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.Discount,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/discount [post]
//	@security		BearerAuth
func (d *discount) CreateDiscount(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), d.contextTimeout)
	defer cancel()
	req := dto.CreateDiscountParams{}
	if err := c.ShouldBindJSON(&req); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input to create discount")
		d.logger.Info(c,
			"invalid input to create discount", zap.Error(err))

		_ = c.Error(err)
		return
	}
	discount, err := d.discountModule.CreateDiscounts(ctx, req)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusCreated, discount, nil)
}

// GetAllDiscounts
//
//	@Summary		Get List of Discounts
//	@Description	Retrieve a list of Discounts.
//	@Tags			Discounts
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string															false	"merchant id"
//	@param			discount_code	path		string															false	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams											false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.Discount,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400,401,500		{object}	doc.ErrorResponse												"bad request"
//	@Router			/merchants/{merchant_id}/discounts/{discount_code} [get]
//	@security		BearerAuth
func (d *discount) GetDiscountlistByCodes(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), d.contextTimeout)
	defer cancel()
	param := pagewave.PgnFltQueryParams{}
	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind price filter param data")
		d.logger.Info(c, "unable to bind price filter param data", zap.Error(err))
		_ = c.Error(er)
		return
	}
	data, metadata, err := d.discountModule.GetDiscountlistByCodes(ctx, param,
		c.Param("merchant_id"), c.Param("discount_code"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// GetAllDiscounts
//
//	@Summary		Get List of Discount Codes
//	@Description	Retrieve a list of Discount Codess.
//	@Tags			Discounts
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string																	false	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams													false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.MerchantDiscount,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400,401,500		{object}	doc.ErrorResponse														"bad request"
//	@Router			/merchants/{merchant_id}/discounts [get]
//	@security		BearerAuth
func (d *discount) GetDiscountCodesList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), d.contextTimeout)
	defer cancel()
	param := pagewave.PgnFltQueryParams{}
	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind price filter param data")
		d.logger.Info(c, "unable to bind price filter param data", zap.Error(err))
		_ = c.Error(er)
		return
	}
	data, metadata, err := d.discountModule.GetDiscountCodesList(ctx, param, c.Param("merchant_id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}
