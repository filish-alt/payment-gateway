package wallet

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/platform/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CreateQRCode
//
//	@Summary		Create QR Code
//	@Description	Generate a new QR code for payments
//	@Tags			qr-codes
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string				true	"Merchant ID"
//	@param			id			path		string				false	"wallet ID (optional, use merchant's main wallet if not provided)"
//	@param			request		body		dto.CreateQrCode	true	"QR Code creation request"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.QrCode,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"Invalid input | Server error"
//	@Router			/internal/qr-codes [post]
//	@Router			/merchants/{merchant_id}/qr-codes [post]
//	@security		BearerAuth
func (w *wallet) CreateQRCode(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, w.contextTimeout)
	defer cancel()

	req := dto.CreateQrCode{}
	if err := c.ShouldBindJSON(&req); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")

		w.logger.Error(ctx, "error binding request")
		_ = c.Error(er)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, w.contextTimeout)
	if err != nil {
		w.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	qr, err := w.module.GenerateQrCode(ctx, req, mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, qr, nil)
}

// ProcessQRCode
//
//	@Summary		Process QR Code
//	@Description	Redirect to payment page for QR code
//	@Tags			qr-codes
//	@Accept			json
//	@Produce		json
//	@param			qr_data		path		string				true	"QR Code data"
//	@Success		302			{string}	string				"Redirect URL"
//	@Failure		400,404,500	{object}	doc.ErrorResponse	"Invalid QR code | Not found | Server error"
//	@Router			/checkout/qr-codes/{qr_data}/process [post]
func (w *wallet) ProcessQRCode(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, w.contextTimeout)
	defer cancel()

	redirectURL, err := w.module.ProcessQrCode(ctx, c.Param("qr_data"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.Redirect(302, redirectURL)
}

// GetQRCodeDetail
//
//	@Summary		Get QR Code Details
//	@Description	Retrieve details of a QR code
//	@Tags			qr-codes
//	@Accept			json
//	@Produce		json
//	@param			qr_data		query		string	true	"QR Code qr_data"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.QrCode,meta_data=interface{}}
//	@Failure		400,404,500	{object}	doc.ErrorResponse	"Invalid qr_data | Not found | Server error"
//	@Router			/checkout/qr-codes/{qr_data} [get]
func (w *wallet) GetQRCodeDetail(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, w.contextTimeout)
	defer cancel()

	qr, err := w.module.GetQRCodeDetail(ctx, c.Param("qr_data"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, qr, nil)
}

// UpdateQRCode
//
//	@Summary		Update QR Code
//	@Description	Update an existing QR code's properties
//	@Tags			qr-codes
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string				true	"Merchant ID"
//	@param			id				path		string				true	"QR Code ID"
//	@param			request			body		dto.UpdateQrCode	true	"QR Code update request"
//	@Success		200				{object}	doc.SuccessResponse{data=dto.QrCode,meta_data=interface{}}
//	@Failure		400,401,404,500	{object}	doc.ErrorResponse	"Invalid input | Unauthorized | Not found | Server error"
//	@Router			/merchants/{merchant_id}/qr-codes/{id} [put]
//	@Router			/internal/qr-codes/{id} [put]
//	@security		BearerAuth
func (w *wallet) UpdateQRCode(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, w.contextTimeout)
	defer cancel()

	req := dto.UpdateQrCode{}
	if err := c.ShouldBindJSON(&req); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")

		w.logger.Error(ctx, "error binding request")
		_ = c.Error(er)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, w.contextTimeout)
	if err != nil {
		w.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	qr, err := w.module.UpdateQRCode(ctx, c.Param("id"), mID, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, qr, nil)
}

// QRPayment
//
//	@Summary		Process QR Payment
//	@Description	Make payment using QR code
//	@Tags			qr-codes
//	@Accept			json
//	@Produce		json
//	@param			qr_data		path		string			true	"QR Code qr_data"
//	@param			request		body		dto.QRPayment	true	"Payment request"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.PaymentIntent,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"Invalid input | Unauthorized | Server error"
//	@Router			/checkout/qr-codes/{qr_data}/pay [post]
func (w *wallet) QRPayment(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, w.contextTimeout)
	defer cancel()

	req := dto.QRPayment{}
	if err := c.ShouldBindJSON(&req); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")

		w.logger.Error(ctx, "error binding request")
		_ = c.Error(er)

		return
	}

	pay, err := w.module.QRPayment(ctx, c.Param("qr_data"), req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, pay, nil)
}

// DeleteQRCode
//
//	@Summary		Deletes qr code
//	@Description	Delete the wallet's qr code.
//	@Tags			qr-codes
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	true	"merchant id"
//	@param			id			path		string	true	"qr code id"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.QrCode,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/qr-codes/{id} [delete]
//	@Router			/internal/qr-codes/{id} [delete]
//	@security		BearerAuth
func (w *wallet) DeleteQRCode(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), w.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, w.contextTimeout)
	if err != nil {
		w.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	result, err := w.module.DeleteQRCode(ctx, mID, c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, nil)
}

// ValidateDiscountRedemption
//
//	@Summary		validate Discount redemption
//	@Description	this is used to validate discount redemption for qr code.
//	@Tags			qr-codes
//	@Accept			json
//	@Produce		json
//	@param			qr_data		path		string							true	"qr data"
//	@param			req			body		dto.ValidateDiscountRedemption	true	"wallet detail"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.Discount,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/checkout/qr-codes/{qr_data}/discounts/validate [post]
//	@security		BearerAuth
func (w *wallet) ValidateDiscountRedemption(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, w.contextTimeout)
	defer cancel()

	wallet := dto.ValidateDiscountRedemption{}

	if err := c.ShouldBindJSON(&wallet); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")

		w.logger.Error(ctx, "error binding request")
		_ = c.Error(er)

		return
	}

	data, err := w.module.ValidateDiscountRedemption(ctx, c.Param("qr_data"), wallet)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}
