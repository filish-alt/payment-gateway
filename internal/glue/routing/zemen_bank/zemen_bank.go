package zemenbank

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup,
	handler rest.ZemenBank,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMidd middleware.AuthMiddleware,
) {
	userSubscriptionRoutes := []routing.Router{
		{
			Method:  http.MethodGet,
			Path:    "query/:bill_ref_id",
			Handler: handler.Query,
			Domain:  []state.Domain{authDomains.User}, //Todo: this should be internal later
			Middlewares: []gin.HandlerFunc{
				authMidd.BasicAuth(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "confirm",
			Handler: handler.Confirm,
			Domain:  []state.Domain{authDomains.User}, //Todo: this should be internal later
			Middlewares: []gin.HandlerFunc{
				authMidd.BasicAuth(),
			},
		},
	}
	routing.RegisterRoute(grp.Group("zemen"), userSubscriptionRoutes, zapLogger, authDomains)
}
