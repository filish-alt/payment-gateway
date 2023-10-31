package role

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
	role rest.Role, log logit.Logger,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission, authDomains state.AuthDomains) {
	roleRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "roles",
			Handler: role.CreateRole,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
			},
			Permission: permissions[prm.CreateRole],
			Domain: []state.Domain{
				authDomains.System,
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "roles",
			Handler: role.ListRoles,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.ListRoles],
			Domain: []state.Domain{
				authDomains.System,
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodPatch,
			Path:    "roles/:id",
			Handler: role.UpdateRole,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.UpdateRoles],
			Domain: []state.Domain{
				authDomains.System,
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "roles/:id",
			Handler: role.GetRole,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetRoleDetail],
			Domain: []state.Domain{
				authDomains.System,
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodDelete,
			Path:    "roles/:id",
			Handler: role.DeleteRole,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.DeleteRole],
			Domain: []state.Domain{
				authDomains.System,
				authDomains.Merchant,
			},
		},
	}

	routing.RegisterRoute(group, roleRoutes, log, authDomains)
}
