package paymentprovider

import (
	"context"
	"io"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type PaymentProvider struct {
	module         module.PaymentProvider
	logger         logit.Logger
	contextTimeout time.Duration
}

func Init(module module.PaymentProvider,
	logger logit.Logger, contextTimeout time.Duration) rest.PaymentProvider {
	return &PaymentProvider{
		module:         module,
		logger:         logger,
		contextTimeout: contextTimeout,
	}
}

// CreatePaymentProvider
//
//	@Summary		Create payment provider Configuration
//	@Description	Create payment provider Configuration
//	@Tags			paymentProviderConfig
//	@Accept			json
//	@Produce		json
//	@Param			payment_method_id	path		string						true	"payment method id"
//	@param			merchant_id			path		string						true	"merchant id"
//	@param			price				body		dto.CreatePaymentProvider	true	"price config detail"
//	@Success		201					{object}	doc.SuccessResponse{data=dto.PaymentProviderConfig,meta_data=interface{}}
//	@Failure		400,401,500,404		{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/paymentMethods/{payment_method_id}/config [post]
//	@security		BearerAuth
func (p *PaymentProvider) CreatePaymentProvider(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input to create Payment Provider config")
		p.logger.Error(ctx, "unable to bind Payment Provider config data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.logger.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	data, err := p.module.CreatePaymentProvider(ctx, mID, c.Param("payment_method_id"), body)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, data, nil)
}
