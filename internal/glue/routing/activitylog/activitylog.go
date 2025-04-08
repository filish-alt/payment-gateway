package activitylog

import (
	"net/http"
	"paymentgateway/internal/constant/permission"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.ActivityLog,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	permissions map[permission.Permissions][]opa.RegisterPermission,
	authMiddleware middleware.AuthMiddleware,
) {
	customerRoutes := []routing.Router{
		{
			Method:  http.MethodGet,
			Handler: handler.GetActivityLogList,
			Path:    "activity-log",
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Permission: permissions[permission.ListActivityLogs],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
	}

	routing.RegisterRoute(grp, customerRoutes, zapLogger, authDomains)
}
