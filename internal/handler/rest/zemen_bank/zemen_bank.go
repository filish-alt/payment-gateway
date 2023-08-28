package zemenbank

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	zemenbankDto "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type zemenbank struct {
	contextTimeout time.Duration
	mpesaModule    module.ZemenBank
	log            logit.Logger
}

func Init(mpesaModule module.ZemenBank, log logit.Logger, timeout time.Duration) rest.ZemenBank {
	return &zemenbank{
		contextTimeout: timeout,
		mpesaModule:    mpesaModule,
		log:            log,
	}
}

func (z *zemenbank) Query(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), z.contextTimeout)
	defer cancel()
	payment, err := z.mpesaModule.Query(ctx, c.Param("bill_ref_id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusCreated, payment, nil)
}
func (z *zemenbank) Confirm(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), z.contextTimeout)
	defer cancel()

	payment := zemenbankDto.PaymentConfirmation{}
	err := c.ShouldBind(&payment)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid payment confirmation body")
		z.log.Info(ctx, "invalid payment confirmation body", zap.Error(err))
		_ = c.Error(err)
		return
	}

	pay, err := z.mpesaModule.Confirm(ctx, c.Param("bill_ref_id"), payment)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusCreated, pay, nil)
}
