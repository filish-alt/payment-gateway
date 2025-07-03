package currency

import (
	"context"
	"net/http"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/internal/module"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type currency struct {
	logger         logit.Logger
	module         module.Currency
	contextTimeout time.Duration
}

func InitCurrency(logger logit.Logger,
	module module.Currency,
	contextTimeout time.Duration) rest.Currency {
	return &currency{
		logger:         logger,
		module:         module,
		contextTimeout: contextTimeout,
	}
}

// GetAllCurrencies
//
//	@Summary		Get Currencies List
//	@Description	Retrieve a list of Currencies.
//	@Tags			Currencies
//	@Accept			json
//	@Produce		json
//	@Success		200				{object}	doc.SuccessResponse{data=[]dto.Currency,meta_data=doc.MetaData}
//	@Failure		400,401,500		{object}	doc.ErrorResponse		"bad request"
//	@param			filter_param	query		doc.PgnFltQueryParams	false	"filters"
//	@Router			/currencies [get]
//	@Router			/system/currencies [get]
//	@Router			/user/currencies [get]
//	@Router			/internal/currencies [get]
//	@Router			/checkout/currencies [get]
//	@Router			/merchants/{merchant_id}/currencies [get]
func (cr *currency) GetAllCurrencies(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), cr.contextTimeout)
	defer cancel()

	param := pagewave.PgnFltQueryParams{}

	err := c.ShouldBind(&param)
	if err != nil {
		er := errors.ErrBadRequest.Wrap(err, "unable to bind currency filter param data")
		cr.logger.Error(ctx, "unable to bind currency filter param data", zap.Error(err))
		_ = c.Error(er)

		return
	}

	currencies, metadata, err := cr.module.GetAllCurrencies(ctx, param)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusOK, currencies, metadata)
}
