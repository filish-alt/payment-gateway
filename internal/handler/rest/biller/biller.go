package biller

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
)

type biller struct {
	logger         logit.Logger
	module         module.Biller
	mmodule        module.Merchant
	contextTimeout time.Duration
}

func NewBiller(logger logit.Logger,
	module module.Biller,
	mmodule module.Merchant,
	contextTimeout time.Duration) rest.Biller {
	return &biller{
		logger:         logger,
		module:         module,
		mmodule:        mmodule,
		contextTimeout: contextTimeout,
	}
}

// GenerateBillerToken
//
//	@Summary		Generate Biller Token
//	@Description	Generate a new biller token for specified module
//	@Tags			biller
//	@Accept			json
//	@Produce		json
//	@param			token_request_body	body		dto.TokenRequest	true	"token request details"
//	@Success		201					{object}	doc.SuccessResponse{data=dto.TokenResponse,meta_data=interface{}}
//	@Failure		400,401,500			{object}	doc.ErrorResponse	"bad request"
//	@Router			/cbemobile/token [post]
//	@security		BearerAuth
func (m *biller) GenerateBillerToken(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), m.contextTimeout)
	defer cancel()
	reqToken := dto.TokenRequest{}
	if err := c.ShouldBind(&reqToken); err != nil {
		err := errors.ErrBadRequest.Wrap(err, "error binding request")
		m.logger.Error(ctx, "error binding request")
		_ = c.Error(err)
		return
	}
	data, err := m.module.GenerateBillerToken(ctx, reqToken)
	if err != nil {
		_ = c.Error(err)
		return
	}
	response.SendSuccessResponse(c, http.StatusOK, data, nil)
}
