package domain

import (
	"paymentgateway/internal/constant/state"
	usersubscription "paymentgateway/internal/glue/routing/user_subscription"
	"paymentgateway/platform/logger"

	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"github.com/swaggo/swag/example/basic/docs"
)

func InitRouter(
	group *gin.RouterGroup,
	handler Handler,
	module Module,
	log logger.Logger,
	authDomains state.AuthDomains,
) {

	docs.SwaggerInfo.Schemes = viper.GetStringSlice("swagger.schemes")
	docs.SwaggerInfo.Host = viper.GetString("swagger.host")
	docs.SwaggerInfo.BasePath = "/v2"
	group.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	usersubscription.InitRoute(
		group,
		handler.userSubscription,
		log.Named("User Subscription Route"),
		authDomains,
	)
}
