package usersubscription

import (
	"context"
	"encoding/json"
	"encoding/xml"
	"io"
	"net/http"
	"os"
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
		c.Writer.Write([]byte(s))
		return
	}

	c.Set("x-request-payload", body)

	// Open a new file for writing
	file, err := os.Create("response.json")
	if err != nil {
		a.logger.Error(c, "error creating file", zap.Error(err))
		s := airtime.GenerateErrorResponse("1211", "error creating file")
		c.Writer.Write([]byte(s))
		return
	}
	defer file.Close()

	// Convert the e struct to JSON
	jsonData, err := json.Marshal(e)
	if err != nil {
		a.logger.Error(c, "error converting struct to JSON", zap.Error(err))
		s := airtime.GenerateErrorResponse("1211", "error converting struct to JSON")
		c.Writer.Write([]byte(s))
		return
	}

	// Write the JSON data to the file
	if _, err := file.Write(jsonData); err != nil {
		a.logger.Error(c, "error writing JSON to file", zap.Error(err))
		s := airtime.GenerateErrorResponse("1211", "error writing JSON to file")
		c.Writer.Write([]byte(s))
		return
	}
	if err = a.module.AirtimeDataSync(ctx, *e); err != nil {
		a.logger.Error(c, "error syncing airtime data", zap.Error(err))
		s := airtime.GenerateErrorResponse("1211", "error syncing airtime data")
		c.Writer.Write([]byte(s))
		return
	}

	// Write a success response
	c.Writer.Write([]byte(airtime.GenerateSuccessResponse()))
}
