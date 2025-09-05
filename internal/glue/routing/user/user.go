package user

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
	user rest.User,
	log logit.Logger,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission, authDomains state.AuthDomains) {
	roleRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "users/:id/roles",
			Handler: user.AssignRole,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.AssignRole],
			Domain: []state.Domain{
				authDomains.System,
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodPatch,
			Path:    "users/:id/roles",
			Handler: user.RevokeRole,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.RevokeRole],
			Domain: []state.Domain{
				authDomains.System,
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "users",
			Handler: user.GetUsers,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetUsers],
			Domain:     []state.Domain{authDomains.Merchant, authDomains.System},
		},
		{
			Method:  http.MethodGet,
			Path:    "users/phone/:phone",
			Handler: user.GetUserByPhone,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetUserByPhone],
			Domain:     []state.Domain{authDomains.System, authDomains.Merchant},
		},
		{
			Method:  http.MethodGet,
			Path:    "users/phone/:phone",
			Handler: user.GetUserByPhone,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
			Domain: []state.Domain{authDomains.User},
		},
		{
			Method:  http.MethodPost,
			Path:    "users/invite-users",
			Handler: user.InviteUser,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.InviteUser],
			Domain:     []state.Domain{authDomains.Merchant},
		},
	}

	routing.RegisterRoute(group, roleRoutes, log, authDomains)
}
