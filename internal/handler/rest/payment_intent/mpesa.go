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

func (m *paymentintent) MpesaValidate(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	var payment dto.ValidationTransaction
	err := c.ShouldBind(&payment)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment input")
		m.logger.Info(ctx, "unable to bind payment data", zap.Error(err))
		_ = c.Error(err)
		return
	}

	if err := m.module.Validate(ctx, payment); err != nil {
		err, ok := err.(*dto.ValidationCallback)
		if !ok {
			err = &dto.ValidationCallback{
				ResultCode: "1",
				ResultDesc: "Rejected",
			}
		}

		c.JSON(http.StatusOK, *err)
		return
	}

	c.JSON(http.StatusOK, dto.ValidationCallback{
		ResultCode: "0",
		ResultDesc: "Accepted",
	})
}

func (m *paymentintent) MpesaConfirm(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	var payment dto.ValidationTransaction
	err := c.ShouldBind(&payment)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment confirmation")
		m.logger.Info(ctx, "unable to bind payment data", zap.Error(err))
		_ = c.Error(err)
		return
	}

	// TODO: to be implemented
	// if err := m.mpesaModule.Confirm(ctx, payment); err != nil {
	// 	c.JSON(http.StatusOK, dto.ValidationCallback{
	// 		ResultCode: "1",
	// 		ResultDesc: "Rejected",
	// 	})
	// 	return
	// }

	c.JSON(http.StatusOK, dto.ValidationCallback{
		ResultCode: "0",
		ResultDesc: "Accepted",
	})
}
func (m *paymentintent) MpesaCallback(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	payment := dto.Envelope{}
	err := c.ShouldBind(&payment)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment callback")
		m.logger.Info(ctx, "unable to bind payment callback", zap.Error(err))
		_ = c.Error(err)
		return
	}
	// TODO: to be implemented
	// if err := m.module.MpesaCallback(ctx, payment); err != nil {
	// 	_ = c.Error(err)
	// 	return
	// }

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}
