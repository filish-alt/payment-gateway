package usersubscription

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/platform/logger"

	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.UserSubscription,
	zapLogger logger.Logger,
	authDomains state.AuthDomains,
) {
	userSubscriptionRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions",
			Handler: handler.CreateUserSubscription,
			Domain:  []state.Domain{authDomains.System, authDomains.User},
			// Permission:  permissions[permission.CreateUserSubscription],
			Middlewares: []gin.HandlerFunc{
				// authMiddleware.Authenticate(),
				// authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/:id/checkout",
			Handler: handler.CheckoutSubscription,
			Domain:  []state.Domain{authDomains.System, authDomains.User},
			// Permission:  permissions[permission.CreateUserSubscription],
			Middlewares: []gin.HandlerFunc{
				// authMiddleware.Authenticate(),
				// authMiddleware.Authorize(),
			},
		},
	}
	routing.RegisterRoute(grp, userSubscriptionRoutes, zapLogger, authDomains)

}
