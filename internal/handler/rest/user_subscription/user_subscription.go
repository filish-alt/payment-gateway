package usersubscription

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/errorsp"
	"paymentgateway/platform/logger"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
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
		er := errorsp.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Named("Create User Subscription Handler").Info(c,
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
