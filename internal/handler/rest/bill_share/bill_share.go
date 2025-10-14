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
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type billShareHandler struct {
	logger         logit.Logger
	module         module.BillShare
	contextTimeout time.Duration
}

func Init(logger logit.Logger,
	module module.BillShare, contextTimeout time.Duration) rest.BillShare {
	return &billShareHandler{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

// CreateBillShare
//
//	@Summary		Create Bill Share
//	@Description	Create a new bill share for splitting expenses among friends
//	@Tags			bill-sharing
//	@Accept			json
//	@Produce		json
//	@param			bill_share	body		dto.CreateBillShare	true	"bill share details"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.BillShare,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/bill-shares [post]
//	@security		BearerAuth
func (b *billShareHandler) CreateBillShare(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), b.contextTimeout)
	defer cancel()

	billShare := dto.CreateBillShare{}
	if err := c.ShouldBindJSON(&billShare); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		b.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := b.module.CreateBillShare(ctx, billShare)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}

// GetBillShare
//
//	@Summary		Get Bill Share
//	@Description	Retrieve a bill share by ID
//	@Tags			bill-sharing
//	@Accept			json
//	@Produce		json
//	@param			id			path		string	true	"bill share ID"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.BillShare,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/bill-shares/{id} [get]
//	@security		BearerAuth
func (b *billShareHandler) GetBillShare(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), b.contextTimeout)
	defer cancel()

	shareID := c.Param("id")

	data, err := b.module.GetBillShare(ctx, shareID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// UpdateBillShare
//
//	@Summary		Update Bill Share
//	@Description	Update a bill share (only by the payer)
//	@Tags			bill-sharing
//	@Accept			json
//	@Produce		json
//	@param			id			path		string				true	"bill share ID"
//	@param			bill_share	body		dto.UpdateBillShare	true	"updated bill share details"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.BillShare,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/bill-shares/{id} [patch]
//	@security		BearerAuth
func (b *billShareHandler) UpdateBillShare(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), b.contextTimeout)
	defer cancel()

	// Get user data from context
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("unable to get user from context")
		b.logger.Error(ctx, "unable to get user from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	shareID := c.Param("id")
	updateReq := dto.UpdateBillShare{}

	if err := c.ShouldBindJSON(&updateReq); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		b.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := b.module.UpdateBillShare(ctx, shareID, user.SsoID, updateReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// DeleteBillShare
//
//	@Summary		Delete Bill Share
//	@Description	Delete a bill share (only by the payer)
//	@Tags			bill-sharing
//	@Accept			json
//	@Produce		json
//	@param			id			path		string	true	"bill share ID"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.BillShare,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/bill-shares/{id} [delete]
//	@security		BearerAuth
func (b *billShareHandler) DeleteBillShare(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), b.contextTimeout)
	defer cancel()

	// Get user data from context
	user, ok := utils.GetUserFromContext(ctx)
	if !ok {
		err := errors.ErrAuthError.New("unable to get user from context")
		b.logger.Error(ctx, "unable to get user from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	shareID := c.Param("id")

	data, err := b.module.DeleteBillShare(ctx, shareID, user.SsoID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// PayBillShare
//
//	@Summary		Pay Bill Share
//	@Description	Make a payment for a participant's share
//	@Tags			bill-sharing
//	@Accept			json
//	@Produce		json
//	@param			id			path		string				true	"bill share ID"
//	@param			payment		body		dto.PayBillShare	true	"payment details"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.PaymentIntent,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/bill-shares/{id}/pay [post]
//	@security		BearerAuth
func (b *billShareHandler) PayBillShare(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), b.contextTimeout)
	defer cancel()

	shareID := c.Param("id")

	paymentReq := dto.PayBillShare{}
	if err := c.ShouldBindJSON(&paymentReq); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		b.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := b.module.PayBillShare(ctx, shareID, paymentReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// ListPayerBillShares
//
//	@Summary		List Payer Bill Shares
//	@Description	Retrieve bill shares created by the authenticated user (as payer)
//	@Tags			bill-sharing
//	@Accept			json
//	@Produce		json
//	@param			filter_param	query		doc.PgnFltQueryParams	false	"filters"
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.BillShare,meta_data=doc.MetaData}
//	@Failure		400,401,500		{object}	doc.ErrorResponse	"bad request"
//	@Router			/bill-shares [get]
//	@security		BearerAuth
func (b *billShareHandler) ListPayerBillShares(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), b.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBindQuery(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind bill shares filter param data")
		b.logger.Error(ctx, "unable to bind bill shares filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, metadata, err := b.module.ListPayerBillShares(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// GetUserBillShareRequests
//
//	@Summary		Get User Bill Share Requests
//	@Description	Retrieve bill share requests for the authenticated user (as participant)
//	@Tags			bill-sharing
//	@Accept			json
//	@Produce		json
//	@param			filter		query		doc.PgnFltQueryParams	false	"filter and pagination parameters"
//	@Success		200			{object}	doc.SuccessResponse{data=[]dto.BillShareRequest,meta_data=doc.MetaData}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/bill-shares/requests [get]
//	@security		BearerAuth
func (b *billShareHandler) GetUserBillShareRequests(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), b.contextTimeout)
	defer cancel()

	var param pagewave.PgnFltQueryParams
	if err := c.ShouldBindQuery(&param); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding filter parameters")
		b.logger.Error(ctx, "error binding filter parameters", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, metadata, err := b.module.GetUserBillShareRequests(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, metadata)
}

// CancelBillShare
//
//	@Summary		Cancel Bill Share
//	@Description	Cancel a bill share request (only by the payer)
//	@Tags			bill-sharing
//	@Accept			json
//	@Produce		json
//	@param			id			path		string					true	"bill share ID"
//	@param			cancel		body		dto.DeclineBillRequest	true	"cancel details"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.BillShare,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/bill-shares/{id}/cancel [post]
//	@security		BearerAuth
func (b *billShareHandler) CancelBillShare(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), b.contextTimeout)
	defer cancel()

	shareID := c.Param("id")

	cancelReq := dto.DeclineBillRequest{}
	if err := c.ShouldBindJSON(&cancelReq); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		b.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := b.module.CancelBillShare(ctx, shareID, cancelReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// DeclineBillShareRequest
//
//	@Summary		Decline Bill Share Request
//	@Description	Decline a bill share request (by participant)
//	@Tags			bill-sharing
//	@Accept			json
//	@Produce		json
//	@param			id			path		string					true	"bill share ID"
//	@param			decline		body		dto.DeclineBillRequest	true	"decline details"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.BillShare,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/bill-shares/{id}/decline [post]
//	@security		BearerAuth
func (b *billShareHandler) DeclineBillShareRequest(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), b.contextTimeout)
	defer cancel()

	shareID := c.Param("id")

	declineReq := dto.DeclineBillRequest{}
	if err := c.ShouldBindJSON(&declineReq); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		b.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := b.module.DeclineBillShareRequest(ctx, shareID, declineReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}

// InitiateUserP2PPayment
//
//	@Summary		Initiate Direct P2P Payment
//	@Description	Initiate a direct payment from one user to another
//	@Tags			p2p-payments
//	@Accept			json
//	@Produce		json
//	@param			payment		body		dto.InitUserP2PPayment	true	"direct P2P payment details"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.PaymentIntent,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/p2p/pay [post]
//	@security		BearerAuth
func (b *billShareHandler) InitiateUserP2PPayment(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), b.contextTimeout)
	defer cancel()

	paymentReq := dto.InitUserP2PPayment{}
	if err := c.ShouldBindJSON(&paymentReq); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")
		b.logger.Error(ctx, "error binding request", zap.Error(err))
		_ = c.Error(er)

		return
	}

	data, err := b.module.InitiateUserP2PPayment(ctx, paymentReq)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}
