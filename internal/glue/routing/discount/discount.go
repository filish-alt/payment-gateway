package discount

import (
	"net/http"
	prm "paymentgateway/internal/constant/permission"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.Discount,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	discountRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Handler: handler.CreateDiscount,
			Path:    "discount",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission:  permissions[prm.CreateDiscount],
			Middlewares: []gin.HandlerFunc{},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetDiscountlist,
			Path:    "discounts",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.ListDiscounts],
		},
	}

	routing.RegisterRoute(grp, discountRoutes, zapLogger, authDomains)
}
