package merchant

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type merchant struct {
	logger         logit.Logger
	module         module.Merchant
	contextTimeout time.Duration
}

func NewMerchant(logger logit.Logger,
	module module.Merchant,
	contextTimeout time.Duration) rest.Merchant {
	return &merchant{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

func (m merchant) CreateMerchant(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	merchant := dto.Merchant{}
	err := c.ShouldBind(&merchant)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		m.logger.Info(c,
			"unable to bind merchant data", zap.Error(err))

		_ = c.Error(er)
		return
	}

	data, err := m.module.CreateMerchant(ctx, merchant)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusCreated, data, nil)

}

func (m *merchant) UpdateMerchantDetails(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()
	merchant := dto.UpdateMerchantParams{}
	err := c.ShouldBind(&merchant)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		m.logger.Info(c,
			"unable to bind Update merchant params", zap.Error(err))

		_ = c.Error(er)
		return
	}
	merchant.ID = c.Param("merchant_id")
	data, err := m.module.UpdateMerchantDetails(ctx, merchant)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}
func (m merchant) GetMerchantByID(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	data, err := m.module.GetMerchantByID(ctx, c.Param("id"))
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, data, nil)

}
