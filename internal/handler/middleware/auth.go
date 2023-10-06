package middleware

import (
	"context"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/argon"
	"paymentgateway/platform/token"
	"paymentgateway/platform/utils"
	"reflect"
	"strings"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/opa.git"
	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/gofrs/uuid"
	"go.uber.org/zap"
)

type AuthMiddleware interface {
	BasicAuth() gin.HandlerFunc
	AuthenticateMerchant() gin.HandlerFunc
	Authorize() gin.HandlerFunc
	ExtractsResource(param, resource string) gin.HandlerFunc
	ExtractFields() gin.HandlerFunc
}
type authMiddleware struct {
	logger   logit.Logger
	merchant storage.Merchant
	maker    token.PassetoMaker
	opa      opa.Client
	biller   map[constant.PaymentProvider]state.Biller
}

func InitAuthMiddleware(
	logger logit.Logger,
	merchant storage.Merchant,
	maker token.PassetoMaker,
	opa opa.Client,
	biller map[constant.PaymentProvider]state.Biller,
) AuthMiddleware {
	return &authMiddleware{
		logger:   logger,
		merchant: merchant,
		maker:    maker,
		biller:   biller,
		opa:      opa,
	}
}
func (a *authMiddleware) BasicAuth() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		ID, secret, ok := ctx.Request.BasicAuth()
		if !ok {
			err := errors.ErrInternalServerError.Wrap(nil, "could not extract service credentials")
			a.logger.Error(ctx, "extract error", zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()
			return
		}

		ppbc := state.Biller{}
		if strings.Contains(ctx.Request.URL.Path, strings.ToLower(constant.Zemen)) {
			ppbc = a.biller[constant.PaymentProvider(constant.Zemen)]
		}

		if ID != ppbc.Username {
			err := errors.ErrAuthError.New("not able to identify the third-party")
			a.logger.Warn(ctx,
				"not able to identify the third-party",
				zap.Error(err),
				zap.String("payment-provider-id", ID),
			)

			_ = ctx.Error(err)
			ctx.Abort()
			return
		}

		ok, err := argon.ComparePasswordAndHash(secret, ppbc.Password)
		if err != nil {
			err = errors.ErrAuthError.Wrap(err, "unable to identify third party")
			a.logger.Warn(ctx,
				"unable to identify third party",
				zap.Error(err),
				zap.String("payment-provider-id", ID),
				zap.String("provided-password", secret),
			)
			_ = ctx.Error(err)
			ctx.Abort()
			return

		}

		if !ok {
			err = errors.ErrAuthError.New("unauthorized_service")
			a.logger.Warn(ctx,
				"unauthorized_service",
				zap.Error(err),
				zap.String("payment-provider-id", ID),
				zap.String("provided-password", secret),
			)
			_ = ctx.Error(err)
			ctx.Abort()
			return

		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey("x-payment-provider"), ppbc,
			),
		)
		ctx.Next()
	}
}

func (a *authMiddleware) AuthenticateMerchant() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// TODO: authenticate merchant
		authorizationHeader := ctx.GetHeader(constant.AuthorizationHeaderkey)
		if len(authorizationHeader) == 0 {
			err := errors.ErrAuthError.New("authorization Header is not provided")
			a.logger.Error(ctx, "authorization Header is not provided")
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}
		fmt.Printf("authorization payload:%s", authorizationHeader)
		fields := strings.Fields(authorizationHeader)
		if len(fields) < 2 {
			err := errors.ErrAuthError.New("invalid authorization header format")
			a.logger.Error(ctx, "invalid authorization header format")
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}
		authorizationType := fields[0]
		if authorizationType != constant.AuthorizationTypeBearer {
			err := errors.ErrAuthError.New(fmt.Sprintf("unsupported authorization type: %s", authorizationType))
			a.logger.Error(ctx, fmt.Sprintf("unsupported authorization type: %s", authorizationType), zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}
		accessToken := fields[1]
		payload, err := a.maker.VerifyPasetoToken(accessToken)
		if payload == nil {
			a.logger.Error(ctx, "the payload is nil", zap.Error(err))
			_ = ctx.Error(errors.ErrAuthError.New("the payload is nil"))
			ctx.Abort()

			return
		}
		if err != nil {
			err = errors.ErrAuthError.Wrap(err, "unsupported authorization type")
			a.logger.Error(ctx, "unsupported authorization type", zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}
		merchantKey, err := a.merchant.GetMerchantKeyByMerchantID(ctx, payload.MerchantID)
		if err != nil {
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}
		if merchantKey.TokenID != payload.TokenID {
			err := errors.ErrAuthError.New("merchant unauthorized")
			a.logger.Error(ctx, "merchant unauthorized", zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}
		if merchantKey.Merchant.Status != constant.StatusActive {
			err := errors.ErrInvalidAccessToken.New(
				fmt.Sprintf(
					"unable to proced with the request, merchant status is %v",
					merchantKey.Merchant.Status))
			a.logger.Info(ctx, fmt.Sprintf(
				"unable to proced with the request, merchant status is %v",
				merchantKey.Merchant.Status),
				zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()
			return
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey("x-merchant"), merchantKey.Merchant,
			),
		)

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey(constant.AuthorizationPayloadKey), payload,
			),
		)

		ctx.Next()
	}
}

