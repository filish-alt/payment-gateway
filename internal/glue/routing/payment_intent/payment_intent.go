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
				authDomains.User,
			},
		},

		{
			Method:  http.MethodPost,
			Path:    "payment-intents/:id/confirm",
			Handler: handler.ConfirmPaymentIntent,
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "payment-intents/:id",
			Handler: handler.GetPaymentIntentDetailByID,
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetPaymentIntentsDetail],
		},
		{
			Method:  http.MethodGet,
			Path:    "payment-intents",
			Handler: handler.GetPaymentList,
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetpaymentList],
		},

		{
			Method:  http.MethodPost,
			Path:    "payment-intents/:id/validate-customer",
			Handler: handler.ValidateCustomer,
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/telebirr/web/CallBack/:payment_intent_id",
			Handler: handler.TelebirrWebPaymentNotification,
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "payment-intents/enatbank/confirm",
			Handler: handler.EnatbankCallBackNotification,
			Domain: []state.Domain{
				authDomains.User,
			},
		},
	}
	routing.RegisterRoute(grp, merchantRoutes, zapLogger, authDomains)

}

//grp.POST("/v1/notifyUrl/:outTradeNo", webPayment.WebPaymentNotification)
