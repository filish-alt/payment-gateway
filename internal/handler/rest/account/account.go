package account

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type account struct {
	logger         logit.Logger
	module         module.Account
	contextTimeout time.Duration
}

func NewAccount(logger logit.Logger,
	module module.Account, contextTimeout time.Duration) rest.Account {
	return &account{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}
func (a *account) GetAccountDetails(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	mID, err := utils.GetMerchantIDFromContext(c, a.contextTimeout)
	if err != nil {
		a.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))
		_ = c.Error(err)
		return
	}
	res, err := a.module.GetAccountDetail(ctx, mID)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, res, nil)
}
