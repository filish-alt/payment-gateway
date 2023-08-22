package usersubscription

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func (s *userSubscription) TeleDDMCreateCallback(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()
	create := &telebirr.DDMCreateResponse{}
	if err := c.ShouldBindXML(&create); err != nil {
		c.XML(http.StatusBadRequest, nil)
		return
	}

	err := s.module.ConfirmCreateDDMCallback(ctx, *create.Body.Result)
	if err != nil {
		s.logger.Error(context.Background(), "Error on TeleBirr CreateMandate Module", zap.Error(err))
	}
	c.Header("Content-Type", "text/plain;charset=UTF-8")
	c.Header("Transfer-Encoding", "chunked")
	c.Header("Connection", "keep-alive")
	//nolint: all
	c.Header("Vary", "Origin, Access-Control-Request-Method, Access-Control-Request-Headers,Origin,Access-Control-Request-Method,Access-Control-Request-Headers")

	_, err = c.Writer.Write([]byte(telebirr.DDMCallbackResponse))
	if err != nil {
		s.logger.Error(context.Background(), "Error while writing response to teleBirrDDMCallback response", zap.Error(err))
	}
}
func (s *userSubscription) TeleDDMInitTransCallback(c *gin.Context) {
	trans := &telebirr.DDMInitTransactionResponse{}
	if err := c.ShouldBindXML(&trans); err != nil {
		c.XML(http.StatusBadRequest, nil)
		return
	}
	err := s.module.ConfirmInitTransDDMCallback(c, trans.Body.Result)
	if err != nil {
		c.XML(http.StatusBadRequest, nil)
		return
	}

	c.Header("Content-Type", "text/plain;charset=UTF-8")
	c.Header("Transfer-Encoding", "chunked")
	c.Header("Connection", "keep-alive")
	c.Header("Vary", "Origin, Access-Control-Request-Method, Access-Control-Request-Headers,Origin,Access-Control-Request-Method,Access-Control-Request-Headers") //nolint:all

	_, err = c.Writer.Write([]byte(telebirr.DDMCallbackResponse))
	if err != nil {
		s.logger.Error(context.Background(), "Error while writing response to teleBirrDDMCallback response")
	}
}
