package auth

import (
	"net/http"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/internal/handler/rest"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

func InitRoute(
	group *gin.RouterGroup,
	auth rest.Auth,
	log logit.Logger,
	authDomains state.AuthDomains,
	authMiddleware middleware.AuthMiddleware,
) {
	authGroup := group.Group("auth")
	authRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "token",
			Handler: auth.Token,
			Domain: []state.Domain{
				authDomains.User,
				authDomains.Merchant,
				authDomains.System,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "set-pin",
			Handler: auth.SetPin,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
			},
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "forget-pin",
			Handler: auth.ForgetPin,
			Domain: []state.Domain{
				authDomains.User,
			},
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "verify-pin",
			Handler: auth.VerifyPin,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
			},
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "reset-pin",
			Handler: auth.ResetPin,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "reset-pin/confirm",
			Handler: auth.ConfirmResetPin,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
			},
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		{
			Method:  http.MethodGet,
			Path:    "status",
			Handler: auth.GetUserSecurityStatus,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
			},
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		// {
		// 	Method:  http.MethodPost,
		// 	Path:    "/biometric/enroll",
		// 	Handler: auth.EnrollBiometricDevice,
		// 	Middlewares: []gin.HandlerFunc{
		// 		authMiddleware.Authenticate(),
		// 	},
		// 	Domain: []state.Domain{
		// 		authDomains.User,
		// 	},
		// },
		// {
		// 	Method:  http.MethodPost,
		// 	Path:    "/biometric/challenge",
		// 	Handler: auth.GenerateLoginChallenge,
		// 	Middlewares: []gin.HandlerFunc{
		// 		authMiddleware.Authenticate(),
		// 	},
		// 	Domain: []state.Domain{
		// 		authDomains.User,
		// 	},
		// },
		// {
		// 	Method:  http.MethodPost,
		// 	Path:    "/biometric/verify",
		// 	Handler: auth.VerifyBiometricLogin,
		// 	Middlewares: []gin.HandlerFunc{
		// 		authMiddleware.Authenticate(),
		// 	},
		// 	Domain: []state.Domain{
		// 		authDomains.User,
		// 	},
		// },
		{
			Method:  http.MethodPost,
			Path:    "/biometric/authenticate/begin",
			Handler: auth.BeginBiometricAuthentication,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/biometric/register/finish",
			Handler: auth.FinishBiometricRegistration,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/biometric/authenticate/begin",
			Handler: auth.BeginBiometricAuthentication,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
			Domain: []state.Domain{
				authDomains.User,
			},
		},
		{
			Method:  http.MethodPost,
			Path:    "/biometric/authenticate/finish",
			Handler: auth.FinishBiometricAuthentication,
			Middlewares: []gin.HandlerFunc{
				authMiddleware.Authenticate(),
				authMiddleware.SessionTimeoutCheck(),
			},
			Domain: []state.Domain{
				authDomains.User,
			},
		},
	}
	routing.RegisterRoute(authGroup, authRoutes, log, authDomains)
}
