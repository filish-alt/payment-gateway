package transfer

import (
	"context"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/utils"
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
//	@Router			/internal/transfers [post]
//	@security		BearerAuth
func (t *transfer) CreateTransfer(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), t.timeout)
	defer cancel()

	body := dto.CreateTransfer{}

	err := c.ShouldBindJSON(&body)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind create transfer data")
		t.log.Error(ctx, "unable to bind create transfer data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, domain, err := utils.GetMerchantIDFromContext(c, t.timeout)
	if err != nil {
		t.log.Error(ctx, "unable to get merchant id from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	transfer, err := t.transferModule.Create(ctx, body, mID, domain)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, transfer, nil)
}

// ConfirmTransfer
//
//	@Summary		Confirms a new transfer request
//	@Description	Confirms a new transfer request with the specified parameters
//	@Tags			transfers
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string	false	"merchant id"
//	@param			id			path		string	false	"request id"
//	@Success		200			{object}	doc.SuccessResponse{data=dto.Transfer,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/transfers/{id} [patch]
//	@Router			/internal/transfers/{id} [patch]
//	@security		BearerAuth
func (t *transfer) ConfirmTransfer(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), t.timeout)
	defer cancel()

	mID, _, err := utils.GetMerchantIDFromContext(c, t.timeout)
	if err != nil {
		t.log.Error(ctx, "unable to get merchant id from context", zap.Error(err))
		_ = c.Error(err)

		return
	}

	transfer, err := t.transferModule.Confirm(ctx, c.Param("id"), mID)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, transfer, nil)
}

func (t *transfer) PayoutCallBack(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), t.timeout)
	defer cancel()

	query := &telebirr.DDMInitTransactionResponse{}
	if err := c.ShouldBindXML(&query); err != nil {
		c.XML(http.StatusBadRequest, nil)
		return
	}

	resp, err := t.transferModule.PayOutCallBack(ctx, *query.Body.Result)
	if err != nil {
		err := middleware.CastErrorResponse(err)
		c.XML(http.StatusOK,
			fmt.Sprintf(
				telebirr.TeleBirrXMLErrorResultResponse,
				resp.ID.String(),
				err.Message,
				err.Code,
				err.Description,
				resp.TransactionID.String(),
			),
		)

		return
	}

	c.Header("Content-Type", "text/xml")
	c.String(http.StatusOK, fmt.Sprintf(telebirr.TeleBirrXMLSucessResultResponse, resp.TransactionID.String()))
}
