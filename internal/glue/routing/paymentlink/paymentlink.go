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
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	paymentlinkRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: handler.CreatePaymentLink,
			Path:    "paymentlink",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.CreatePaymentLink],
		},
	}

	routing.RegisterRoute(grp, paymentlinkRoutes, zapLogger, authDomains)
}
