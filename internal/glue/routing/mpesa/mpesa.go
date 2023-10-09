package mpesa

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup, mpesa rest.MPesa, log logit.Logger, authDomains state.AuthDomains,
) {
	usersRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "validation",
			Handler: mpesa.Validate,
			Domain: []state.Domain{
				authDomains.User,
			},
			UnAuthorize: true,
		},
		{
			Method:  http.MethodPost,
			Path:    "confirmation",
			Handler: mpesa.Confirm,
			Domain: []state.Domain{
				authDomains.User,
			},
			UnAuthorize: true,
		},
		{
			Method:  http.MethodPost,
			Path:    "callback",
			Handler: mpesa.Callback,
			Domain: []state.Domain{
				authDomains.User,
			},
			UnAuthorize: true,
		},
	}
	routing.RegisterRoute(grp.Group("mpesa"), usersRoutes, log, authDomains)
}
