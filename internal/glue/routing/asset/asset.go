package asset

import (
	"net/http"
	prm "paymentgateway/internal/constant/permission"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(
	group *gin.RouterGroup,
	asset rest.Asset,
	logger logit.Logger,
	auth middleware.AuthMiddleware,
	authDomains state.AuthDomains,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	assetGroup := group.Group("assets")
	assetGroup.Static("", "assets")

	assetRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: asset.UploadAsset,
			Middlewares: []gin.HandlerFunc{
				auth.Authenticate(),
				auth.Authorize(),
			},
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Permission: permissions[prm.UploadAsset],
		},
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
