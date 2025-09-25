package paymentlink

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// EphemeralQRHandler handles HTTP requests for ephemeral QR codes
type EphemeralQRHandler struct {
	contextTimeout time.Duration
	ephemeralQRSvc module.EphemeralQR
	logger         logit.Logger
}

// NewEphemeralQRHandler creates a new ephemeral QR handler
func NewEphemeralQRHandler(
	ephemeralQRSvc module.EphemeralQR,
	logger logit.Logger,
	timeout time.Duration,
) rest.EphemeralQR {
	return &EphemeralQRHandler{
		contextTimeout: timeout,
		ephemeralQRSvc: ephemeralQRSvc,
		logger:         logger,
	}
}

// GenerateEphemeralQR
//
//	@Summary		Generate Ephemeral QR Code
//	@Description	Generate a temporary QR code for on-demand payments
//	@Tags			ephemeral-qr
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string							true	"Merchant ID"
//	@param			request		body		dto.CreateEphemeralQRRequest	true	"Ephemeral QR creation request"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.EphemeralQRCode,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"Invalid input | Server error"
//	@Router			/merchants/{merchant_id}/ephemeral-qr [post]
//	@security		BearerAuth
func (h *EphemeralQRHandler) GenerateEphemeralQR(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.contextTimeout)
	defer cancel()

	req := dto.CreateEphemeralQRRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		h.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	merchantID, _, err := utils.GetMerchantIDFromContext(c, h.contextTimeout)
	if err != nil {
		h.logger.Error(ctx, "unable to get merchant id from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	ephemeralQR, err := h.ephemeralQRSvc.GenerateEphemeralQR(ctx, merchantID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, ephemeralQR, nil)
}

// ScanEphemeralQR
//
//	@Summary		Scan Ephemeral QR Code
//	@Description	Get ephemeral QR code details for customer payment
//	@Tags			ephemeral-qr
//	@Accept			json
//	@Produce		json
//	@param			qr_id		path		string	true	"QR Code data"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.EphemeralQRScanResponse,meta_data=interface{}}
//	@Failure		400,404,500	{object}	doc.ErrorResponse	"Invalid QR code | Not found | Server error"
//	@Router			/checkout/ephemeral-qr/{qr_id} [get]
func (h *EphemeralQRHandler) ScanEphemeralQR(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.contextTimeout)
	defer cancel()

	qrData := c.Param("qr_id")
	if qrData == "" {
		er := errors.ErrBadRequest.New("QR data parameter is required")

		h.logger.Error(ctx, "missing QR data parameter")
		_ = c.Error(er)

		return
	}

	scanResponse, err := h.ephemeralQRSvc.ScanEphemeralQR(ctx, qrData)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, scanResponse, nil)
}

// ProcessEphemeralQRPayment
//
//	@Summary		Process Ephemeral QR Payment
//	@Description	Make payment using ephemeral QR code
//	@Tags			ephemeral-qr
//	@Accept			json
//	@Produce		json
//	@param			request		body		dto.EphemeralQRPaymentRequest	true	"Payment request"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.PaymentIntent,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"Invalid input | Server error"
//	@Router			/checkout/ephemeral-qr/pay [post]
func (h *EphemeralQRHandler) ProcessEphemeralQRPayment(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.contextTimeout)
	defer cancel()

	req := dto.EphemeralQRPaymentRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		h.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	paymentIntent, err := h.ephemeralQRSvc.ProcessEphemeralQRPayment(ctx, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, paymentIntent, nil)
}
