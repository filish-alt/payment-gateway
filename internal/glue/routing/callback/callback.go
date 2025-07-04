package callback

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
	handler rest.Callback,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	callbackRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "callbacks/:callback_id/trigger",
			Handler: handler.TriggerCallback,
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.TriggerCallback],
		},
		{
			Method:  http.MethodGet,
			Path:    "callbacks",
			Handler: handler.GetCallbackList,
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetCallbackList],
		},
		{
			Method:  http.MethodGet,
			Path:    "callbacks",
			Handler: handler.GetCallbackList,
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "callback-histories",
			Handler: handler.GetCallbackHistoryList,
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetCallbackHistoryList],
		},
		{
			Method:  http.MethodGet,
			Path:    "callback-histories",
			Handler: handler.GetCallbackHistoryList,
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
	}
	routing.RegisterRoute(grp, callbackRoutes, zapLogger, authDomains)
}
