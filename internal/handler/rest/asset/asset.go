package asset

import (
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

type asset struct {
	log     logit.Logger
	asset   module.Asset
	timeout time.Duration
}

func Init(log logit.Logger, assetModule module.Asset, timeout time.Duration) rest.Asset {
	return &asset{
		log:     log,
		asset:   assetModule,
		timeout: timeout,
	}
}

// UploadAsset uploads an asset file to the server storage
//
//	@Summary		uploads an asset file to the server storage
//	@Description	uploads an asset file to the server storage
//	@Tags			asset
//	@Accept			mpfd
//	@Produce		json
//	@param			type	body		string	true	"type"
//	@param			asset	body		string	true	"asset"
//	@Success		200		{object}	doc.SuccessResponse{data=string,meta_data=interface{}}
//	@Router			/assets [post]
func (a *asset) UploadAsset(ctx *gin.Context) {
	var uploadRequest dto.UploadAssetRequest

	err := ctx.ShouldBind(&uploadRequest)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		a.log.Info(ctx, "failed to bind asset upload request", zap.Error(err))
		_ = ctx.Error(err)

		return
	}

	fileName, err := a.asset.UploadAsset(ctx, uploadRequest)
	if err != nil {
		_ = ctx.Error(err)
		return
	}

	response.SendSuccessResponse(ctx, http.StatusCreated, fileName, nil)
}
