package paymentverification

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/nexus.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	manager nexus.NexusManager,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
) {
	merchantRoutes := []routing.Router{
		{
			Method:  http.MethodGet,
			Path:    "payment_verification",
			Handler: manager.ServeHTTPWithGin,
			Domain:  []state.Domain{authDomains.User},
		},
	}
	routing.RegisterRoute(grp, merchantRoutes, zapLogger, authDomains)

}
