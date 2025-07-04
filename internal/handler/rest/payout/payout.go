package payout

import (
	"context"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

type payOut struct {
	logger         logit.Logger
	payOutModule   module.PayOut
	contextTimeout time.Duration
}

func Init(
	logger logit.Logger,
	payOutModule module.PayOut,
	contextTimeout time.Duration,
) rest.PayOut {
	return &payOut{
		logger:         logger,
		payOutModule:   payOutModule,
		contextTimeout: contextTimeout,
	}
}

func (p *payOut) PayoutCallBack(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	query := &telebirr.DDMInitTransactionResponse{}
	if err := c.ShouldBindXML(&query); err != nil {
		c.XML(http.StatusBadRequest, nil)
		return
	}

	resp, err := p.payOutModule.PayOutCallBack(ctx, *query.Body.Result)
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
