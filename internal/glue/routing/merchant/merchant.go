package merchant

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
	handler rest.Merchant,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
	permissions map[prm.Permissions][]opa.RegisterPermission,
) {
	merchantRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "/merchants",
			Handler: handler.CreateMerchant,
			Domain:  []state.Domain{authDomains.System},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.CreateMerchant],
		},
		{
			Method:  http.MethodGet,
			Path:    "/merchants",
			Handler: handler.GetListOfMerchants,
			Domain:  []state.Domain{authDomains.System},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetListOfMerchants],
		},
		{
			Method:  http.MethodGet,
			Path:    "/merchants/:merchant_id",
			Handler: handler.GetMerchant,
			Domain:  []state.Domain{authDomains.System},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetMerchantDetail],
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetMerchant,
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetMerchantDetail],
		},
		{
			Method:  http.MethodGet,
			Path:    "/merchant_detail",
			Handler: handler.GetMerchant,
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/tin_number/:tin_number",
			Handler: handler.GetMerchantByTinNumber,
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GetMerchantDetailByTinNumber],
		},
		{
			Method:  http.MethodGet,
			Path:    "/merchants/tin_number/:tin_number",
			Handler: handler.GetMerchantByTinNumber,
			Domain: []state.Domain{
				authDomains.Internal,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "/merchants/code/:merchant_code",
			Handler: handler.GetMerchantByCode,
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
		},
		{
			Method:  http.MethodPatch,
			Handler: handler.UpdateMerchantDetails,
			Domain:  []state.Domain{authDomains.Merchant},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.ExtractFields(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.UpdateMerchant],
		},
		{
			Method:  http.MethodPatch,
			Handler: handler.UpdateMerchantDetails,
			Domain:  []state.Domain{authDomains.System},
			Path:    "/merchants/:merchant_id",
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.ExtractFields(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.UpdateMerchantSystem],
		},
		{
			Method:  http.MethodPost,
			Handler: handler.AddMerchantBankAccountAccount,
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Path:       "accounts",
			Permission: permissions[prm.AddMerchantBankAccount],
		},
		{
			Method:  http.MethodPatch,
			Handler: handler.UpdateMerchantBankAccount,
			Domain:  []state.Domain{authDomains.Merchant},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Path:       "accounts/:id",
			Permission: permissions[prm.UpdateMerchantBankAccount],
		},
		{
			Method:  http.MethodPost,
			Path:    "/merchants",
			Handler: handler.MerchantSelfRegister,
			Domain:  []state.Domain{authDomains.User},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/merchants/:merchant_id/users/:user_id/roles",
			Handler: handler.AssignAdminRole,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.AssignAdminRole],
			Domain: []state.Domain{
				authDomains.System,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/create_partner_merchant",
			Handler: handler.CreatePartnerMerchant,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.AuthenticateMerchant(),
			},
			Domain: []state.Domain{
				authDomains.Internal,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/create_partner_merchant",
			Handler: handler.CreatePartnerMerchant,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.CreatePartnerMerchant],
			Domain: []state.Domain{
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodPatch,
			Path:    "/approve_partnership/:partnership_id",
			Handler: handler.ApprovePartnership,
			Domain:  []state.Domain{authDomains.Merchant},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.ApprovePartnership],
		},
		{
			Method:  http.MethodPost,
			Path:    "/generate_key",
			Handler: handler.GenerateMerchantKey,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.GenerateMerchantKey],
			Domain: []state.Domain{
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodDelete,
			Path:    "/revoke-key",
			Handler: handler.RevokeMerchantKey,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
			Permission: permissions[prm.RevokeMerchantKey],
			Domain: []state.Domain{
				authDomains.Merchant,
			},
		},
		{
			Method:  http.MethodPost,
			Handler: handler.GenerateMerchantPaymentKey,
			Path:    "/payment-methods/:payment_method_id/generate_key",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.GenerateMerchantPaymentKey],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetMerchantKeysList,
			Path:    "/merchant_keys",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.ListMerchantKeys],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodGet,
			Handler: handler.GetMerchantPaymentKeysList,
			Path:    "/merchant_payment_keys",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.ListMerchantPaymentKeys],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodDelete,
			Handler: handler.DeleteMerchantKey,
			Path:    "/merchant_keys/:id",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.DeleteMerchantKey],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
		{
			Method:  http.MethodDelete,
			Handler: handler.DeleteMerchantPaymentKey,
			Path:    "/merchant_payment_keys/:id",
			Domain: []state.Domain{
				authDomains.Merchant,
			},
			Permission: permissions[prm.DeleteMerchantPaymentKey],
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.Authorize(),
			},
		},
	}
	routing.RegisterRoute(grp, merchantRoutes, zapLogger, authDomains)
}
