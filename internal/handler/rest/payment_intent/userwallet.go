package paymentintent

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// Deposit
//
//	@Summary		Deposit to User Wallet
//	@Description	Allows an authenticated user to deposit funds into their wallet.
//	@Tags			Wallets
//	@Accept			json
//	@Produce		json
//	@Param			depositRequest	body		dto.InitDeposit	true	"Deposit request payload"
//	@Success		201				{object}	doc.SuccessResponse{data=dto.PaymentProcessResponse,meta_data=interface{}}
//	@Failure		400				{object}	doc.ErrorResponse	"Invalid request format or missing fields"
//	@Failure		401				{object}	doc.ErrorResponse	"Unauthorized - user is not authenticated"
//	@Failure		500				{object}	doc.ErrorResponse	"Internal server error"
//	@Router			/deposit [post]
//	@Security		BearerAuth
func (p *paymentIntent) Deposit(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	var req dto.InitDeposit

	if err := c.ShouldBindJSON(&req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user deposit request payload")
		p.logger.Error(ctx, "Failed to bind deposit request", zap.Error(err))
		_ = c.Error(err)

		return
	}

	// Call the business logic to process the deposit
	data, err := p.module.InitWalletTopUpIntent(ctx, req)
	if err != nil {
		_ = c.Error(err)
		return
	}

	// Return success response with HTTP 201 Created
	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}
