package routing

import (
	"context"
	"fmt"
	"path"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/handler/middleware"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
	"gorm.io/gorm/utils"
)

type Router struct {
	Method      string
	Path        string
	Handler     gin.HandlerFunc
	Middlewares []gin.HandlerFunc
	Domain      []state.Domain
	Permission  []opa.RegisterPermission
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

			exist := false

			var endpoint string

			switch domain.Name {
			case authDomains.System.Name:
				endpoint = path.Join("system", route.Path)
			case authDomains.Merchant.Name:
				endpoint = path.Join("merchants/:merchant_id", route.Path)
			case authDomains.User.Name:
				endpoint = route.Path
			case authDomains.CheckOut.Name:
				endpoint = path.Join("checkout", route.Path)
			case authDomains.Internal.Name:
				endpoint = path.Join("internal", route.Path)
			case authDomains.Provider.Name:
				endpoint = path.Join("providers", route.Path)

			default:
				zapLogger.Fatal(context.Background(), fmt.Sprintf("Invalid Domain %s Registered on Route", domain))
			}

			if route.Permission != nil {
				for _, permission := range route.Permission {
					if err := permission.Validate(); err != nil {
						err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
						zapLogger.Fatal(context.Background(), "invalid input", zap.Error(err), zap.Any("permission",
							permission))

						return
					}

					if utils.Contains(permission.Domains, string(domain.ID)) {
						exist = true

						//set permission context
						handler = append(handler, middleware.AddPermissionData(permission.Statement))
					}
				}
			}

			if !exist && route.Permission != nil {
				zapLogger.Fatal(
					context.Background(),
					"permission is not set for path: "+
						endpoint+
						" method "+
						route.Method)
			}

			handler = append(handler, middleware.AddDomainAndTenantInfo(domain))
			handler = append(handler, route.Middlewares...)
			handler = append(handler, route.Handler)
			grp.Handle(route.Method, endpoint, handler...)
		}
	}
}
