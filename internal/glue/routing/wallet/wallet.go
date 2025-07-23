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

func InitRoute(grp *gin.RouterGroup,
	handler rest.Wallet,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	permissions map[prm.Permissions][]opa.RegisterPermission,
	authMiddleware middleware.AuthMiddleware,
) {
	walletRoutes := []routing.Router{

		{
			Method:  http.MethodPost,
			Handler: handler.CreateGigWallet,
			Path:    "gig-wallets",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.CreateGigWallet],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},

		{
			Method:  http.MethodPost,
			Handler: handler.CreateGigWallet,
			Path:    "gig-wallets",
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetWallet,
			Path:    "wallets/:id",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.GetWallet],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetWallet,
			Path:    "/merchants/:merchant_id/wallets/:id",
			Domain: []state.Domain{
				authDomains.System,
			},
			Permission: permissions[prm.GetWallet],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetWallet,
			Path:    "wallets/:id",
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetWallet,
			Path:    "wallets/:id",
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodPatch,
			Handler: handler.UpdateWallet,
			Path:    "wallets/:id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.UpdateWallet],
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetMerchantWallets,
			Path:    "wallets",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetMerchantWallets],
			Domain: []state.Domain{
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodDelete,
			Handler: handler.DeleteMerchantWallets,
			Path:    "wallets/:id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.DeleteWallet],
			Domain: []state.Domain{
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodDelete,
			Handler: handler.DeleteMerchantWallets,
			Path:    "wallets/:id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
			Domain: []state.Domain{
				authDomains.Internal,
			},
		},
		{
			Method:  http.MethodPut,
			Handler: handler.UpdateQRCode,
			Path:    "qr-codes/:id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.UpdateQRCode],
			Domain: []state.Domain{
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodPut,
			Handler: handler.UpdateQRCode,
			Path:    "qr-codes/:id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
			Domain: []state.Domain{
				authDomains.Internal,
			},
		},
		{
			Method:  http.MethodDelete,
			Handler: handler.DeleteQRCode,
			Path:    "qr-codes/:id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.DeleteQRCode],
			Domain: []state.Domain{
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodDelete,
			Handler: handler.DeleteQRCode,
			Path:    "qr-codes/:id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
			Domain: []state.Domain{
				authDomains.Internal,
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetMerchantWallets,
			Path:    "/merchants/:merchant_id/wallets",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetMerchantWallets],
			Domain: []state.Domain{
				authDomains.System,
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetMerchantWallets,
			Path:    "/wallets",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
			Domain: []state.Domain{
				authDomains.Internal,
			},
		},
		{
			Method:  http.MethodPost,
			Handler: handler.CreateQRCode,
			Path:    "/qr-codes",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.CreateQRCode],
			Domain: []state.Domain{
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodPost,
			Handler: handler.CreateQRCode,
			Path:    "/qr-codes",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
			Domain: []state.Domain{
				authDomains.Internal,
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.ProcessQRCode,
			Path:    "/qr-codes/:qr_data/process",
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetQRCodeDetail,
			Path:    "/qr-codes/:qr_data",
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
		{
			Method:  http.MethodPost,
			Handler: handler.QRPayment,
			Path:    "/qr-codes/:qr_data/pay",
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
		{
			Method:  http.MethodPost,
			Handler: handler.ValidateDiscountRedemption,
			Path:    "/qr-codes/:qr_data/discounts/validate",
			Domain: []state.Domain{
				authDomains.CheckOut,
			},
		},
		{
			Method:  http.MethodPost,
			Handler: handler.TransferBalance,
			Path:    "/wallets/transfer",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.WalletTransfer],
			Domain: []state.Domain{
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodPost,
			Handler: handler.TransferBalance,
			Path:    "/wallets/transfer",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
			Domain: []state.Domain{
				authDomains.Internal,
			},
		},
	}

	routing.RegisterRoute(grp, walletRoutes, zapLogger, authDomains)
}
