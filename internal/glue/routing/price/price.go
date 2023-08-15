package price

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.PriceConfig,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
) {
	priceRoute := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "/prices",
			Handler: handler.CreatePriceConfig,
			Domain:  []state.Domain{authDomains.System, authDomains.Merchant},
			// Permission:  permissions[permission.CreateUserSubscription],
			Middlewares: []gin.HandlerFunc{
				// authMiddleware.Authenticate(),
				// authMiddleware.Authorize(),
			},
		},
	}
	routing.RegisterRoute(grp, priceRoute, zapLogger, authDomains)

}
