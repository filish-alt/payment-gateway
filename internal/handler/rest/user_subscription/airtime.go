package usersubscription

import (
	"context"
	"encoding/xml"
	"io"
	"net/http"
	"paymentgateway/internal/constant/model/dto/BankIntegration/airtime"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

func (a *userSubscription) AirtimeSubscription(c *gin.Context) {
	var err error

	ctx, cancel := context.WithTimeout(c.Request.Context(), a.contextTimeout)
	defer cancel()

	body, er := io.ReadAll(c.Request.Body)
	if er != nil {
		a.logger.Error(c, "error reading airtime payload", zap.Error(er))
	}

	a.logger.Info(c, "airtime payload", zap.String("payload", string(body)))

	c.Header("Content-Type", "text/plain;charset=UTF-8")
	c.Header("Transfer-Encoding", "chunked")
	c.Header("Connection", "keep-alive")
	c.Writer.WriteHeader(http.StatusOK)

	e := &airtime.Envelope{}
	if err := xml.Unmarshal(body, e); err != nil {
		s := airtime.GenerateErrorResponse("1211", err.Error())

		_, err := c.Writer.Write([]byte(s))
		if err != nil {
			a.logger.Error(ctx, "error writing response")
		}

		return
	}

	c.Set("x-request-payload", body)

	if err = a.module.AirtimeDataSync(ctx, *e); err != nil {
		a.logger.Error(c, "error syncing airtime data", zap.Error(err))

		s := airtime.GenerateErrorResponse("1211", "error syncing airtime data")

		_, err = c.Writer.Write([]byte(s))
		if err != nil {
			a.logger.Error(ctx, "error writing response")
		}

		return
	}

	// Write a success response
	_, err = c.Writer.Write([]byte(airtime.GenerateSuccessResponse()))
	if err != nil {
		a.logger.Error(ctx, "error writing response")
	}
}
