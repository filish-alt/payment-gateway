package customer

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
	handler rest.Customer,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	permissions map[prm.Permissions][]opa.RegisterPermission,
	authMiddleware middleware.AuthMiddleware,
) {
	customerRoutes := []routing.Router{
		{
			Method:  http.MethodGet,
			Handler: handler.GetAllCustomers,
			Path:    "customers",
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Permission: permissions[prm.ListCustomers],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetAllCustomers,
			Path:    "customers",
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetActiveSubscribersMetrics,
			Path:    "/customers/active-subscribers-metrics",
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
			Handler: handler.GetIncomingCustomerMetrics,
			Path:    "/customers/incoming-metrics",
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
			Handler: handler.GetTopSpendingCustomers,
			Path:    "/customers/top-spenders",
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
			Handler: handler.GetCustomerTransactionsListFromAccounting,
			Path:    "/customers/transactions",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
	}

	routing.RegisterRoute(grp, customerRoutes, zapLogger, authDomains)
}
