package paymentlink

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/internal/handler/rest"

	prm "paymentgateway/internal/constant/permission"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.PaymentLink,
	ephemeralQRHandler rest.EphemeralQR,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	// Payment Link routes
	paymentlinkRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: handler.CreatePaymentLink,
			Path:    "payment-links",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.CreatePaymentLink],
		},
		{
			Method:  http.MethodGet,
			Path:    "payment-links/id/:id",
			Handler: handler.GetPaymentLinkByID,
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetPaymentLink],
		},
		{
			Method:  http.MethodGet,
			Path:    "payment-links",
			Handler: handler.GetPaymentLinksByMerchant,
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.ListPaymentLinks],
		},
		{
			Method:  http.MethodPut,
			Path:    "payment-links/:id",
			Handler: handler.UpdatePaymentLink,
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.UpdatePaymentLink],
		},
		{
			Method:  http.MethodGet,
			Path:    "payment-links/:code",
			Handler: handler.GetPaymentLinkByShortCode,
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "payment-links/:code/initiate",
			Handler: handler.InitiatePaymentFromLink,
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
	}

	// Ephemeral QR routes
	ephemeralQRRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: ephemeralQRHandler.GenerateEphemeralQR,
			Path:    "ephemeral-qr",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.CreateEphemeralQR],
		},
		{
			Method:  http.MethodGet,
			Path:    "ephemeral-qr/:qr_id",
			Handler: ephemeralQRHandler.ScanEphemeralQR,
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "ephemeral-qr/pay",
			Handler: ephemeralQRHandler.ProcessEphemeralQRPayment,
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
	}

	// Register all routes
	allRoutes := append(paymentlinkRoutes, ephemeralQRRoutes...)
	routing.RegisterRoute(grp, allRoutes, zapLogger, authDomains)
}
