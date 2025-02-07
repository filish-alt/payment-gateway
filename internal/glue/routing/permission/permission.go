package permission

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
	group *gin.RouterGroup, permission rest.Permission,
	log logit.Logger,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission, authDomains state.AuthDomains) {
	permissionRoutes := []routing.Router{
		{
			Method:     http.MethodGet,
			Path:       "permissions",
			Handler:    permission.GetAllPermissions,
			Permission: permissions[prm.GetAllPermissions],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Domain: []state.Domain{
				authDomains.System,
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "users/permissions",
			Handler: permission.ListDomainPermissions,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
			},
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "users/permissions",
			Handler: permission.GetUserPermissionsWithinTenant,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
			},
			Domain: []state.Domain{
				authDomains.System,
				authDomains.Merchant,
			},
		},
	}

	routing.RegisterRoute(group, permissionRoutes, log, authDomains)
}
