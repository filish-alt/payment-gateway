package transfer

import (
	"context"
	"net/http"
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

// CreateTransfer
//
//	@Summary		Initiates a new transfer request
//	@Description	Initiates a new transfer request with the specified parameters
//	@Tags			transfers
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string				false	"merchant id"
//	@param			request		body		dto.CreateTransfer	true	"transfer request detail"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.Transfer,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/transfers [post]
//	@Router			/transfers [post]
//	@security		BearerAuth
func (t *transfer) CreateTransfer(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), t.timeout)
	defer cancel()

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
