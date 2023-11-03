package paymentintent

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type paymentintent struct {
	logger         logit.Logger
	module         module.PaymentIntent
	contextTimeout time.Duration
}

func Init(logger logit.Logger,
	module module.PaymentIntent,
	contextTimeout time.Duration) rest.PaymentIntent {
	return &paymentintent{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

// InitPaymentIntent
//
//	@Summary		Initiate payment
//	@Description	Initiate a new payment intent
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			payment_intent	body		dto.InitPaymentIntent												true	"Payment Intent Details"
//	@param			merchant_id		path		string																false	"merchant id"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.PaymentIntent,meta_data=interface{}}	"Payment Intent Details"
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse													"bad request"
//	@Router			/merchants/{merchant_id}/payment-intents [post]
//	@Router			/payment-intents [post]
//	@security		BearerAuth
func (p *paymentintent) InitPaymentIntent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var paymentIntent dto.InitPaymentIntent

	err := c.ShouldBindJSON(&paymentIntent)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.logger.Info(c, "unable to bind payment intent", zap.Error(err))

		_ = c.Error(er)
		return
	}

	payment, err := p.module.InitPaymentIntent(ctx, paymentIntent)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, payment, nil)
}

func (p *paymentintent) EnatBankWebPaymentNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()
	enatResponse := &enatbank.WebPayConfirmation{}
	err := c.ShouldBindJSON(enatResponse)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "EnatBankWebPaymentNotification Invalid Binding Error")
		p.logger.Info(ctx, "error reading enat bank request body", zap.Error(err))
		_ = c.Error(err)
		return
	}

	err = p.module.EnatBankWebPaymentConfirmation(ctx, *enatResponse)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, nil, nil)
}

// Confirm Payment Intent
//
//	@Summary		Confirm payment
//	@Description	Confirm payment
//	@Tags			payment
//	@Accept			json
//	@Produce		json
//	@param			payment_intent	body		dto.ConfirmPaymentIntent	true	"Payment Intent Details"
//
//	@param			merchant_id		path		string					false	"merchant id"
//	@Success		200				{object}	dto.PaymentIntent
//	@Success		200				{object}	doc.SuccessResponse{data=dto.PaymentIntent,meta_data=interface{}}	"Payment Intent Details"
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse													"bad request"
//	@Router			/merchants/{merchant_id}/payment-intents [post]
//
//	@Router			/payment-intents [post]
//	@security		BearerAuth
func (p *paymentintent) ConfirmPaymentIntent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var paymentIntent dto.ConfirmPaymentIntent

	err := c.ShouldBindJSON(&paymentIntent)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.logger.Info(c, "unable to bind payment intent", zap.Error(err))

		_ = c.Error(er)
		return
	}
	payment, err := p.module.ConfirmPaymentIntent(ctx, c.Param("id"), paymentIntent)
	if err != nil {
		p.logger.Info(c, "unable to confirm payment", zap.Error(err))

		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, payment, nil)
}
