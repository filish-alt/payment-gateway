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
	_ middleware.AuthMiddleware, authDomains state.AuthDomains) {
	authGroup := group.Group("auth")
	authRoutes := []routing.Router{
		{
			Method:  http.MethodPost,
			Path:    "token",
			Handler: auth.Token,
			//Middlewares: ,
			Domain: []state.Domain{
				authDomains.User,
			},
		},
	}

	routing.RegisterRoute(authGroup, authRoutes, log, authDomains)
}
