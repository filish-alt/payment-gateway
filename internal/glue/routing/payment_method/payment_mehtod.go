package paymentmethod

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.PaymentMethod,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
) {
	merchantRoutes := []routing.Router{
		{
			Method:      http.MethodPost,
			Path:        "/methods",
			Handler:     handler.GetAllPaymentMethods,
			Domain:      []state.Domain{authDomains.System, authDomains.Merchant, authDomains.User},
			Middlewares: []gin.HandlerFunc{},
		},
	}
	routing.RegisterRoute(grp, merchantRoutes, zapLogger, authDomains)

}
