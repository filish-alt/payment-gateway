package payout

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(grp *gin.RouterGroup, payout rest.PayOut, log logit.Logger, authDomains state.AuthDomains,
) {
	payoutRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "/payout/callbacks/:id",
			Handler: payout.PayoutCallBack,
			Domain: []state.Domain{
				authDomains.User, // ToDo: Update to Internal when ready
			},
		},
	}
	routing.RegisterRoute(grp, payoutRoutes, log, authDomains)
}
