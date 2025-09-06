package paymentintent

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/awash"
	"paymentgateway/internal/constant/model/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// AwashbankCallBackNotification
//
//	@Summary		Awash bank callback notification
//	@Description	Awash bank callback notification
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			awashbank_web_confirmation	body		awash.CallbackPayload	true "web confirmation details"
//	@Success		200							{object}	doc.SuccessResponse
//	@Failure		400,401,500,404				{object}	doc.ErrorResponse	"bad request"
//	@Router			/payment-intents/awashbank/confirm [post]
func (p *paymentIntent) AwashbankCallBackNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	confirmPayment := awash.CallbackPayload{}

	err := c.ShouldBindJSON(&confirmPayment)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "Error while binding awash bank callback request body")
		p.logger.Error(ctx, "Error while binding awash bank callback request body", zap.Error(err))
		_ = c.Error(er)

		return
	}

	err = p.module.AwashbankCallBackNotification(ctx, confirmPayment)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, nil, nil)
}
