package paymentintent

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
	handler rest.PaymentIntent,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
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
	}
	routing.RegisterRoute(grp, merchantRoutes, zapLogger, authDomains)

}
