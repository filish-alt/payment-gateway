package biller

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.Biller,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
) {
	billerRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: handler.GenerateBillerToken,
			Path:    "cbemobile/token",
			Domain: []state.Domain{
				authDomains.User, //ToDo: Update to Internal when ready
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
				authDomains.User, //ToDo: Update to Internal when ready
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
				authDomains.User, //ToDo: Update to Internal when ready
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateBiller(),
			},
		},
	}

	routing.RegisterRoute(grp, billerRoutes, zapLogger, authDomains)
}
