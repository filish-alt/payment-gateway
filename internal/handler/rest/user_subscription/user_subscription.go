package usersubscription

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/logger"
)

type userSubscription struct {
	logger         logger.Logger
	module         module.UserSubscription
	contextTimeout time.Duration
}

func NewUserSubscription(logger logger.Logger,
	module module.UserSubscription,
	contextTimeout time.Duration) rest.UserSubscription {
	return &userSubscription{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

func (s userSubscription) CreateUserSubscription(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c, s.contextTimeout)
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

	data, err := s.module.CreateUserSubscription(ctx, &userSubscription)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusCreated, data, nil)

}
func (s *userSubscription) EnatbankCallBackNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()
	subPayment := &enatbank.SubscriptionConfirmationResponse{}
	err := c.ShouldBindJSON(subPayment)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "Enat bank Error parsing subscription confirmation")
		s.logger.Info(c, "Error parsing subscription confirmation", zap.Error(err))
		_ = c.Error(er)
		return
	}
	// ToDo: Call Enat Bank call Back Module
	confirm, err := s.module.ConfirmCallBack(ctx)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "Enat bank Confirm Call back failed")
		s.logger.Error(ctx, "Enat bank Confirm Call back failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, confirm)
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, confirm, nil)
}
