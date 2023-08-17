package usersubscription

import (
	"bytes"
	"context"
	"io"
	"net/http"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func (s *userSubscription) TeleDDMCreateCallback(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()

	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		s.logger.Error(c, "error reading telebirr create ddm callback", zap.Error(err))
	}
	s.logger.Info(c, "telebirr create ddm callback payload", zap.String("payload", string(body)))

	c.Request.Body = io.NopCloser(bytes.NewReader(body))

	create := &telebirr.DDMCreateResponse{}
	if err := c.BindXML(&create); err != nil {
		c.XML(http.StatusBadRequest, nil)
		return
	}

	s.module.ConfirmCreateDDMCallback(ctx, *create.Body.Result)

	c.Header("Content-Type", "text/plain;charset=UTF-8")
	c.Header("Transfer-Encoding", "chunked")
	c.Header("Connection", "keep-alive")
	//nolint: all
	c.Header("Vary", "Origin, Access-Control-Request-Method, Access-Control-Request-Headers,Origin,Access-Control-Request-Method,Access-Control-Request-Headers")

	_, err = c.Writer.Write([]byte(telebirr.DDMCallbackResponse))
	if err != nil {
		s.logger.Error(context.Background(), "Error while writing response to teleBirrDDMCallback response")
	}
}
func (s *userSubscription) TeleDDMInitTransCallback(c *gin.Context) {
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		s.logger.Error(c, "error reading telebirr init trans ddm callback", zap.Error(err))
	}
	s.logger.Info(c, "telebirr init trans ddm callback payload", zap.String("payload", string(body)))

	c.Request.Body = io.NopCloser(bytes.NewReader(body))

	trans := &telebirr.DDMInitTransactionResponse{}
	if err := c.BindXML(&trans); err != nil {
		c.XML(http.StatusBadRequest, nil)
		return
	}

	c.Set("x-request-body", string(body))

	err = s.module.ConfirmInitTransDDMCallback(c, trans.Body.Result)
	if err != nil {
		c.XML(http.StatusBadRequest, nil)
		return
	}

	c.Header("Content-Type", "text/plain;charset=UTF-8")
	c.Header("Transfer-Encoding", "chunked")
	c.Header("Connection", "keep-alive")
	c.Header("Vary", "Origin, Access-Control-Request-Method, Access-Control-Request-Headers,Origin,Access-Control-Request-Method,Access-Control-Request-Headers")

	_, err = c.Writer.Write([]byte(telebirr.DDMCallbackResponse))
	if err != nil {
		s.logger.Error(context.Background(), "Error while writing response to teleBirrDDMCallback response")
	}
}
