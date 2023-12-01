package paymentintent

import (
	"context"
	"io"
	"net/http"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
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

// ConfirmPaymentIntent
//
//	@Summary		Confirm payment
//	@Description	Confirm payment Request
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			payment_confirmation	body		dto.ConfirmPaymentIntent	true	"Payment Confirmation Details"
//
//	@param			id						path		string						false	"payment intent id"
//	@Success		200						{object}	doc.SuccessResponse{data=interface{},meta_data=interface{}}
//	@Failure		400,401,500,404			{object}	doc.ErrorResponse	"bad request"
//	@Router			/payment-intents/{id}/confirm [post]
func (p *paymentintent) ConfirmPaymentIntent(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var confirmPayment dto.ConfirmPaymentIntent

	err := c.ShouldBindJSON(&confirmPayment)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.logger.Info(c, "unable to bind payment intent", zap.Error(err))

		_ = c.Error(er)
		return
	}
	paymentConfirmation, err := p.module.ConfirmPaymentIntent(ctx, c.Param("id"), confirmPayment)
	if err != nil {

		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, paymentConfirmation, nil)
}

// GetPaymentIntentDetailByID
//
//	@Summary		get payment intent detail
//	@Description	get payment intent Detail information by ID
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			id				path		string																true	"Payment Intent id"
//	@param			merchant_id		path		string																true	"merchant id"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.PaymentIntent,meta_data=interface{}}	"Payment Intent Details"
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse													"bad request"
//	@Router			/merchants/{merchant_id}/payment-intents/{id} [get]
//	@security		BearerAuth
func (p *paymentintent) GetPaymentIntentDetailByID(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()
	mID := ""
	if domain, ok := ctx.Value("x-domain").(string); ok {
		switch domain {
		case string(constant.Merchant):
			mID, ok = ctx.Value("x-tenant").(string)
			if !ok {
				err := errors.ErrInvalidUserInput.New(
					"invalid merchant id, it could be type of string")
				_ = c.Error(err)
				return
			}
		}
	}
	payment, err := p.module.GetPaymentIntentDetailByID(ctx, c.Param("id"), mID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, payment, nil)
}

// TelebirrWebPaymentNotification
//
//	@Summary		Telebirr Web Payment Notification
//	@Description	Telebirr Web Payment Notification
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			payment_intent_id	path		string																		true	"payment intent id"							//nolint:lll
//	@param			payload				body		[]byte																		true	"telebirr web payment notification payload"	//nolint:lll
//	@Success		200					{object}	doc.SuccessResponse{data=telebirr.CallBackResponse,meta_data=interface{}}	//nolint:lll
//	@Failure		400,401,500,404		{object}	doc.ErrorResponse
//	@Router			/telebirr/web/CallBack/:payment_intent_id [post]
func (p *paymentintent) TelebirrWebPaymentNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()
	outTradeNo := c.Param("payment_intent_id")
	data, err := io.ReadAll(c.Request.Body)
	if err != nil {
		p.logger.Error(ctx, "error reading telebirr reqest body", zap.Error(err))
		c.JSON(http.StatusOK, telebirr.CallBackResponse{Code: "500", Msg: "error reading request body"})
		return
	}
	err = p.module.TeleBirrWebNotification(ctx, outTradeNo, data)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, telebirr.CallBackResponse{Code: "0", Msg: "success"})
}

// GetPaymentList
//
//	@Summary		Get List of payments
//	@Description	Retrieve a list of payments.
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string																	true	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams													false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.PaymentIntent,meta_data=doc.MetaData}	//nolint:lll
//	@Failure		400,401,500		{object}	doc.ErrorResponse														"bad request"
//	@Router			/merchants/{merchant_id}/payment-intents  [get]
//	@security		BearerAuth
func (p *paymentintent) GetPaymentList(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()
	param := pagewave.PgnFltQueryParams{}
	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind price filter param data")
		p.logger.Info(c, "unable to bind price filter param data", zap.Error(err))
		_ = c.Error(er)
		return
	}
	data, metadata, err := p.module.GetPaymentList(ctx, param,
		c.Param("merchant_id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// ValidateCustomer
//
//	@Summary		Validate customer consent
//	@Description	Validate customer consent
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			validate_customer_consent	body	dto.ValidateCustomerConsent	true	"Customer Consent Details"
//	@param			id							path	string						false	"payment intent id"
//	@Success		200
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse
//	@Router			/payment-intents/{id}/validate-customer [post]
func (p *paymentintent) ValidateCustomer(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var customerConsent dto.ValidateCustomerConsent

	err := c.ShouldBindJSON(&customerConsent)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.logger.Info(c, "unable to bind payment intent", zap.Error(err))

		_ = c.Error(er)
		return
	}

	err = p.module.ValidateCustomer(ctx, c.Param("id"), customerConsent)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}
