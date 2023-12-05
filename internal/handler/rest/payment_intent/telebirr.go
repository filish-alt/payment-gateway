package paymentintent

import (
	"context"
	"io"
	"net/http"
	"net/http/httputil"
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
func (p *paymentintent) TelebirrWebPaymentNotification(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	b, err := httputil.DumpRequest(c.Request, true)
	if err != nil {
		p.logger.Warn(c, err.Error())
	}

	p.logger.Info(c.Request.Context(), "telebirr response", zap.Any("telebirr response body", string(b)))

	outTradeNo := c.Param("payment_intent_id")
	data, err := io.ReadAll(c.Request.Body)
	if err != nil {
		p.logger.Error(ctx, "error reading telebirr reqest body", zap.Error(err))
		c.JSON(http.StatusOK, telebirr.CallBackResponse{Code: "500", Msg: "error reading request body"})
		return
	}
	err = p.module.TeleBirrWebNotification(ctx, outTradeNo, data)
	if err != nil {
		_ = c.Error(err)
		return
	}
	c.JSON(http.StatusOK, telebirr.CallBackResponse{Code: "0", Msg: "success"})
}
