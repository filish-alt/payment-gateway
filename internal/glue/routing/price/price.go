package price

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
	handler rest.PriceConfig,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	priceRoute := []routing.Router{
		{
			Method:     http.MethodPost,
			Path:       "products/:product_id/prices",
			Handler:    handler.CreatePriceConfig,
			Domain:     []state.Domain{authDomains.Merchant},
			Permission: permissions[prm.CreatePriceConfig],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:     http.MethodDelete,
			Path:       "prices/:id",
			Handler:    handler.DeletePriceConfig,
			Domain:     []state.Domain{authDomains.Merchant},
			Permission: permissions[prm.DeletePriceConfig],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodPatch,
			Path:    "prices/:id",
			Handler: handler.UpdatePriceConfig,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Domain:     []state.Domain{authDomains.Merchant},
			Permission: permissions[prm.UpdatePriceConfig],
		},
	}
	routing.RegisterRoute(grp, priceRoute, zapLogger, authDomains)

}
