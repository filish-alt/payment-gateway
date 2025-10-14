package product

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
	handler rest.Product,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	productRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: handler.CreateProduct,
			Path:    "products",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.CreateProduct],
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetAllProducts,
			Path:    "products",
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.ListProducts],
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetProductByID,
			Path:    "products/:id",
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetProductDetail],
		},
		{
			Method:  http.MethodPatch,
			Handler: handler.UpdateProduct,
			Path:    "products/:id",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.UpdateProduct],
		},
		{
			Method:  http.MethodGet,
			Path:    "/products/:id/prices",
			Handler: handler.GetProductPricesList,
			Domain:  []state.Domain{authDomains.Internal},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/products/:id/prices",
			Handler: handler.GetProductPricesList,
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Permission: permissions[prm.ListProductPriceList],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:     http.MethodDelete,
			Path:       "/products/:id",
			Handler:    handler.DeleteProduct,
			Domain:     []state.Domain{authDomains.Merchant},
			Permission: permissions[prm.DeleteProduct],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/subscriptions/plans",
			Handler: handler.ListSubscriptionPlans,
			Domain:  []state.Domain{authDomains.User},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
	}

	routing.RegisterRoute(grp, productRoutes, zapLogger, authDomains)
}
