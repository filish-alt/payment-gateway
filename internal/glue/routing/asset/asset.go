package asset

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(
	group *gin.RouterGroup,
	asset rest.Asset,
	logger logit.Logger,
	auth middleware.AuthMiddleware,
	authDomains state.AuthDomains,
) {
	assetGroup := group.Group("assets")
	assetGroup.Static("", "assets")

	assetRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: asset.UploadAsset,
			Middlewares: []gin.HandlerFunc{
				auth.Authenticate(),
			},
			Domain: []state.Domain{
				authDomains.User,
			},
		},
	}

	routing.RegisterRoute(assetGroup, assetRoutes, logger, authDomains)
}
