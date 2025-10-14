package domain

import (
	"context"
	"paymentgateway/initiator/foundation"
	"paymentgateway/initiator/platform"
	"paymentgateway/internal/constant"
	perm "paymentgateway/internal/constant/permission"

	stateDto "paymentgateway/internal/constant/state"
	"paymentgateway/internal/glue/routing/account"
	"paymentgateway/internal/glue/routing/activitylog"
	"paymentgateway/internal/glue/routing/asset"
	"paymentgateway/internal/glue/routing/auth"
	"paymentgateway/internal/glue/routing/bill_share"
	"paymentgateway/internal/glue/routing/biller"
	"paymentgateway/internal/glue/routing/callback"
	"paymentgateway/internal/glue/routing/config"
	"paymentgateway/internal/glue/routing/currency"
	"paymentgateway/internal/glue/routing/customer"
	"paymentgateway/internal/glue/routing/deprecated"
	"paymentgateway/internal/glue/routing/discount"
	"paymentgateway/internal/glue/routing/merchant"
	paymentprovider "paymentgateway/internal/glue/routing/paymentProvider"
	paymentintent "paymentgateway/internal/glue/routing/payment_intent"
	paymentmethod "paymentgateway/internal/glue/routing/payment_method"
	paymentrequest "paymentgateway/internal/glue/routing/payment_request"
	paymentverification "paymentgateway/internal/glue/routing/payment_verification"
	"paymentgateway/internal/glue/routing/paymentlink"
	"paymentgateway/internal/glue/routing/payout"
	"paymentgateway/internal/glue/routing/permission"
	"paymentgateway/internal/glue/routing/price"
	"paymentgateway/internal/glue/routing/product"
	"paymentgateway/internal/glue/routing/role"
	"paymentgateway/internal/glue/routing/transfer"
	"paymentgateway/internal/glue/routing/user"
	usersubscription "paymentgateway/internal/glue/routing/user_subscription"
	"paymentgateway/internal/glue/routing/wallet"
	zemenbank "paymentgateway/internal/glue/routing/zemen_bank"
	"paymentgateway/internal/handler/middleware"
	"paymentgateway/platform/token"

	"paymentgateway/docs"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/nexus.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/gin-gonic/gin"
	"github.com/spf13/viper"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
	"go.uber.org/zap"
)

