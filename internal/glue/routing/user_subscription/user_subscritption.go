package usersubscription

import (
	"net/http"

	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/internal/handler/rest"

	"github.com/gin-gonic/gin"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.UserSubscription,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
) {
	userSubscriptionRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions",
			Handler: handler.CreateUserSubscription,
			Domain:  []state.Domain{authDomains.User},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/:id/checkout",
			Handler: handler.CheckoutSubscription,
			Domain:  []state.Domain{authDomains.User},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/create",
			Handler: handler.TeleDDMCreateCallback,
			Domain:  []state.Domain{authDomains.User},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/init",
			Handler: handler.TeleDDMInitTransCallback,
			Domain:  []state.Domain{authDomains.User},
		},
		{
			Method:  http.MethodPatch,
			Path:    "/subscriptions/:id/cancel",
			Handler: handler.CancelUserSubscription,
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodPatch,
			Path:    "/subscriptions/:id/cancel",
			Handler: handler.CancelUserSubscription,
			Domain: []state.Domain{
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/cancel",
			Handler: handler.TeleDDMCancelSubscriptionCallback,
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/query",
			Handler: handler.TeleDDMQueryCallback,
			Domain:  []state.Domain{authDomains.User},
		},
		{
			Method:      http.MethodGet,
			Path:        "/subscriptions/:id",
			Handler:     handler.GetUserSubscription,
			Domain:      []state.Domain{authDomains.User},
			Middlewares: []gin.HandlerFunc{},
		},

		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/enatbank/confirm",
			Handler: handler.EnatbankCallBackNotification,
			Domain:  []state.Domain{authDomains.User},
		},
		{
			Method:  http.MethodGet,
			Path:    "/subscriptions",
			Handler: handler.GetListOfUserSubscriptions,
			Domain: []state.Domain{
				authDomains.System,
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/subscriptions",
			Handler: handler.GetListOfUserSubscriptions,
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
	}
	routing.RegisterRoute(grp, userSubscriptionRoutes, zapLogger, authDomains)

}
