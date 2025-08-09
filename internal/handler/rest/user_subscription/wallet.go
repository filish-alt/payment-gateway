package usersubscription

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// CheckoutSubscriptionForWallet
//
//	@Summary		Checkout subscription with wallet payment
//	@Description	Process subscription checkout using wallet payment with PIN authentication
//	@Tags			User Subscription
//	@Accept			json
//	@Accept			x-www-form-urlencoded
//	@Produce		json
//	@Param			id				path		string														true	"Subscription ID"
//	@Param			subscription	body		dto.CheckoutSubscriptionForWallet							true	"Wallet subscription checkout details"
//	@Success		201				{object}	doc.SuccessResponse{data=interface{},meta_data=interface{}}	"Successful wallet checkout"
//	@Failure		400				{object}	doc.ErrorResponse											"Bad Request"
//	@Failure		401				{object}	doc.ErrorResponse											"Unauthorized"
//	@Failure		500				{object}	doc.ErrorResponse											"Internal Server Error"
//	@Router			/subscriptions/{id}/checkout_wallet [post]
//	@security		BearerAuth
func (s *userSubscription) CheckoutSubscriptionForWallet(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	param := dto.CheckoutSubscriptionForWallet{}

	err := c.ShouldBind(&param)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid wallet checkout input")
		s.logger.Error(ctx, "unable to bind wallet subscription checkout data", zap.Error(err))

		_ = c.Error(er)

		return
	}

	// Get user ID from context (set by authentication middleware)
	userID, ok := ctx.Value("x-user-id").(string)
	if !ok {
		err := errors.ErrAuthError.New("user not authenticated")

		s.logger.Error(ctx, "user not authenticated for wallet subscription checkout")
		_ = c.Error(err)

		return
	}

	data, err := s.module.CheckoutSubscriptionForWallet(ctx, c.Param("id"), userID, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}
