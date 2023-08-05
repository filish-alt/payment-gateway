package webpayment

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/bankIntegration/enatBank"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/logger"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type webPayment struct {
	log              logger.Logger
	contextTimeout   time.Duration
	webPaymentModule module.WebPayment
}

func InitWebPayment(log logger.Logger, contextTimeout time.Duration, webPaymentModule module.WebPayment) rest.WebPayment {
	return &webPayment{
		log:              log,
		contextTimeout:   contextTimeout,
		webPaymentModule: webPaymentModule,
	}
}
func (w webPayment) EnatBankWebPaymentNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), w.contextTimeout)
	defer cancel()
	enatResponse := &enatbank.EnatBankPayConfirmation{}
	err := c.ShouldBindJSON(enatResponse)
	if err != nil {
		err := dto.ErrBadRequest.Wrap(err, "EnatBankWebPaymentNotification Invalid Binding Error")
		w.log.Info(ctx, "error reading enat bank request body", zap.Error(err))
		_ = c.Error(err)
		return
	}
	err = w.webPaymentModule.EnatBankWebPaymentConfirmation(ctx, *enatResponse)
	if err != nil {
		_ = c.Error(err)
		return
	}
	// TODO: send the confirmation response data
	response.SendSuccessResponse(c, http.StatusCreated, nil, nil)
}
