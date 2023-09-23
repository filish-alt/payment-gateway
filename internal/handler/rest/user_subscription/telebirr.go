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
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()
	trans := &telebirr.DDMInitTransactionResponse{}
	if err := c.ShouldBindXML(&trans); err != nil {
		c.XML(http.StatusBadRequest, nil)
		return
	}
	err := s.module.ConfirmInitTransDDMCallback(ctx, trans.Body.Result)
	if err != nil {
		s.logger.Error(context.Background(), "Error in inittrans callback module")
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
func (s *userSubscription) TeleDDMCancelSubscriptionCallback(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()
	req := &telebirr.DDMCancelResponse{}
	if err := c.ShouldBindXML(req); err != nil {
		c.XML(http.StatusBadRequest, nil)
		return
	}
	_, err := s.module.ConfirmCancelDDMCallback(ctx, *req.Body.Result)
	if err != nil {
		s.logger.Error(ctx, "Error while updating user mandate")
	}
	c.Header("Content-Type", "text/plain;charset=UTF-8")
	c.Header("Transfer-Encoding", "chunked")
	c.Header("Connection", "keep-alive")
	c.Header("Vary", "Origin, Access-Control-Request-Method,Access-Control-Request-Headers,Origin,Access-Control-Request-Method,Access-Control-Request-Headers") //nolint:all

	_, err = c.Writer.Write([]byte(telebirr.DDMCallbackResponse))
	if err != nil {
		s.logger.Error(ctx, "error writing response")
	}

}

func (s *userSubscription) TeleDDMQueryCallback(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), s.contextTimeout)
	defer cancel()
	query := &telebirr.DDMQueryResponse{}
	if err := c.ShouldBindXML(&query); err != nil {
		c.XML(http.StatusBadRequest, nil)
		return
	}
	err := s.module.ConfirmQueryDDMCallBack(ctx, *query.Body.Result)
	if err != nil {
		s.logger.Error(ctx, "unable to send update user mandates paymentprovider mandateID")
	}
	c.Header("Content-Type", "text/plain;charset=UTF-8")
	c.Header("Transfer-Encoding", "chunked")
	c.Header("Connection", "keep-alive")
	//nolint:all
	c.Header("Vary", "Origin, Access-Control-Request-Method, Access-Control-Request-Headers,Origin,Access-Control-Request-Method,Access-Control-Request-Headers")

	_, err = c.Writer.Write([]byte(telebirr.DDMCallbackResponse))
	if err != nil {
		s.logger.Error(ctx, "unable to send DDM Query Callback response")
	}
}
