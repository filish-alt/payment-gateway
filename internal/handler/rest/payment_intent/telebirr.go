package paymentintent

import (
	"context"
	"net/http"
	"net/http/httputil"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

// TelebirrWebPaymentNotification
//
//	@Summary		Telebirr Web Payment Notification
//	@Description	Telebirr Web Payment Notification
//	@Tags			payments
//	@Accept			json
//	@Produce		json
//	@param			payment_intent_id	path		string																		true	"payment intent id"							//nolint:lll
//	@param			payload				body		[]byte																		true	"telebirr web payment notification payload"	//nolint:lll
//	@Success		200					{object}	doc.SuccessResponse{data=telebirr.CallBackResponse,meta_data=interface{}}	//nolint:lll
//	@Failure		400,401,500,404		{object}	doc.ErrorResponse
//	@Router			/telebirr/web/callBack/:payment_intent_id [post]
func (p *paymentIntent) TelebirrWebPaymentNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	b, err := httputil.DumpRequest(c.Request, true)
	if err != nil {
		p.logger.Warn(c, err.Error())
	}

	p.logger.Info(ctx, "telebirr response", zap.Any("telebirr response body", string(b)))

	var notification telebirr.C2BNotification
	if err := c.ShouldBindJSON(&notification); err != nil {
		er := errors.ErrInvalidUserInput.Wrap(err, "invalid user input")
		p.logger.Error(ctx, "unable to bind payment intent", zap.Error(err))

		_ = c.Error(er)

		return
	}

	err = p.module.TeleBirrWebNotification(ctx, notification)
	if err != nil {
		_ = c.Error(err)
		return
	}

	c.JSON(http.StatusOK, telebirr.CallBackResponse{Code: "0", Msg: "success"})
}
