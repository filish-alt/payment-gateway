package wallet

import (
	"net/http"
	prm "paymentgateway/internal/constant/permission"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/gin-gonic/gin"
)

func InitUserWalletRoute(grp *gin.RouterGroup,
	handler rest.Wallet,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	permissions map[prm.Permissions][]opa.RegisterPermission,
	authMiddleware middleware.AuthMiddleware,
) {
	walletRoutes := []routing.Router{

		{
			Method:  http.MethodPost,
			Handler: handler.Deposit,
			Path:    "/user/deposit",
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.AuthenticatePIN(),
			},
		},
	}

	routing.RegisterRoute(grp, walletRoutes, zapLogger, authDomains)
}
