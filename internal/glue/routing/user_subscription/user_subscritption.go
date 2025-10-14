package usersubscription

import (
	"net/http"

	prm "paymentgateway/internal/constant/permission"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/internal/handler/rest"

	"github.com/gin-gonic/gin"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.UserSubscription,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	userSubscriptionRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions",
			Handler: handler.CreateUserSubscription,
			Domain:  []state.Domain{authDomains.Internal},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/:id/checkout",
			Handler: handler.CheckoutSubscription,
			Domain:  []state.Domain{authDomains.Internal},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/:id/checkout",
			Handler: handler.CheckoutSubscription,
			Domain:  []state.Domain{authDomains.CheckOut},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/:id/checkout",
			Handler: handler.CheckoutSubscription,
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.AuthenticatePIN(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/create",
			Handler: handler.TeleDDMCreateCallback,
			Domain:  []state.Domain{authDomains.Provider},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/init",
			Handler: handler.TeleDDMInitTransCallback,
			Domain:  []state.Domain{authDomains.Provider},
		},
		{
			Method:  http.MethodPatch,
			Path:    "/subscriptions/:id/cancel",
			Handler: handler.CancelUserSubscription,
			Domain: []state.Domain{
				authDomains.Internal,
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
			Permission: permissions[prm.CancelUserSubscription],
		},
		{
			Method:  http.MethodPatch,
			Path:    "/subscriptions/:id/cancel",
			Handler: handler.CancelUserSubscription,
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/cancel",
			Handler: handler.TeleDDMCancelSubscriptionCallback,
			Domain: []state.Domain{
				authDomains.Provider,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/query",
			Handler: handler.TeleDDMQueryCallback,
			Domain:  []state.Domain{authDomains.Provider},
		},
		{
			Method:  http.MethodGet,
			Path:    "/subscriptions/:id",
			Handler: handler.GetUserSubscription,
			Domain:  []state.Domain{authDomains.Internal},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/subscriptions/:id",
			Handler: handler.GetUserSubscription,
			Domain:  []state.Domain{authDomains.CheckOut},
		},
		{
			Method:     http.MethodGet,
			Path:       "/subscriptions/:id",
			Handler:    handler.GetUserSubscription,
			Domain:     []state.Domain{authDomains.Merchant},
			Permission: permissions[prm.GetSubscriptions],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/enatbank/confirm",
			Handler: handler.EnatbankCallBackNotification,
			Domain:  []state.Domain{authDomains.Provider},
		},
		{
			Method:  http.MethodGet,
			Path:    "/subscriptions",
			Handler: handler.GetListOfUserSubscriptions,
			Domain: []state.Domain{
				authDomains.System,
				authDomains.Merchant,
			},
			Permission: permissions[prm.ListSubscriptions],
		},
		{
			Method:  http.MethodGet,
			Path:    "/subscriptions",
			Handler: handler.GetListOfUserSubscriptions,
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/subscriptions",
			Handler: handler.GetListOfCustomerSubscriptions,
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/airtime/confirm",
			Handler: handler.AirtimeSubscription,
			Domain: []state.Domain{
				authDomains.Provider,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/in-app",
			Handler: handler.CreateInAppSubscription,
			Domain:  []state.Domain{authDomains.User},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
	}
	routing.RegisterRoute(grp, userSubscriptionRoutes, zapLogger, authDomains)
}
