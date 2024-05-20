package paymentprovider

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
	handler rest.PaymentProvider,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	merchantRoutes := []routing.Router{
		{
			Method:     http.MethodPost,
			Path:       "payment_methods/:payment_method_id/config",
			Handler:    handler.CreatePaymentProvider,
			Domain:     []state.Domain{authDomains.Merchant},
			Permission: permissions[prm.CreatePriceConfig],
		},
	}
	routing.RegisterRoute(grp, merchantRoutes, zapLogger, authDomains)

}
