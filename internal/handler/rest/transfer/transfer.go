package transfer

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httputil"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type transfer struct {
	transferModule module.Transfer
	log            logit.Logger
	timeout        time.Duration
}

func Init(transferModule module.Transfer, log logit.Logger, timeout time.Duration) rest.Transfer {
	return &transfer{
		transferModule: transferModule,
		log:            log,
		timeout:        timeout,
	}
}

func (t *transfer) CreateTransfer(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), t.timeout)
	defer cancel()

	u, _ := httputil.DumpRequest(c.Request, true)
	fmt.Println("sdja", string(u))
	body := dto.CreateTransfer{}
	err := c.ShouldBindJSON(&body)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind create transfer data")
		t.log.Info(c, "unable to bind create transfer data", zap.Error(err))
		_ = c.Error(er)
		return
	}

	transfer, err := t.transferModule.Create(ctx, body)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, transfer, nil)
}
