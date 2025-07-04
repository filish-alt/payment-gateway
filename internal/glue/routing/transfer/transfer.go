package transfer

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

func InitRoute(grp *gin.RouterGroup,
	transfer rest.Transfer,
	log logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	transferRoutes := []routing.Router{
		{
			Path:    "transfers",
			Method:  http.MethodPost,
			Handler: transfer.CreateTransfer,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.InitiateTransferRequest],
		},
		{
			Path:    "transfers",
			Method:  http.MethodPost,
			Handler: transfer.CreateTransfer,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
			Domain: []state.Domain{
				authDomains.Internal,
			},
		},
		{
			Path:    "transfers/:id",
			Method:  http.MethodPatch,
			Handler: transfer.ConfirmTransfer,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.InitiateTransferRequest],
		},
		{
			Path:    "transfers/:id",
			Method:  http.MethodPatch,
			Handler: transfer.ConfirmTransfer,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
			Domain: []state.Domain{
				authDomains.Internal,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/transfers/callbacks/:id",
			Handler: transfer.PayoutCallBack,
			Domain: []state.Domain{
				authDomains.User, //ToDo: this should be internal domain later
			},
		},
	}

	routing.RegisterRoute(grp, transferRoutes, log, authDomains)
}
