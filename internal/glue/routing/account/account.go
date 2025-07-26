package account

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
	handler rest.Account,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	permissions map[prm.Permissions][]opa.RegisterPermission,
	authMiddleware middleware.AuthMiddleware,
) {
	accountRoutes := []routing.Router{
		{
			Method:  http.MethodGet,
			Handler: handler.GetAccountDetails,
			Path:    "accounts",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.ViewDashboardOverview],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetAccountDetails,
			Path:    "accounts",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetTransactionsList,
			Path:    "transactions",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.ViewDashboardOverview],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetTransactionsList,
			Path:    "/merchants/:merchant_id/transactions",
			Domain: []state.Domain{
				authDomains.System,
			},
			Permission: permissions[prm.ViewDashboardOverview],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
	}

	routing.RegisterRoute(grp, accountRoutes, zapLogger, authDomains)
}
