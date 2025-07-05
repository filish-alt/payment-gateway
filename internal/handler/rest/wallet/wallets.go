package wallet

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
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type wallet struct {
	logger         logit.Logger
	module         module.Wallet
	contextTimeout time.Duration
}

func NewWallet(logger logit.Logger,
	module module.Wallet, contextTimeout time.Duration) rest.Wallet {
	return &wallet{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

// CreateGigWallet
//
//	@Summary		Create Gig Wallet
//	@Description	Create a new gig wallet.
//	@Tags			wallets
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string					true	"merchant id"
//	@param			wallet		body		dto.CreateWalletsParams	true	"wallet detail"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.Wallet,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/gig-wallets [post]
//	@Router			/internal/gig-wallets [post]
//	@security		BearerAuth
func (w *wallet) CreateGigWallet(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, w.contextTimeout)
	defer cancel()

	wallet := dto.CreateWalletsParams{}

	if err := c.ShouldBindJSON(&wallet); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")

		w.logger.Error(ctx, "error binding request")
		_ = c.Error(er)

		return
	}

	data, err := w.module.CreateGigWallet(ctx, c.Param("merchant_id"), wallet)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}

// GetWallet
//
//	@Summary		Get Wallet
//	@Description	Retrieve a wallet.
//	@Tags			wallets
//	@Accept			json
//	@Produce		json
//	@param			id			path		string	true	"wallet id"
//	@param			merchant_id	path		string	true	"wallet id"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.Wallet,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/wallets/{id} [get]
//	@Router			/system/merchants/{merchant_id}/wallets/{id} [get]
//	@Router			/checkout/wallets/{id} [get]
//	@Router			/internal/wallets/{id} [get]
//	@security		BearerAuth
func (w *wallet) GetWallet(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, w.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, w.contextTimeout)
	if err != nil {
		w.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, err := w.module.GetWallet(ctx, c.Param("id"), mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// GetMerchantWallets
//
//	@Summary		Get Merchant Wallets
//	@Description	Retrieve all wallets of a merchant.
//	@Tags			wallets
//	@Accept			json
//	@Produce		json
//	@param			merchant_id		path		string					true	"merchant id"
//	@param			filter_param	query		doc.PgnFltQueryParams	false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.Wallet,meta_data=doc.MetaData}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/wallets [get]
//	@Router			/system/merchants/{merchant_id}/wallets [get]
//	@Router			/internal/wallets [get]
//	@security		BearerAuth
func (w *wallet) GetMerchantWallets(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, w.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		w.logger.Error(ctx, "unable to bind filter param data", zap.Error(err))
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

	data, metadata, err := w.module.GetMerchantWallets(ctx, param, mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// UpdateWallet
//
//	@Summary		Update Wallet
//	@Description	Update the wallets detail.
//	@Tags			wallets
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string				true	"merchant id"
//	@param			id			path		string				true	"wallet id"
//	@param			wallet		body		dto.UpdateWallet	true	"wallet detail"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.Wallet,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/wallets/{id} [patch]
//	@security		BearerAuth
func (w *wallet) UpdateWallet(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, w.contextTimeout)
	defer cancel()

	wallet := dto.UpdateWallet{}

	if err := c.ShouldBindJSON(&wallet); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")

		w.logger.Error(ctx, "error binding request")
		_ = c.Error(er)

		return
	}

	data, err := w.module.UpdateWallet(ctx, c.Param("id"), c.Param("merchant_id"), wallet)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// DeleteMerchantWallets
//
//	@Summary		Deletes Wallet
//	@Description	Delete the merchant wallet.
//	@Tags			wallets
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	true	"merchant id"
//	@param			id			path		string	true	"wallet id"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.Wallet,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/wallets/{id} [delete]
//	@Router			/internal/wallets/{id} [delete]
//	@security		BearerAuth
func (w *wallet) DeleteMerchantWallets(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), w.contextTimeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, w.contextTimeout)
	if err != nil {
		w.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	result, err := w.module.DeleteWallet(ctx, mID, c.Param("id"))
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
//	@Tags			wallets
//	@Accept			json
//	@Produce		json
//	@param			qr_data		path		string	true	"qr data"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.ValidateDiscountRedemption,meta_data=interface{}}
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

// TransferBalance
//
//	@Summary		Transfer Balance
//	@Description	Transfer balance between merchant wallets.
//	@Tags			wallets
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string						false	"merchant id"
//	@param			transfer	body		dto.CreateWalletTransfer	true	"wallet transfer details"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.WalletTransfer,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/wallets/transfer [post]
//	@Router			/internal/wallets/transfer [post]
//	@security		BearerAuth
func (w *wallet) TransferBalance(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, w.contextTimeout)
	defer cancel()

	transferRequest := dto.CreateWalletTransfer{}

	if err := c.ShouldBindJSON(&transferRequest); err != nil {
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

	data, err := w.module.TransferBalance(ctx, mID, transferRequest)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}
