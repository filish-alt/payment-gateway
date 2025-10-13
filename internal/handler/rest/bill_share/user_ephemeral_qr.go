package bill_share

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

// UserEphemeralQRHandler handles HTTP requests for user ephemeral QR codes
type UserEphemeralQRHandler struct {
	contextTimeout     time.Duration
	userEphemeralQRSvc module.UserEphemeralQR
	logger             logit.Logger
}

// NewUserEphemeralQRHandler creates a new user ephemeral QR handler
func NewUserEphemeralQRHandler(
	userEphemeralQRSvc module.UserEphemeralQR,
	logger logit.Logger,
	timeout time.Duration,
) rest.UserEphemeralQR {
	return &UserEphemeralQRHandler{
		contextTimeout:     timeout,
		userEphemeralQRSvc: userEphemeralQRSvc,
		logger:             logger,
	}
}

// GenerateUserEphemeralQR
//
//	@Summary		Generate User Ephemeral QR Code
//	@Description	Generate a temporary QR code for P2P payments (user receiving money)
//	@Tags			user-ephemeral-qr
//	@Accept			json
//	@Produce		json
//	@param			request		body		dto.UserEphemeralQRRequest	true	"User Ephemeral QR creation request"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.UserEphemeralQRCode,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"Invalid input | Server error"
//	@Router			/ephemeral-qr [post]
//	@security		BearerAuth
func (h *UserEphemeralQRHandler) GenerateUserEphemeralQR(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.contextTimeout)
	defer cancel()

	req := dto.UserEphemeralQRRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		h.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	// Get authenticated user from context
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		er := errors.ErrAuthError.New("user not authenticated")

		h.logger.Error(ctx, "user not authenticated")
		_ = c.Error(er)

		return
	}

	userEphemeralQR, err := h.userEphemeralQRSvc.GenerateUserEphemeralQR(ctx, user, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, userEphemeralQR, nil)
}

// ScanUserEphemeralQR
//
//	@Summary		Scan User Ephemeral QR Code
//	@Description	Get user ephemeral QR code details for P2P payment
//	@Tags			user-ephemeral-qr
//	@Accept			json
//	@Produce		json
//	@param			qr_id		path		string	true	"QR Code ID"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.UserEphemeralQRScanResponse,meta_data=interface{}}
//	@Failure		400,404,500	{object}	doc.ErrorResponse	"Invalid QR code | Not found | Server error"
//	@Router			/ephemeral-qr/{qr_id} [get]
//	@security		BearerAuth
func (h *UserEphemeralQRHandler) ScanUserEphemeralQR(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.contextTimeout)
	defer cancel()

	qrID := c.Param("qr_id")
	if qrID == "" {
		er := errors.ErrBadRequest.New("QR ID parameter is required")

		h.logger.Error(ctx, "missing QR ID parameter")
		_ = c.Error(er)

		return
	}

	scanResponse, err := h.userEphemeralQRSvc.ScanUserEphemeralQR(ctx, qrID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, scanResponse, nil)
}

// ProcessUserEphemeralQRPayment
//
//	@Summary		Process User Ephemeral QR Payment
//	@Description	Make P2P payment using user ephemeral QR code
//	@Tags			user-ephemeral-qr
//	@Accept			json
//	@Produce		json
//	@param			request		body		dto.UserEphemeralQRPaymentRequest	true	"P2P Payment request"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.PaymentIntent,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"Invalid input | Server error"
//	@Router			/ephemeral-qr/pay [post]
//	@security		BearerAuth
func (h *UserEphemeralQRHandler) ProcessUserEphemeralQRPayment(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), h.contextTimeout)
	defer cancel()

	req := dto.UserEphemeralQRPaymentRequest{}
	if err := c.ShouldBindJSON(&req); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		h.logger.Error(ctx, "error binding payment request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	paymentIntent, err := h.userEphemeralQRSvc.ProcessUserEphemeralQRPayment(ctx, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, paymentIntent, nil)
}
