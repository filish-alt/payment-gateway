package discount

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
	handler rest.Discount,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	discountRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: handler.CreateDiscount,
			Path:    "discounts",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.CreateDiscount],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodPost,
			Handler: handler.CreateDiscount,
			Path:    "discounts",
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodPatch,
			Handler: handler.ValidateDiscount,
			Path:    "discounts/validate",
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
		{
			Method:  http.MethodPatch,
			Handler: handler.DiscountCodeExists,
			Path:    "discounts/exists/:discount_code",
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodPatch,
			Handler: handler.DiscountCodeExists,
			Path:    "discounts/exists/:discount_code",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.CheckDiscountCodeExists],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetDiscountListByCodes,
			Path:    "discounts/:discount_code",
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Permission: permissions[prm.ListDiscounts],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetDiscountListByCodes,
			Path:    "discounts/:discount_code",
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetDiscountCodesList,
			Path:    "discounts",
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Permission: permissions[prm.ListDiscounts],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetDiscountCodesList,
			Path:    "discounts",
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodPatch,
			Handler: handler.UpdateDiscount,
			Path:    "discounts/:id",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.UpdateDiscount],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodPatch,
			Handler: handler.UpdateDiscount,
			Path:    "discounts/:id",
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetDiscountByID,
			Path:    "discount/:id",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.GetDiscount],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetDiscountByID,
			Path:    "discount/:id",
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetDiscountByID,
			Path:    "merchants/merchant_id/discount/:id",
			Domain: []state.Domain{
				authDomains.System,
			},
			Permission: permissions[prm.GetDiscount],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetDiscountByID,
			Path:    "merchants/merchant_id/discount/:id",
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
	}

	routing.RegisterRoute(grp, discountRoutes, zapLogger, authDomains)
}
