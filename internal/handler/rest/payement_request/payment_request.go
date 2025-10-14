package paymentrequest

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
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type paymentRequestHandler struct {
	logger         logit.Logger
	module         module.PaymentRequest
	contextTimeout time.Duration
}

func Init(logger logit.Logger,
	module module.PaymentRequest, contextTimeout time.Duration) rest.PaymentRequest {
	return &paymentRequestHandler{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

// CreatePaymentRequest
//
//	@Summary		Create Payment Request
//	@Description	Create a new payment request to request payment from another user
//	@Tags			payment-request
//	@Accept			json
//	@Produce		json
//	@param			request		body		dto.CreatePaymentRequest	true	"payment request details"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.PaymentRequest,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/payment-requests [post]
//	@security		BearerAuth
func (p *paymentRequestHandler) CreatePaymentRequest(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	request := dto.CreatePaymentRequest{}
	if err := c.ShouldBindJSON(&request); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		p.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := p.module.CreatePaymentRequest(ctx, request)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}

// GetPaymentRequest
//
//	@Summary		Get Payment Request
//	@Description	Retrieve a payment request by ID
//	@Tags			payment-request
//	@Accept			json
//	@Produce		json
//	@param			id			path		string	true	"payment request ID"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.PaymentRequest,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/payment-requests/{id} [get]
//	@security		BearerAuth
func (p *paymentRequestHandler) GetPaymentRequest(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	requestID := c.Param("id")

	data, err := p.module.GetPaymentRequest(ctx, requestID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// AcceptPaymentRequest
//
//	@Summary		Accept Payment Request
//	@Description	Accept a payment request and create a payment intent
//	@Tags			payment-request
//	@Accept			json
//	@Produce		json
//	@param			id			path		string						true	"payment request ID"
//	@param			accept		body		dto.AcceptPaymentRequest	true	"accept payment request details"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.PaymentIntent,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/payment-requests/{id}/accept [post]
//	@security		BearerAuth
func (p *paymentRequestHandler) AcceptPaymentRequest(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	requestID := c.Param("id")

	acceptReq := dto.AcceptPaymentRequest{}
	if err := c.ShouldBindJSON(&acceptReq); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		p.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := p.module.AcceptPaymentRequest(ctx, requestID, acceptReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// DeclinePaymentRequest
//
//	@Summary		Decline Payment Request
//	@Description	Decline a payment request (by payer)
//	@Tags			payment-request
//	@Accept			json
//	@Produce		json
//	@param			id			path		string						true	"payment request ID"
//	@param			decline		body		dto.DeclinePaymentRequest	true	"decline details"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.PaymentRequest,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/payment-requests/{id}/decline [post]
//	@security		BearerAuth
func (p *paymentRequestHandler) DeclinePaymentRequest(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	requestID := c.Param("id")

	declineReq := dto.DeclinePaymentRequest{}
	if err := c.ShouldBindJSON(&declineReq); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		p.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := p.module.DeclinePaymentRequest(ctx, requestID, declineReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// CancelPaymentRequest
//
//	@Summary		Cancel Payment Request
//	@Description	Cancel a payment request (by requester)
//	@Tags			payment-request
//	@Accept			json
//	@Produce		json
//	@param			id			path		string						true	"payment request ID"
//	@param			cancel		body		dto.CancelPaymentRequest	true	"cancel details"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.PaymentRequest,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/payment-requests/{id}/cancel [post]
//	@security		BearerAuth
func (p *paymentRequestHandler) CancelPaymentRequest(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	requestID := c.Param("id")

	cancelReq := dto.CancelPaymentRequest{}
	if err := c.ShouldBindJSON(&cancelReq); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		p.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := p.module.CancelPaymentRequest(ctx, requestID, cancelReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// ListPaymentRequests
//
//	@Summary		List Payment Requests
//	@Description	List all payment requests for the authenticated user (sent and received)
//	@Tags			payment-request
//	@Accept			json
//	@Produce		json
//	@param			filter		query		doc.PgnFltQueryParams	false	"filter and pagination parameters"
//	@Success		200			{object}	doc.SuccessResponse{data=[]dto.PaymentRequest,meta_data=doc.MetaData}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/payment-requests [get]
//	@security		BearerAuth
func (p *paymentRequestHandler) ListPaymentRequests(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var param pagewave.PgnFltQueryParams
	if err := c.ShouldBindQuery(&param); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding filter parameters")
		p.logger.Error(ctx, "error binding filter parameters", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, metadata, err := p.module.ListPaymentRequests(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}
