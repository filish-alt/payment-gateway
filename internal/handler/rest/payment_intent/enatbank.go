package paymentintent

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	enatbank "paymentgateway/internal/constant/model/dto/BankIntegration/enatBank"
	"paymentgateway/internal/constant/model/response"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// EnatbankCallBackNotification
//
//	@Summary		Enat bank callback notification
//	@Description	Enat bank callback notification
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			enatbank_web_confirmation	body		enatbank.WebPayConfirmation	true	"Enat Bank Web Payment Confirmation Details"
//	@Success		200				{object}	doc.SuccessResponse{data=enatbank.SubscriptionConfirmationResponse}	"Web Payment Callback Acknowledgement"
//	@Failure		400,401,500,404	{object}	doc.ErrorResponse													"bad request"
//	@Router			/payment-intents/enatbank/confirm [post]
func (p *paymentintent) EnatbankCallBackNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	confirmPayment := enatbank.WebPayConfirmation{}
	err := c.ShouldBindJSON(&confirmPayment)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "Error while binding enat bank callback request body")
		p.logger.Info(c, "Error while binding enat bank callback request body", zap.Error(err))
		_ = c.Error(er)
		return
	}
	confirm, err := p.module.EnatbankCallBackNotification(ctx, confirmPayment)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, confirm, nil)
}
