package biller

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
	handler rest.Biller,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	billerRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: handler.GenerateBillerToken,
			Path:    "cbemobile/token",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateThirdParty(),
			},
		},
		{
			Method:  http.MethodPost,
			Handler: handler.CBEMobileQuery,
			Path:    "cbemobile/query",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateBiller(),
			},
		},
		{
			Method:  http.MethodPost,
			Handler: handler.CBEMobilePayment,
			Path:    "cbemobile/payment",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateBiller(),
			},
		},
	}

	routing.RegisterRoute(grp, billerRoutes, zapLogger, authDomains)
}
