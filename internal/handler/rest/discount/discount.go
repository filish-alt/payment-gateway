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
//	@Router			/merchants/{merchant_id}/discounts [post]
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

// CreateMerchant
//
//	@Summary		validate Discount
//	@Description	validate Discount with the discount code.
//	@Tags			validate
//	@Accept			json
//	@Produce		json
//	@param			discount	body		dto.ValidateDiscountByCodeParams	true	"discount detail"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.DiscountedSubscriptionPaymentDetail,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/discounts/validate [post]
func (d *discount) ValidateDiscount(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), d.contextTimeout)
	defer cancel()
	req := dto.ValidateDiscountByCodeParams{}
	if err := c.ShouldBindJSON(&req); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input to Validate discount")
		d.logger.Info(c,
			"invalid input to Validate discount", zap.Error(err))

		_ = c.Error(err)
		return
	}
	discount, err := d.discountModule.ValidateDiscount(ctx, req)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, discount, nil)
}
