package usersubscription

import (
	"context"
	"net/http"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func (s *userSubscription) CreateUserSubscription(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	userSubscription := dto.CreateUserSubscription{}
	err := c.ShouldBind(&userSubscription)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Info(c,
			"unable to bind user subscription data", zap.Error(err))

		_ = c.Error(er)
		return
	}

	data, err := s.module.CreateUserSubscription(ctx, userSubscription)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusCreated, data, nil)

}
func (s *userSubscription) CheckoutSubscription(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	param := dto.CheckoutSubscription{}
	err := c.ShouldBind(&param)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Info(c,
			"unable to bind user subscription data", zap.Error(err))

		_ = c.Error(er)
		return
	}

	data, err := s.module.CheckoutSubscription(ctx, c.Param("id"), param)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusCreated, data, nil)

}
func (s *userSubscription) EnatbankCallBackNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	subPayment := enatbank.SubscriptionConfirmationResponse{}
	err := c.ShouldBindJSON(&subPayment)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "Enat bank Error parsing subscription confirmation")
		s.logger.Info(c, "Error parsing subscription confirmation", zap.Error(err))
		_ = c.Error(er)
		return
	}
	confirm, err := s.module.ConfirmCallBack(ctx, subPayment)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, confirm, nil)
}
func (s *userSubscription) GetUserSubscription(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()
	userSubscription, err := s.module.GetUserSubscription(ctx, c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, userSubscription, nil)
}
func (s *userSubscription) CancelUserSubscriptionByUser(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()
	req := &dto.GetUserSubscriptionsByID{}
	err := c.ShouldBindJSON(req)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "Enat bank Error parsing subscription confirmation")
		s.logger.Info(c, "Error parsing subscription confirmation", zap.Error(err))
		_ = c.Error(er)
		return
	}
	// Define userSubscriptiondetail as an empty interface
	var userSubscriptiondetail interface{}
	switch c.GetString("x-domain") {
	case string(constant.Merchant):
		// Cancel subscription by merchant
		userSubscriptiondetail, err = s.module.CancelByMerchant(ctx, *req, c.Param("id"), c.Param("merchant_id"))
	case string(constant.User):
		// Cancel subscription by user
		userSubscriptiondetail, err = s.module.CancelByUSer(ctx, *req, c.Param("id"))
	//TODO: cancel the default
	default:
		// Default to cancel by merchant if "x-domain" is not recognized
		userSubscriptiondetail, err = s.module.CancelByMerchant(ctx, *req, c.Param("id"), c.Param("merchant_id"))
	}

	// Check for errors
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, userSubscriptiondetail, nil)
}
