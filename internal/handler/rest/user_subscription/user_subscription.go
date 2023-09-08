package usersubscription

import (
	"context"
	"net/http"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/response"

	"dev.azure.com/2f-capital/go-packages/pagewave.git"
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
		er := errors.ErrBadRequest.Wrap(err, "Error parsing cancel subscription request body")
		s.logger.Info(c, "Error parsing cancel subscription request body", zap.Error(err))
		_ = c.Error(er)
		return
	}
	userSubscriptiondetail, err := s.module.CancelByMerchant(ctx, *req, c.Param("id"), c.Param("merchant_id"))
	// Check for errors
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, userSubscriptiondetail, nil)
}

func (s *userSubscription) GetListOfUserSubscriptions(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()
	param := pagewave.PgnFltQueryParams{}
	err := c.ShouldBind(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind filter param data")
		s.logger.Info(c, "unable to bind filter param data", zap.Error(err))
		_ = c.Error(er)
		return
	}

	if c.GetString("x-domain") == string(constant.Merchant) {
		id := c.Param("merchant_id")
		if param.Filter != "" {
			param.Filter = pagewave.AddFilter(param.Filter, "merchant_id", "=", `"`+id+`"`)
		} else {
			param.Filter = pagewave.CreateFilter("merchant_id", "=", id)
		}
	}
	result, metadata, err := s.module.GetListOfUserSubscriptions(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, result, metadata)
}
