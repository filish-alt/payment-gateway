package currency

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.Currency,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
) {
	currencyRoutes := []routing.Router{
		{
			Method:      http.MethodGet,
			Path:        "/currencies",
			Handler:     handler.GetAllCurrencies,
			Domain:      []state.Domain{authDomains.System, authDomains.Merchant, authDomains.User},
			Middlewares: []gin.HandlerFunc{},
		},
	}
	routing.RegisterRoute(grp, currencyRoutes, zapLogger, authDomains)

}
