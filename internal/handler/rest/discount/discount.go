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

func (d *discount) CreateDiscount(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), d.contextTimeout)
	defer cancel()
	req := dto.CreateDiscountnewParams{}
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
