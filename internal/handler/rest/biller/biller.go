package biller

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

type biller struct {
	logger         logit.Logger
	module         module.Biller
	contextTimeout time.Duration
}

func NewMerchant(logger logit.Logger,
	module module.Merchant,
	contextTimeout time.Duration) rest.Biller {
	return &biller{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

// GenerateMerchantPaymentKey
//
//	@Summary		Generate Merchant Payment Key
//	@Description	Generate a new merchant Payment key
//	@Tags			merchants
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	true	"merchant id"
//	@param			payment_method_id	path		string	true	"payment method id"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.Merchant,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/payment-methods/{payment_method_id}/generate_key [post]
//	@security		BearerAuth
func (m *biller) GenerateBillerToken(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()

	// data, err := m.module.GenerateMerchantPaymentKey(ctx, c.Param("merchant_id"), c.Param("payment_method_id"))
	// if err != nil {
	// 	_ = c.Error(err)
	// 	return
	// }
	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}
