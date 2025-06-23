package paymentintent

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func (p *paymentIntent) MpesaValidate(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var payment dto.ValidationTransaction

	err := c.ShouldBind(&payment)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment input")
		p.logger.Error(ctx, "unable to bind payment data", zap.Error(err))
		_ = c.Error(err)

		return
	}

	if err := p.module.Validate(ctx, payment); err != nil {
		err, ok := err.(*dto.ValidationCallbackError)
		if !ok {
			err = &dto.ValidationCallbackError{
				ResultCode: "1",
				ResultDesc: "Rejected",
			}
		}

		c.JSON(http.StatusOK, *err)

		return
	}

	c.JSON(http.StatusOK, dto.ValidationCallbackError{
		ResultCode: "0",
		ResultDesc: "Accepted",
	})
}

func (p *paymentIntent) MpesaConfirm(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var payment dto.ValidationTransaction

	err := c.ShouldBind(&payment)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment confirmation")
		p.logger.Error(ctx, "unable to bind payment data", zap.Error(err))
		_ = c.Error(err)

		return
	}

	// TODO: to be implemented
	// if err := m.mpesaModule.Confirm(ctx, payment); err != nil {
	// 	c.JSON(http.StatusOK, dto.ValidationCallbackError{
	// 		ResultCode: "1",
	// 		ResultDesc: "Rejected",
	// 	})
	// 	return
	// }

	c.JSON(http.StatusOK, dto.ValidationCallbackError{
		ResultCode: "0",
		ResultDesc: "Accepted",
	})
}
func (p *paymentIntent) MpesaCallback(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	payment := dto.Envelope{}

	err := c.ShouldBind(&payment)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment callback")
		p.logger.Error(ctx, "unable to bind payment callback", zap.Error(err))
		_ = c.Error(err)

		return
	}

	if err := p.module.MpesaCallback(ctx, payment, c.Param("payment_id")); err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}
