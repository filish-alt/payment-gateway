package payment_request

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
	handler rest.PaymentRequest,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
) {
	paymentRequestRoutes := []routing.Router{
		// Create payment request
		{
			Method:  http.MethodPost,
			Handler: handler.CreatePaymentRequest,
			Path:    "payment-requests",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// List payment requests
		{
			Method:  http.MethodGet,
			Handler: handler.ListPaymentRequests,
			Path:    "payment-requests",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Get payment request by ID
		{
			Method:  http.MethodGet,
			Handler: handler.GetPaymentRequest,
			Path:    "payment-requests/:id",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Accept payment request
		{
			Method:  http.MethodPost,
			Handler: handler.AcceptPaymentRequest,
			Path:    "payment-requests/:id/accept",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Decline payment request
		{
			Method:  http.MethodPost,
			Handler: handler.DeclinePaymentRequest,
			Path:    "payment-requests/:id/decline",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Cancel payment request
		{
			Method:  http.MethodPost,
			Handler: handler.CancelPaymentRequest,
			Path:    "payment-requests/:id/cancel",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
	}

	routing.RegisterRoute(grp, paymentRequestRoutes, zapLogger, authDomains)
}