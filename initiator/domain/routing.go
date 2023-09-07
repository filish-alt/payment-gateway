package domain

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing/customer"
	"paymentgateway/internal/glue/routing/merchant"
	"paymentgateway/internal/glue/routing/mpesa"
	paymentmethod "paymentgateway/internal/glue/routing/payment_method"
	"paymentgateway/internal/glue/routing/price"
	"paymentgateway/internal/glue/routing/product"
	usersubscription "paymentgateway/internal/glue/routing/user_subscription"
	zemenbank "paymentgateway/internal/glue/routing/zemen_bank"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/platform/token"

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
	tokenmaker token.PassetoMaker,
) {
	authMiddleware := middleware.InitAuthMiddleware(log.Named("auth-middleware"), storage.merchant, tokenmaker)
	docs.SwaggerInfo.Schemes = viper.GetStringSlice("swagger.schemes")
	docs.SwaggerInfo.Host = viper.GetString("swagger.host")
	docs.SwaggerInfo.BasePath = "/v2"
	group.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	usersubscription.InitRoute(
		group,
		handler.userSubscription,
		log.Named("user-subscription-route"),
		authDomains,
		authMiddleware,
	)
	price.InitRoute(
		group,
		handler.priceconfig,
		log.Named("price-config-route"),
		authDomains,
	)
	mpesa.InitRoute(group, handler.mpesa, log.Named("mpesa-route"), authDomains)
	product.InitRoute(group, handler.product, log.Named("product-router"), authDomains)
	merchant.InitRoute(group, handler.merchant, log.Named("merchant-router"), authDomains)
	paymentmethod.InitRoute(group, handler.paymentMethod, log.Named("payment-method-router"), authDomains)
	customer.InitRoute(group, handler.customer, log.Named("customer-router"), authDomains)

	zemenbank.InitRoute(
		group,
		handler.zemenbank,
		log.Named("zemen-bank-route"),
		authDomains,
		authMiddleware,
	)
}
