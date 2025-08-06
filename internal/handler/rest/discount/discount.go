package discount

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant"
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

// CreateDiscount
//
//	@Summary		Create Discount
//	@Description	Create a new Discount with the provided details.
//	@Tags			discounts
//	@Accept			json
//	@Produce		json
//	@param			discount	body		dto.CreateDiscountParams	true	"discount detail"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.Discount,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/discounts [post]
//	@Router			/internal/discounts [post]
//	@security		BearerAuth
func (d *discount) CreateDiscount(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), d.contextTimeout)
	defer cancel()

	req := dto.CreateDiscountParams{}
	if err := c.ShouldBindJSON(&req); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input to create discount")
		d.logger.Error(ctx, "invalid input to create discount", zap.Error(err))

		_ = c.Error(err)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, d.contextTimeout)
	if err != nil {
		d.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	discount, err := d.discountModule.CreateDiscounts(ctx, mID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, discount, nil)
}

// GetDiscountListByCodes
//
//	@Summary		Get List of Discounts
//	@Description	Retrieve a list of Discounts.
//	@Tags			discounts
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string																false	"merchant id"
//	@param			discount_code	path		string																true	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams												false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.DiscountList,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400,401,500		{object}	doc.ErrorResponse													"bad request"
//	@Router			/merchants/{merchant_id}/discounts/{discount_code} [get]
//	@Router			/system/discounts/{discount_code} [get]
//	@Router			/internal/discounts/{discount_code} [get]
//	@security		BearerAuth
func (d *discount) GetDiscountListByCodes(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), d.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind discount filter param data")
		d.logger.Error(ctx, "unable to bind discount filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, domain, err := utils.GetMerchantIDFromContext(c, d.contextTimeout)
	if err != nil {
		d.logger.Error(ctx, "unable to get merchant id from context",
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
		d.logger.Error(ctx, "unable to add merchant filter to param",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, metadata, err := d.discountModule.GetDiscountListByCodes(ctx, param, c.Param("discount_code"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// ValidateDiscount
//
//	@Summary		validate Discount
//	@Description	validate Discount with the discount code.
//	@Tags			discounts
//	@Accept			json
//	@Produce		json
//	@param			discounts	body		dto.ValidateDiscount	true	"discount detail"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.DiscountedSubscriptionDetail,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/checkout/discounts/validate [patch]
func (d *discount) ValidateDiscount(c *gin.Context) {
	var err error

	ctx, cancel := context.WithTimeout(c.Request.Context(), d.contextTimeout)
	defer cancel()

	req := dto.ValidateDiscount{}
	if err := c.ShouldBindJSON(&req); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "unable to bind validate discount params")
		d.logger.Error(ctx, "unable to bind validate discount params", zap.Error(err))

		_ = c.Error(err)

		return
	}

	var discount *dto.DiscountedSubscriptionDetail

	switch req.PaymentType {
	case constant.PaymentTypeOneTime:
		discount, err = d.discountModule.ValidateWebDiscount(ctx, req)
	default:
		discount, err = d.discountModule.ValidateDiscount(ctx, req)
	}

	if err != nil || discount == nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, discount, nil)
}

// DiscountCodeExists
//
//	@Summary		Discount Code Exists
//	@Description	check if the discount code exists.
//	@Tags			discounts
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string	false	"merchant id"
//	@param			discount_code	path		string	false	"discount code"
//	@Success		200				{object}	doc.SuccessResponse{data=constant.StatusBool,meta_data=interface{}}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/discounts/exists/{discount_code} [patch]
//	@Router			/internal/discounts/exists/{discount_code} [patch]
func (d *discount) DiscountCodeExists(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), d.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, d.contextTimeout)
	if err != nil {
		d.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	existsYESorNO, err := d.discountModule.DiscountCodeExists(ctx, mID, c.Param("discount_code"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, existsYESorNO, nil)
}

// GetDiscountCodesList
//
//	@Summary		Get List of Discount Codes
//	@Description	Retrieve a list of Discount Codess.
//	@Tags			discounts
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string																	false	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams													false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.MerchantDiscount,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400				{object}	response.ErrorResponse													"required field error"
//	@Failure		401				{object}	response.ErrorResponse													"unauthorized"
//	@Failure		403				{object}	response.ErrorResponse													"access denied"
//	@Router			/merchants/{merchant_id}/discounts [get]
//	@Router			/system/discounts [get]
//	@Router			/internal/discounts [get]
//	@security		BearerAuth
func (d *discount) GetDiscountCodesList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), d.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind discount filter param data")
		d.logger.Error(ctx, "unable to bind discount filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, domain, err := utils.GetMerchantIDFromContext(c, d.contextTimeout)
	if err != nil {
		d.logger.Error(ctx, "unable to get merchant id from context",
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
		d.logger.Error(ctx, "unable to add merchant filter to param",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, metadata, err := d.discountModule.GetDiscountCodesList(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// UpdateDiscount
//
//	@Summary		Update Discount Details
//	@Description	Update some of Discount details.
//	@Tags			discounts
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string															true	"merchant_id"
//	@param			discount_id		path		string															true	"mid"
//	@param			update_discount	body		dto.UpdateDiscountParams										true	"update_discount_params"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.Discount,meta_data=interface{}}	//nolint:lll
//	@Failure		400,401,500		{object}	doc.ErrorResponse												"bad request"
//	@Router			/merchants/{merchant_id}/discounts/{id} [patch]
//	@Router			/internal/discounts/{id} [patch]
//	@security		BearerAuth
func (d *discount) UpdateDiscount(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), d.contextTimeout)
	defer cancel()

	req := dto.UpdateDiscountParams{}
	if err := c.ShouldBindJSON(&req); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err,
			"unable to bind new discount details")
		d.logger.Error(ctx, "unable to bind new discount details",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, d.contextTimeout)
	if err != nil {
		d.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	discount, err := d.discountModule.UpdateDiscount(ctx,
		req, c.Param("id"), mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c,
		http.StatusOK, discount, nil)
}

// GetDiscountByID
//
//	@Summary		Get Discount Details
//	@Description	Retrieve a list of Discount Codess.
//	@Tags			discounts
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string																false	"merchant id"
//	@param			id			path		string																true	"discount id"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.DiscountList,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400,401,500	{object}	doc.ErrorResponse													"bad request"
//	@Router			/merchants/{merchant_id}/discount/{id} [get]
//	@Router			/system/merchants/{merchant_id}/discount/{id} [get]
//	@Router			/internal/discount/{id} [get]
//	@security		BearerAuth
func (d *discount) GetDiscountByID(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), d.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, d.contextTimeout)
	if err != nil {
		d.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	discount, err := d.discountModule.GetDiscountByID(ctx,
		c.Param("id"), mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c,
		http.StatusOK, discount, nil)
}
