package merchant

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.Merchant,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
) {
	merchantRoutes := []routing.Router{
		{
			Method:      http.MethodPost,
			Path:        "/merchants",
			Handler:     handler.CreateMerchant,
			Domain:      []state.Domain{authDomains.System, authDomains.Merchant},
			Middlewares: []gin.HandlerFunc{},
		},
		{
			Method:      http.MethodGet,
			Path:        "/merchants/:id",
			Handler:     handler.GetMerchantByID,
			Domain:      []state.Domain{authDomains.System},
			Middlewares: []gin.HandlerFunc{},
		},
		{
			Method:      http.MethodPatch,
			Path:        "/merchants",
			Handler:     handler.UpdateMerchantDetails,
			Domain:      []state.Domain{authDomains.Merchant},
			Middlewares: []gin.HandlerFunc{},
		},
	}
	routing.RegisterRoute(grp, merchantRoutes, zapLogger, authDomains)

}
