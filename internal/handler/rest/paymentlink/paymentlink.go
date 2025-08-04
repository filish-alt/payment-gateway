package paymentlink

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"paymentgateway/platform/utils"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type paymentlink struct {
	contextTimeout time.Duration
	paymentLinkModule  module.PaymentLink
	log            logit.Logger
}

func Init(paymentLinkModule module.PaymentLink, log logit.Logger, timeout time.Duration) rest.PaymentLink {
	return &paymentlink{
		contextTimeout: timeout,
		paymentLinkModule:  paymentLinkModule,
		log:            log,
	}
}

// CreateProduct
//
//	@Summary		Create Payment Link
//	@Description	Create a new Payment Link.
//	@Tags			paymentlink
//	@Accept			json
//	@Produce		json
//	@param			merchant_id	path		string				true	"merchant id"
//	@param			product		body		dto.CreatePaymentLinkInput	true	"product detail"
//	@Success		201			{object}	doc.SuccessResponse{data=dto.CreatePaymentLinkResponse,meta_data=interface{}}
//	@Failure		400,401,500	{object}	doc.ErrorResponse	"bad request"
//	@Router			/merchants/{merchant_id}/paymentlink [post]
//	@security		BearerAuth
func (p *paymentlink) CratePaymentLink(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), p.contextTimeout)
	defer cancel()

	payment := dto.CreatePaymentLinkInput{}
 
	err := c.ShouldBind(&payment)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind create payment link data")
		p.log.Error(ctx, "unable to bind create  payment link data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	mID, _, err := utils.GetMerchantIDFromContext(c, p.contextTimeout)
	if err != nil {
		p.log.Error(ctx, "unable to get merchant id from context",
			zap.Error(err))

		_ = c.Error(err)

		return
	}

	result, err := p.paymentLinkModule.CreatePaymentLink(ctx,mID, payment)
	if err != nil {
		_ = c.Error(err)
		return
	}
	resJSON, err := json.MarshalIndent(result, "", "  ")  
	  if err != nil {
        fmt.Printf("Failed to marshal response: %v", err)    
		} else {
        fmt.Printf("link  Response:\n%s", string(resJSON))    
	}
	

	response.SendSuccessResponse(c, http.StatusCreated, result, nil)
}