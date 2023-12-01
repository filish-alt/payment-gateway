package config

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

func InitRoute(grp *gin.RouterGroup,
	handler rest.Config,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	permissions map[prm.Permissions][]opa.RegisterPermission,
	authMiddleware middleware.AuthMiddleware,
) {
	configRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: handler.AddConfig,
			Path:    "configs",
			Domain: []state.Domain{
				authDomains.System,
			},
			Permission: permissions[prm.AddConfig],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetConfigs,
			Path:    "configs",
			Domain: []state.Domain{
				authDomains.System,
			},
			Permission: permissions[prm.GetConfigs],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
	}

	routing.RegisterRoute(grp, configRoutes, zapLogger, authDomains)
}
