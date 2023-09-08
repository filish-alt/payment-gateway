package customer

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.Customer,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
) {
	customerRoutes := []routing.Router{
		{
			Method:  http.MethodGet,
			Handler: handler.GetAllCustomers,
			Path:    "customers",
			Domain: []state.Domain{
				authDomains.Merchant,
				authDomains.System,
			},
			Middlewares: []gin.HandlerFunc{},
		},
	}

	routing.RegisterRoute(grp, customerRoutes, zapLogger, authDomains)
}
