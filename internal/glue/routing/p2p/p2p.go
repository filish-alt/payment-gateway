package p2p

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
	handler rest.P2P,
	userEphemeralQRHandler rest.UserEphemeralQR,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
) {
	p2pRoutes := []routing.Router{
		// Create bill share
		{
			Method:  http.MethodPost,
			Handler: handler.CreateBillShare,
			Path:    "bill-shares",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Get bill share by ID
		{
			Method:  http.MethodGet,
			Handler: handler.GetBillShare,
			Path:    "bill-shares/:id",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Update bill share
		{
			Method:  http.MethodPatch,
			Handler: handler.UpdateBillShare,
			Path:    "bill-shares/:id",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Delete bill share
		{
			Method:  http.MethodDelete,
			Handler: handler.DeleteBillShare,
			Path:    "bill-shares/:id",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Pay bill share
		{
			Method:  http.MethodPost,
			Handler: handler.PayBillShare,
			Path:    "bill-shares/:id/pay",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// List payer bill shares (created by authenticated user)
		{
			Method:  http.MethodGet,
			Handler: handler.ListPayerBillShares,
			Path:    "bill-shares",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Get user bill share requests (as participant)
		{
			Method:  http.MethodGet,
			Handler: handler.GetUserBillShareRequests,
			Path:    "bill-shares/requests",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Cancel bill share (by payer)
		{
			Method:  http.MethodPost,
			Handler: handler.CancelBillShare,
			Path:    "bill-shares/:id/cancel",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Decline bill share request (by participant)
		{
			Method:  http.MethodPost,
			Handler: handler.DeclineBillShareRequest,
			Path:    "bill-shares/:id/decline",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},

		// Money Request (P2P) Routes

		// Create money request
		{
			Method:  http.MethodPost,
			Handler: handler.CreateMoneyRequest,
			Path:    "money-requests",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// List user money requests
		{
			Method:  http.MethodGet,
			Handler: handler.ListUserMoneyRequests,
			Path:    "money-requests",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Get money request by ID
		{
			Method:  http.MethodGet,
			Handler: handler.GetMoneyRequest,
			Path:    "money-requests/:id",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		// Decline money request
		{
			Method:  http.MethodPost,
			Handler: handler.DeclineMoneyRequest,
			Path:    "money-requests/:id/decline",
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
			Handler: handler.CancelMoneyRequest,
			Path:    "money-requests/:id/cancel",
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
			Handler: handler.InitiateUserP2PPayment,
			Path:    "p2p/pay",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
	}
	// User Ephemeral QR routes
	userEphemeralQRRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: userEphemeralQRHandler.GenerateUserEphemeralQR,
			Path:    "/ephemeral-qr",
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
			Path:    "ephemeral-qr/:qr_id",
			Handler: userEphemeralQRHandler.ScanUserEphemeralQR,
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
			Path:    "ephemeral-qr/pay",
			Handler: userEphemeralQRHandler.ProcessUserEphemeralQRPayment,
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
	}

	p2pRoutes = append(p2pRoutes, userEphemeralQRRoutes...)
	routing.RegisterRoute(grp, p2pRoutes, zapLogger, authDomains)
}
