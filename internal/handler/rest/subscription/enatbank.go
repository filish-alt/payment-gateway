package subscription

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/logger"
	"time"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type subscription struct {
	log                logger.Logger
	contextTimeout     time.Duration
	subscriptionModule module.EnatbankSubscription
}

func InitSubscription(log logger.Logger, contextTimeout time.Duration, subscriptionModule module.EnatbankSubscription) rest.EnatBankSubscription {
	return &subscription{
		log:                log,
		contextTimeout:     contextTimeout,
		subscriptionModule: subscriptionModule,
	}
}
func (s *subscription) EnatbankCallBackNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()
	subPayment := &enatbank.SubscriptionConfirmationResponse{}
	err := c.ShouldBindJSON(subPayment)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "Enat bank Error parsing subscription confirmation")
		s.log.Info(c, "Error parsing subscription confirmation", zap.Error(err))
		_ = c.Error(er)
		return
	}
	// ToDo: Call Enat Bank call Back Module
	confirm, err := s.subscriptionModule.ConfirmCallBack(ctx)
	if err != nil {
		err := errors.ErrBadRequest.Wrap(err, "Enat bank Confirm Call back failed")
		s.log.Error(ctx, "Enat bank Confirm Call back failed", zap.Error(err))
		c.JSON(http.StatusBadRequest, confirm)
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, confirm, nil)
}
