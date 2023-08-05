package routing

import (
	"net/http"
	routing "paymentgateway/internal/glue"
	"paymentgateway/internal/handler/rest"
	"paymentgateway/platform/logger"

	"github.com/gin-gonic/gin"
)

func InitRoute(
	group *gin.RouterGroup,
	webPayment rest.WebPayment,
	log logger.Logger,

) {

	tenantRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "/bank/enat/confirm",
			Handler: webPayment.EnatBankWebPaymentNotification,
			//Domain:  []constant.Domain{constant.Client},
		},
	}
	routing.RegisterRoute(group, tenantRoutes, log)
}
