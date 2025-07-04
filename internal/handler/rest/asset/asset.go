package asset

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
//	@Summary		Uploads an asset file to the server storage
//	@Description	Uploads an asset file to the server storage
//	@Tags			asset
//	@Accept			multipart/form-data
//	@Produce		json
//	@param			type	formData	string	true	"type"
//	@param			asset	formData	file	true	"asset"
//	@Success		200		{object}	doc.SuccessResponse{data=string,meta_data=interface{}}
//	@Router			/assets [post]
//
// @Router			/merchants/{merchant_id}/assets [post]
// @Router			/system/assets [post]
func (a *asset) UploadAsset(c *gin.Context) {
	var uploadRequest dto.UploadAssetRequest

	ctx, cancel := context.WithTimeout(c.Request.Context(), a.timeout)
	defer cancel()

	err := c.ShouldBind(&uploadRequest)
	if err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		a.log.Error(ctx, "failed to bind asset upload request", zap.Error(err))
		_ = c.Error(err)

		return
	}

	fileName, err := a.asset.UploadAsset(ctx, uploadRequest)
	if err != nil {
		_ = c.Error(err)
		return
	}

	response.SendSuccessResponse(c, http.StatusCreated, fileName, nil)
}
