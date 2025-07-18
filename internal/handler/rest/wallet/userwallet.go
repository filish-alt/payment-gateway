package wallet

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"

	"github.com/gin-gonic/gin"
)

// Deposit
//
//	@Summary		deposit to user wallet
//	@Description	Deposit funds into a user's wallet.
//	@Tags			wallets
//	@Accept			json
//	@Produce		json
//	@param			wallet		body		dto.CreateWalletsParams	true	"wallet detail"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.Wallet,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/deposit [post]
//	@security		BearerAuth
func (w *wallet) Deposit(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, w.contextTimeout)
	defer cancel()

	wallet := dto.CreateWalletsParams{}

	if err := c.ShouldBindJSON(&wallet); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "error binding request")

		w.logger.Error(ctx, "error binding request")
		_ = c.Error(er)

		return
	}

	data, err := w.module.Deposit(ctx, wallet)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}
