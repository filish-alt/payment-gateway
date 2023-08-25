package domain

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/mpesa"
	usersubscription "paymentgateway/internal/glue/routing/user_subscription"
	zemenbank "paymentgateway/internal/glue/routing/zemen_bank"
	"paymentgateway/internal/handler/middleware"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/swag/example/basic/docs"
)

func InitRouter(
	group *gin.RouterGroup,
	handler Handler,
	storage PersistenceLayer,
	log logit.Logger,
	authDomains state.AuthDomains,
) {
	authmiddleware := middleware.InitAuthMiddleware(log.Named("auth-middleware"), storage.merchant)
	docs.SwaggerInfo.Schemes = viper.GetStringSlice("swagger.schemes")
	docs.SwaggerInfo.Host = viper.GetString("swagger.host")
	docs.SwaggerInfo.BasePath = "/v2"
	group.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	usersubscription.InitRoute(
		group,
		handler.userSubscription,
		log.Named("user-subscription-route"),
		authDomains,
	)
	mpesa.InitRoute(group, handler.mpesa, log.Named("mpesa-route"), authDomains)

	zemenbank.InitRoute(
		group,
		handler.zemenbank,
		log.Named("zemen-bank-route"),
		authDomains,
		authmiddleware,
	)
}
