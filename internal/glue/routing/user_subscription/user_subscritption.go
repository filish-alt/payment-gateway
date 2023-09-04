package usersubscription

import (
	"net/http"

	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/rest"

	"github.com/gin-gonic/gin"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.UserSubscription,
	zapLogger logit.Logger,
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
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/create",
			Handler: handler.TeleDDMCreateCallback,
			Domain:  []state.Domain{authDomains.System, authDomains.User},
			// Permission:  permissions[permission.CreateUserSubscription],
			Middlewares: []gin.HandlerFunc{
				// authMiddleware.Authenticate(),
				// authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/init",
			Handler: handler.TeleDDMInitTransCallback,
			Domain:  []state.Domain{authDomains.System, authDomains.User},
			// Permission:  permissions[permission.CreateUserSubscription],
			Middlewares: []gin.HandlerFunc{
				// authMiddleware.Authenticate(),
				// authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodPatch,
			Path:    "/subscriptions/:id/cancel",
			Handler: handler.CancelUserSubscriptionByUser,
			Domain:  []state.Domain{authDomains.System, authDomains.User},
			// Permission:  permissions[permission.CreateUserSubscription],
			Middlewares: []gin.HandlerFunc{
				// authMiddleware.Authenticate(),
				// authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/cancel",
			Handler: handler.TeleDDMCancelSubscriptionCallback,
			Domain:  []state.Domain{authDomains.System, authDomains.User},
			// Permission:  permissions[permission.CreateUserSubscription],
			Middlewares: []gin.HandlerFunc{
				// authMiddleware.Authenticate(),
				// authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/query",
			Handler: handler.TeleDDMQueryCallback,
			Domain:  []state.Domain{authDomains.System, authDomains.User},
			// Permission:  permissions[permission.CreateUserSubscription],
			Middlewares: []gin.HandlerFunc{
				// authMiddleware.Authenticate(),
				// authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/subscriptions/:id",
			Handler: handler.GetUserSubscription,
			Domain:  []state.Domain{authDomains.User},
			// Permission:  permissions[permission.CreateUserSubscription],
			Middlewares: []gin.HandlerFunc{
				// authMiddleware.Authenticate(),
				// authMiddleware.Authorize(),
			},
		},

		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/enatbank/confirm",
			Handler: handler.EnatbankCallBackNotification,
			Domain:  []state.Domain{authDomains.System, authDomains.User},
			// Permission:  permissions[permission.CreateUserSubscription],
			Middlewares: []gin.HandlerFunc{
				// authMiddleware.Authenticate(),
				// authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/subscriptions",
			Handler: handler.GetListOfUserSubscriptions,
			Domain:  []state.Domain{authDomains.System, authDomains.Merchant},
			// Permission:  permissions[permission.CreateUserSubscription],
			Middlewares: []gin.HandlerFunc{
				// authMiddleware.Authenticate(),
				// authMiddleware.Authorize(),
			},
		},
	}
	routing.RegisterRoute(grp, userSubscriptionRoutes, zapLogger, authDomains)

}
