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

// CreateProduct
//
//	@Summary		Create Product
//	@Description	Create a new product.
//	@Tags			products
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string				true	"merchant id"
//	@param			product		body		dto.CreateProduct	true	"product detail"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.Product,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/products [post]
//	@security		BearerAuth
func (p *product) CreateProduct(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	product := dto.CreateProduct{}

	err := c.ShouldBind(&product)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind create product data")
		p.log.Error(ctx, "unable to bind create product data", zap.Error(err))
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

// GetAllProducts
//
//	@Summary		Get List of Products
//	@Description	Retrieve a list of products.
//	@Tags			products
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string															false	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams											false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.Product,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400,401,500		{object}	doc.ErrorResponse												"bad request"
//	@Router			/merchants/{merchant_id}/products [get]
//	@Router			/system/products [get]
//	@security		BearerAuth
func (p *product) GetAllProducts(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		p.log.Error(ctx, "unable to bind filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	if domain, ok := ctx.Value("x-domain").(string); ok {
		mID := c.Param("merchant_id")

		switch domain {
		case string(constant.Merchant):
			if param.Filter != "" {
				param.Filter = pagewave.AddFilter(param.Filter, "merchant_id", "=", `"`+mID+`"`)
			} else {
				param.Filter = pagewave.CreateFilter("merchant_id", "=", mID)
			}
		}
	}

	result, metadata, err := p.productModule.GetAllProducts(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, metadata)
}

// GetProductByID
//
//	@Summary		Get Product Details
//	@Description	Retrieve details of a specific product.
//	@Tags			products
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string														false	"merchant id"
//	@param			id				path		string														true	"product id"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.Product,meta_data=interface{}}	"Product detail"
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse											"bad request"
//	@Router			/merchants/{merchant_id}/products/{id} [get]
//	@Router			/system/products/{id} [get]
//	@security		BearerAuth
func (p *product) GetProductByID(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	result, err := p.productModule.GetProductByID(ctx, c.Param("id"), c.Param("merchant_id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, nil)
}

// GetProductPricesList
//
//	@Summary		Get List of prices
//	@Description	Retrieve a list of prices.
//	@Tags			pricing
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string															true	"merchant id"
//	@param			id				path		string															true	"product id"
//	@param			filter_param	query		doc.PgnFltQueryParams											false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.Price,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400,401,500		{object}	doc.ErrorResponse												"bad request"
//	@Router			/products/{id}/prices [get]
//	@Router			/merchants/{merchant_id}/products/{id}/prices [get]
//	@security		BearerAuth
func (p *product) GetProductPricesList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind price filter param data")
		p.log.Error(ctx, "unable to bind price filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID := ""

	if domain, ok := ctx.Value("x-domain").(string); ok {
		switch domain {
		case string(constant.Merchant):
			mID, ok = ctx.Value("x-tenant").(string)
			if !ok {
				err = errors.ErrInvalidUserInput.New(
					"invalid merchant id, it should be type of string")
				_ = c.Error(err)

				return
			}
		case string(constant.User):
			merchant, ok := ctx.Value("x-merchant").(dto.Merchant)
			if !ok {
				err = errors.ErrInvalidUserInput.New("invalid merchant id, it should be type of dto.Merchant")
				_ = c.Error(err)

				return
			}

			mID = merchant.ID.String()
		}
	}

	if mID != "" {
		if param.Filter != "" {
			param.Filter = pagewave.AddFilter(param.Filter, "merchant_id", "=", `"`+mID+`"`)
		} else {
			param.Filter = pagewave.CreateFilter("merchant_id", "=", mID)
		}
	}

	// ToDo: refactor the module to accept the param
	data, metadata, err := p.productModule.GetProductPricesList(ctx, param, c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// UpdateProduct
//
//	@Summary		Update Product
//	@Description	Update an existing product with the provided parameters.
//	@Tags			products
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string				true	"merchant id"
//	@param			id				path		string				true	"product id"
//	@param			product			body		dto.UpdateProduct	true	"product detail"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.Product,meta_data=interface{}}
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/products/{id} [patch]
//	@security		BearerAuth
func (p *product) UpdateProduct(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	product := dto.UpdateProduct{}

	err := c.ShouldBind(&product)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind product data")
		p.log.Error(ctx, "unable to bind product data", zap.Error(err))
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

// DeleteProduct
//
//	@Summary		Delete Product
//	@Description	Delete existing product .
//	@Tags			products
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	true	"merchant id"
//	@param			id			path		string	true	"product detail"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.Product,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/products/{id} [delete]
//	@security		BearerAuth
func (p *product) DeleteProduct(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	result, err := p.productModule.DeleteProduct(ctx, c.Param("merchant_id"), c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, nil)
}
