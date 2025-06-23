package biller

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/cbemobile"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

type biller struct {
	logger         logit.Logger
	module         module.Biller
	mmodule        module.Merchant
	contextTimeout time.Duration
}

func NewBiller(logger logit.Logger,
	module module.Biller,
	mmodule module.Merchant,
	contextTimeout time.Duration) rest.Biller {
	return &biller{
		logger:         logger,
		module:         module,
		mmodule:        mmodule,
		contextTimeout: contextTimeout,
	}
}

// GenerateBillerToken
//
//	@Summary		Generate Biller token
//	@Description	Generate a new biller token for specified module
//	@Tags			biller
//	@Accept			json
//	@Produce		json
//	@param			token_request_body	body		cbemobile.TokenRequest	true	"token request details"
//	@Success		201					{object}	doc.SuccessResponse{data=cbemobile.TokenResponse,meta_data=interface{}}
//	@Failure		400,401,500			{object}	doc.ErrorResponse	"bad request"
//	@Router			/cbemobile/token [post]
//	@security		BearerAuth
func (m *biller) GenerateBillerToken(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	reqToken := cbemobile.TokenRequest{}
	if err := c.ShouldBind(&reqToken); err != nil {
		err := errors.ErrBadRequest.Wrap(err, "error binding request")

		m.logger.Error(ctx, "error binding request")
		response.CBETokenErrorResponse(c, err)

		return
	}

	data, err := m.module.GenerateBillerToken(ctx, reqToken)
	if err != nil {
		response.CBETokenErrorResponse(c, err)
		return
	}

	response.SendCBEMobileSuccessResponse(c, http.StatusOK, data)
}

// CBEMobileQuery
//
//	@Summary		Generate Biller query
//	@Description	Generate a new biller query for specified module
//	@Tags			biller
//	@Accept			json
//	@Produce		json
//	@param			query_request_body	body		cbemobile.CBEMobileQueryRequest	true	"query request details"
//	@Success		201					{object}	doc.SuccessResponse{data=cbemobile.CBEMobileQueryResponse,meta_data=interface{}}
//	@Failure		400,401,500			{object}	doc.ErrorResponse	"bad request"
//	@Router			/cbemobile/query [post]
//	@security		BearerAuth
func (m *biller) CBEMobileQuery(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	reqQuery := cbemobile.CBEMobileQueryRequest{}
	if err := c.ShouldBindJSON(&reqQuery); err != nil {
		err := errors.ErrBadRequest.Wrap(err, "error binding request")

		m.logger.Error(ctx, "error binding request")
		response.CBEMobileErrorResponse(c, err)

		return
	}

	data, err := m.module.CBEMobileQuery(ctx, reqQuery)
	if err != nil {
		response.CBEMobileErrorResponse(c, err)
		return
	}

	response.SendCBEMobileSuccessResponse(c, http.StatusOK, data)
}

// GenerateBillerToken
//
//	@Summary		Generate Biller payment
//	@Description	Generate a new biller payment for specified module
//	@Tags			biller
//	@Accept			json
//	@Produce		json
//	@param			payment_request_body	body		cbemobile.CBEMobilePaymentRequest	true	"payment request details"
//	@Success		201						{object}	doc.SuccessResponse{data=cbemobile.CBEMobilePaymentResponse,meta_data=interface{}}
//	@Failure		400,401,500				{object}	doc.ErrorResponse	"bad request"
//	@Router			/cbemobile/payment [post]
//	@security		BearerAuth
func (m *biller) CBEMobilePayment(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	reqPayment := cbemobile.CBEMobilePaymentRequest{}
	if err := c.ShouldBindJSON(&reqPayment); err != nil {
		err := errors.ErrBadRequest.Wrap(err, "error binding request")

		m.logger.Error(ctx, "error binding request")
		response.CBEMobileErrorResponse(c, err)

		return
	}

	data, err := m.module.CBEMobilePayment(ctx, reqPayment)
	if err != nil {
		response.CBEMobileErrorResponse(c, err)
		return
	}

	response.SendCBEMobileSuccessResponse(c, http.StatusOK, data)
}
