package paymentintent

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
	handler rest.PaymentIntent,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	merchantRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "payment-intents",
			Handler: handler.InitPaymentIntent,
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.CreatePaymentIntents],
		},
		{
			Method:  http.MethodPost,
			Path:    "payment-intents",
			Handler: handler.InitPaymentIntent,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
			Domain: []state.Domain{
				authDomains.Internal,
			},
		},

		{
			Method:  http.MethodPost,
			Path:    "payment-intents/:id/confirm",
			Handler: handler.ConfirmPaymentIntent,
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "payment-intents/:id/confirm",
			Handler: handler.ConfirmPaymentIntent,
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "payment-intents/:id/confirm",
			Handler: handler.ConfirmPaymentIntent,
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.AuthenticatePIN(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "payment-intents/:id",
			Handler: handler.GetPaymentIntentDetailByID,
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetPaymentIntentsDetail],
		},
		{
			Method:  http.MethodGet,
			Path:    "payment-intents/:id",
			Handler: handler.GetPaymentIntentDetailByID,
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "payment-intents/:id",
			Handler: handler.GetPaymentIntentDetailByID,
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "payment-intents",
			Handler: handler.GetPaymentList,
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetPaymentList],
		},
		{
			Method:  http.MethodGet,
			Path:    "payment-intents",
			Handler: handler.GetPaymentList,
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "payment-intents/:id/validate-customer",
			Handler: handler.ValidateCustomer,
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/telebirr/web/callBack/:payment_intent_id",
			Handler: handler.TelebirrWebPaymentNotification,
			Domain: []state.Domain{
				authDomains.Provider,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/telebirr/web/payment/callback",
			Handler: handler.TelebirrWebPaymentNotification,
			Domain: []state.Domain{
				authDomains.Provider,
			},
		},

		{
			Method:  http.MethodPost,
			Path:    "mpesa/validation",
			Handler: handler.MpesaValidate,
			Domain: []state.Domain{
				authDomains.Provider,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "mpesa/confirmation",
			Handler: handler.MpesaConfirm,
			Domain: []state.Domain{
				authDomains.Provider,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "mpesa/callback/:payment_id",
			Handler: handler.MpesaCallback,
			Domain: []state.Domain{
				authDomains.Provider,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "payment-intents/enatbank/confirm",
			Handler: handler.EnatbankCallBackNotification,
			Domain: []state.Domain{
				authDomains.Provider,
			},
		},

		{
			Method:  http.MethodGet,
			Path:    "transactions/summary",
			Handler: handler.GetTransactionSummary,
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.ViewDashboardOverview],
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetPaymentTypeSummaryByMerchant,
			Path:    "/payments/summary",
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
			Path:    "split-bill/summary",
			Handler: handler.GetSplitDashboard,
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.ViewDashboardOverview],
		},
		{
			Method:  http.MethodPost,
			Path:    "/callback",
			Handler: handler.CallBack,
			Domain: []state.Domain{
				authDomains.Provider,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/ussdpush/callback",
			Handler: handler.USSDPushCallbackNotification,
			Domain: []state.Domain{
				authDomains.Provider,
			},
		},
		{
			Method:  http.MethodPost,
			Handler: handler.Deposit,
			Path:    "/deposit",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/payment-intents/awashbank/confirm",
			Handler: handler.AwashbankCallBackNotification,
			Domain: []state.Domain{
				authDomains.Provider,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/payment-intents",
			Handler: handler.InitPaymentIntentForUser,
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/users/transactions",
			Handler: handler.ListPaymentIntentsWithDetails,
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/list/transactions",
			Handler: handler.ListPaymentIntentsWithDetailsMerchant,
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.ListPaymentIntentsWithDetailsMerchant],
		},
		{
			Method:  http.MethodGet,
			Path:     "/list/transactions",
			Handler: handler.ListPaymentIntentsWithDetailsMerchant,
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
	}

	routing.RegisterRoute(grp, merchantRoutes, zapLogger, authDomains)
}
