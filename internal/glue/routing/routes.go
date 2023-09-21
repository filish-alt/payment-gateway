package routing

import (
	"context"
	"fmt"
	"path"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/handler/middleware"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
)

type Router struct {
	Method      string
	Path        string
	Handler     gin.HandlerFunc
	Middlewares []gin.HandlerFunc
	Domain      []state.Domain
}

func RegisterRoute(
	grp *gin.RouterGroup,
	routes []Router,
	zapLogger logit.Logger,
	authDomains state.AuthDomains,
) {
	for _, route := range routes {
		for _, domain := range route.Domain {
			var handler []gin.HandlerFunc

			var endpoint string

			switch domain.Name {
			case authDomains.System.Name:
				endpoint = path.Join("system", route.Path)
			case authDomains.Merchant.Name:
				endpoint = path.Join("merchants/:merchant_id", route.Path)
			case authDomains.User.Name:
				endpoint = route.Path

			default:
				zapLogger.Fatal(context.Background(), fmt.Sprintf("Invalid Domain %s Registered on Route", domain))
			}

			handler = append(handler, middleware.AddDomainAndTenantInfo(domain))
			handler = append(handler, route.Middlewares...)
			handler = append(handler, route.Handler)
			grp.Handle(route.Method, endpoint, handler...)
		}
	}
}
