package registerroute

import (
	"context"
	"fmt"
	"path"
	"paymentgateway/internal/constant"
	"paymentgateway/platform/logger"

	"github.com/gin-gonic/gin"
)

type Router struct {
	Method      string
	Path        string
	Handler     gin.HandlerFunc
	Middlewares []gin.HandlerFunc
	Domain      []constant.Domain
}

func RegisterRoute(
	grp *gin.RouterGroup,
	routes []Router,
	zapLogger logger.Logger,
) {
	for _, route := range routes {
		for _, domain := range route.Domain {
			var handler []gin.HandlerFunc

			var endpoint string

			switch domain {
			case constant.Client:
				endpoint = path.Join(string(constant.Client), route.Path)

			default:
				zapLogger.Fatal(context.Background(), fmt.Sprintf("Invalid Domain %s Registered on Route", domain))
			}

			handler = append(handler, route.Middlewares...)
			handler = append(handler, route.Handler)
			grp.Handle(route.Method, endpoint, handler...)
		}
	}
}

// use this format to initiate routing

// func InitRoute(
// 	group *gin.RouterGroup,
// 	auth rest.Auth,
// 	log logger.Logger,
// 	//authMiddleware middleware.AuthMiddleware,

// ) {

// 	userRoutes := []registerroute.Router{
// 		{
// 			Method:  http.MethodPost,
// 			Path:    "/auth/token",
// 			Handler: auth.Auth,
// 			// Middlewares: []gin.HandlerFunc{
// 			// 	authMiddleware.ClientBasicAuth(),
// 			// },
// 			Domain: []constant.Domain{constant.Client},
// 		},
// 	}
// 	registerroute.RegisterRoute(group, userRoutes, log)
// }
