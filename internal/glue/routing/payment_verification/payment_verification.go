package paymentverification

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/middleware"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/nexus.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	manager nexus.NexusManager,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
) {
	merchantRoutes := []routing.Router{
		{
			Method:  http.MethodGet,
			Path:    "payment_verification/:id",
			Handler: manager.ServeHTTPWithGin,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AddPaymentVerificationID(),
			},
			Domain: []state.Domain{authDomains.CheckOut},
		},
	}
	routing.RegisterRoute(grp, merchantRoutes, zapLogger, authDomains)

}
