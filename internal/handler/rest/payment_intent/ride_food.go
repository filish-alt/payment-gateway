package paymentintent

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/handler/middleware"

	"github.com/gin-gonic/gin"
	mp "dev.azure.com/2f-capital/testproject/merchantportalclient.git"
	"go.uber.org/zap"
)

func (p *paymentIntent) CallBack(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, p.contextTimeout)
	defer cancel()

	productRequestPayment := mp.ProductPaymentRequest{}

	err := c.ShouldBind(&productRequestPayment)
	if err != nil {
		p.logger.Info(ctx, "unable to bind call back data", zap.Error(err))
		er := middleware.CastErrorResponse(errors.ErrInvalidUserInput.Wrap(err, "invalid call back body"))
		c.JSON(er.Code, mp.ProductPaymentResponse{
			StatusCode:        uint(er.Code), //nolint:gosec
			StatusDescription: er.Message,
		})

		return
	}

	if err = p.module.CallBack(ctx, productRequestPayment); err != nil {
		er := middleware.CastErrorResponse(err)
		c.JSON(er.Code, mp.ProductPaymentResponse{
			StatusCode:        uint(er.Code), //nolint:gosec
			StatusDescription: er.Message,
			ProductPaymentID:  productRequestPayment.PaymentIntent.ProductPaymentID,
		})

		return
	}

	c.JSON(http.StatusOK, mp.ProductPaymentResponse{
		StatusCode:        0,
		StatusDescription: "success",
		ProductPaymentID:  productRequestPayment.PaymentIntent.ProductPaymentID,
	})
}
