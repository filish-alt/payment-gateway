package deprecated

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
	billerhandler rest.Biller,
	paymenthandler rest.PaymentIntent,
	subscriptionhandler rest.UserSubscription,
	payouthandler rest.PayOut,
	zemenhandler rest.ZemenBank,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
) {
	billerRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: billerhandler.GenerateBillerToken,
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
			Handler: billerhandler.CBEMobileQuery,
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
			Handler: billerhandler.CBEMobilePayment,
			Path:    "cbemobile/payment",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateBiller(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/telebirr/web/callBack/:payment_intent_id",
			Handler: paymenthandler.TelebirrWebPaymentNotification,
			Domain: []state.Domain{
				authDomains.User, //Todo: Update to Internal when ready
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/telebirr/web/payment/callback",
			Handler: paymenthandler.TelebirrWebPaymentNotification,
			Domain: []state.Domain{
				authDomains.User, //Todo: Update to Internal when ready
			},
		},

		{
			Method:  http.MethodPost,
			Path:    "mpesa/validation",
			Handler: paymenthandler.MpesaValidate,
			Domain: []state.Domain{
				authDomains.User, //Todo: Update to Internal when ready
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "mpesa/confirmation",
			Handler: paymenthandler.MpesaConfirm,
			Domain: []state.Domain{
				authDomains.User, //Todo: Update to Internal when ready
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "mpesa/callback/:payment_id",
			Handler: paymenthandler.MpesaCallback,
			Domain: []state.Domain{
				authDomains.User, //Todo: Update to Internal when ready
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "payment-intents/enatbank/confirm",
			Handler: paymenthandler.EnatbankCallBackNotification,
			Domain: []state.Domain{
				authDomains.User, //Todo: Update to Internal when ready
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/create",
			Handler: subscriptionhandler.TeleDDMCreateCallback,
			Domain:  []state.Domain{authDomains.User}, //Todo: update to Internal when ready
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/init",
			Handler: subscriptionhandler.TeleDDMInitTransCallback,
			Domain:  []state.Domain{authDomains.User}, //Todo: update to Internal when ready
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/cancel",
			Handler: subscriptionhandler.TeleDDMCancelSubscriptionCallback,
			Domain: []state.Domain{
				authDomains.User, //Todo: update to Internal when ready
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/enatbank/confirm",
			Handler: subscriptionhandler.EnatbankCallBackNotification,
			Domain:  []state.Domain{authDomains.User}, //Todo: update to Internal when ready
		},
		{
			Method:  http.MethodPost,
			Path:    "/airtime/confirm",
			Handler: subscriptionhandler.AirtimeSubscription,
			Domain: []state.Domain{
				authDomains.User, //Todo: update to Internal when ready
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/payout/callbacks/:id",
			Handler: payouthandler.PayoutCallBack,
			Domain: []state.Domain{
				authDomains.User, //Todo: update to Internal when ready
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/subscriptions/telebirrddm/callbacks/:conversationID/query",
			Handler: subscriptionhandler.TeleDDMQueryCallback,
			Domain:  []state.Domain{authDomains.User}, //Todo: update to Internal when ready
		},
		{
			Method:  http.MethodGet,
			Path:    "query/:bill_ref_id",
			Handler: zemenhandler.Query,
			Domain:  []state.Domain{authDomains.User}, //Todo: update to Internal when ready
			Middlewares: []gin.HandlerFunc{
				authMiddleware.BasicAuth(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "confirm",
			Handler: zemenhandler.Confirm,
			Domain:  []state.Domain{authDomains.User}, //Todo: update to Internal when ready
			Middlewares: []gin.HandlerFunc{
				authMiddleware.BasicAuth(),
			},
		},
	}

	routing.RegisterRoute(grp, billerRoutes, zapLogger, authDomains)
}