func AddDomainAndTenantInfo(domain state.Domain) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		var tenant string
		if domain.Name == string(constant.Merchant) {
			tenant = ctx.Param("merchant_id")
		} else {
			tenant = domain.Name
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				context.WithValue(
					ctx.Request.Context(), constant.ContextKey("x-tenant"), tenant,
				),
				constant.ContextKey("x-domain"), domain.Name),
		)

	}
}

func (a *authMiddleware) Authorize() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		request := utils.GetAuthParameters(ctx.Request.Context())

		if err := request.Validate(); err != nil {
			err := errors.ErrInvalidUserInput.Wrap(err, "invalid permission parameter")
			a.logger.Info(ctx, "invalid input", zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		allow, err := a.opa.Authorize(ctx, request)
		if err != nil {
			Err := errors.ErrAcessError.Wrap(err, "Access denied")
			a.logger.Error(ctx, "error while authorizing the user",
				zap.Error(err),
				zap.String("user-id", ctx.GetString("x-user")))
			_ = ctx.Error(Err)
			ctx.Abort()

			return
		}

		if !allow {
			Err := errors.ErrAcessError.Wrap(err, "Access denied")
			a.logger.Info(ctx, "access denied",
				zap.Error(err),
				zap.String("user-id", ctx.GetString("x-user")))
			_ = ctx.Error(Err)
			ctx.Abort()

			return
		}

		ctx.Next()
	}
}

func AddPermissionData(statement opa.Statement) gin.HandlerFunc {
	fmt.Println(statement.Action, statement.Resource)
	return func(ctx *gin.Context) {
		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				context.WithValue(
					ctx.Request.Context(),
					constant.ContextKey("x-action"),
					statement.Action,
				),
				constant.ContextKey("x-resource"),
				statement.Resource,
			),
		)
	}
}

// ExtractsResource fetches required resource field specified by param and resource parameters.
// It sets the fetched value to gin context with x-subject key
//
//nolint:revive //to be used in the future for resource authorization
func (a *authMiddleware) ExtractsResource(param, resource string) gin.HandlerFunc {
	return func(ctx *gin.Context) {

		var owner uuid.UUID
		//resource to be searched for
		switch resource {
		case "payment":
			// payment, err := a..Account.GetPayment(ctx, ctx.Param(param))
			// if err != nil {
			// 	_ = ctx.Error(err)
			// 	ctx.Abort()
			// 	return
			// }
			// owner = payment.UserID
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey("x-resource"), strings.Replace(
					ctx.Request.Context().Value("x-resource").(string),
					"${username}", owner.String(),
					1,
				),
			),
		)

		ctx.Next()
	}
}

func (a *authMiddleware) ExtractFields() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		var input map[string]interface{}

		err := ctx.ShouldBindBodyWith(&input, binding.JSON)
		if err != nil {
			err := errors.ErrInvalidUserInput.Wrap(err, "unable to bind input")
			a.logger.Info(ctx, "unable to bind input", zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()
			return
		}
		var keys []string
		r := reflect.ValueOf(input)

		iter := r.MapRange()
		for iter.Next() {
			keys = append(keys, fmt.Sprint(iter.Key()))
		}
		if len(keys) == 0 {
			keys = append(keys, "*")
		}

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(),
				constant.ContextKey("fields"),
				keys,
			),
		)

		ctx.Next()
	}
}