func InitRouter(
	group *gin.RouterGroup,
	deprecatedGroup *gin.RouterGroup,
	handler Handler,
	module Module,
	storage PersistenceLayer,
	log logit.Logger,
	state foundation.State,
	tokenmaker token.Maker,
	platformLayer platform.Layer,
	wsManager nexus.NexusManager,
) {
	authMiddleware := middleware.InitAuthMiddleware(
		log.Named("auth-middleware"),
		storage.merchant,
		storage.Users,
		storage.UserSubscription,
		tokenmaker,
		platformLayer.Opa,
		map[constant.PaymentProvider]stateDto.Biller{
			constant.Zemen: state.Zemen.Biller,
		},
		state.SSOConfig.ClientID,
		storage.PaymentIntent,
		state.AuthConfig,
		module.Auth,
	)

	permissions := perm.GetPermissions(state.AuthDomains)

	docs.SwaggerInfo.Schemes = viper.GetStringSlice("swagger.schemes")
	docs.SwaggerInfo.Host = viper.GetString("swagger.host")
	docs.SwaggerInfo.BasePath = "/api/v2"

	group.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	usersubscription.InitRoute(
		group,
		handler.userSubscription,
		log.Named("user-subscription-route"),
		state.AuthDomains,
		authMiddleware,
		permissions,
	)
	price.InitRoute(
		group,
		handler.priceconfig,
		log.Named("price-config-route"),
		state.AuthDomains,
		authMiddleware,
		permissions,
	)
	product.InitRoute(group, handler.product, log.Named("product-router"),
		state.AuthDomains, authMiddleware, permissions)
	paymentlink.InitRoute(group, handler.paymentLink, handler.ephemeralQR, log.Named("pament-link-router"),
		state.AuthDomains, authMiddleware, permissions)
	merchant.InitRoute(group, handler.merchant, log.Named("merchant-router"),
		state.AuthDomains, authMiddleware, permissions)
	paymentmethod.InitRoute(group, handler.paymentMethod, log.Named("payment-method-router"), state.AuthDomains)
	customer.InitRoute(group,
		handler.customer,
		log.Named("customer-router"),
		state.AuthDomains,
		permissions,
		authMiddleware,
	)

	zemenbank.InitRoute(
		group,
		handler.zemenbank,
		log.Named("zemen-bank-route"),
		state.AuthDomains,
		authMiddleware,
	)
	currency.InitRoute(group, handler.currency, log.Named("currency-route"), state.AuthDomains)
	payout.InitRoute(
		group,
		handler.payout,
		log.Named("payout-route"),
		state.AuthDomains,
	)
	auth.InitRoute(group, handler.Auth, log.Named("auth-route"), state.AuthDomains, authMiddleware)
	discount.InitRoute(group, handler.Discount, log.Named("discount-route"),
		state.AuthDomains, authMiddleware, permissions)
	permission.InitRoute(group, handler.Permission, log.Named("permission-route"),
		authMiddleware, permissions, state.AuthDomains)

	role.InitRoute(group, handler.role, log.Named("role-route"), authMiddleware, permissions, state.AuthDomains)
	user.InitRoute(group, handler.user, log.Named("user-route"), authMiddleware, permissions, state.AuthDomains)
	paymentverification.InitRoute(group, wsManager,
		log.Named("paymentverification"), state.AuthDomains, authMiddleware)
	paymentintent.InitRoute(group, handler.paymentintent,
		log.Named("payment-intent-routes"), state.AuthDomains, authMiddleware, permissions)

	asset.InitRoute(group, handler.asset, log.Named("asset-routes"), authMiddleware, state.AuthDomains, permissions)
	paymentprovider.InitRoute(group, handler.paymentProvider,
		log.Named("paymentProvider-config-routing"), state.AuthDomains, permissions)
	transfer.InitRoute(group,
		handler.transfer,
		log.Named("transfer-routes"),
		state.AuthDomains,
		authMiddleware,
		permissions)
	config.InitRoute(group, handler.config,
		log.Named("config-routes"),
		state.AuthDomains,
		permissions,
		authMiddleware)
	biller.InitRoute(group, handler.biller, log.Named("biller-routes"),
		state.AuthDomains, authMiddleware)
	account.InitRoute(group, handler.account, log.Named("account-routes"), state.AuthDomains, permissions, authMiddleware)
	wallet.InitRoute(group, handler.wallet, log.Named("wallet-routes"), state.AuthDomains, permissions, authMiddleware)
	callback.InitRoute(group, handler.callback,
		log.Named("callback-routes"),
		state.AuthDomains,
		authMiddleware,
		permissions)
	deprecated.InitRoute(deprecatedGroup, handler.biller, handler.paymentintent,
		handler.userSubscription, handler.payout, handler.zemenbank, log.Named("deprecated-routes"),
		state.AuthDomains, authMiddleware)

	activitylog.InitRoute(group, handler.activityLog, log.Named("activity-log"),
		state.AuthDomains, permissions, authMiddleware)

	bill_share.InitRoute(group,
		handler.billShare,
		handler.userEphemeralQR,
		log.Named("bill-sharing"),
		state.AuthDomains,
		authMiddleware)

	paymentrequest.InitRoute(group,
		handler.paymentRequest,
		log.Named("payment-request"),
		state.AuthDomains,
		authMiddleware)

	// register permissions
	var x []opa.RegisterPermission
	for _, v := range permissions {
		x = append(x, v...)
	}

	if err := platformLayer.Opa.BulkCreatePermission(context.Background(), x); err != nil {
		log.Fatal(context.Background(), "unable to register permissions", zap.Error(err))
	}
}
