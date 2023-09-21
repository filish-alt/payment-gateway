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
	"strings"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type AuthMiddleware interface {
	BasicAuth() gin.HandlerFunc
	AuthenticateMerchant() gin.HandlerFunc
}
type authMiddleware struct {
	logger   logit.Logger
	merchant storage.Merchant
	maker    token.PassetoMaker
	biller   map[constant.PaymentProvider]state.Biller
}

func InitAuthMiddleware(
	logger logit.Logger,
	merchant storage.Merchant,
	maker token.PassetoMaker,
	biller map[constant.PaymentProvider]state.Biller,
) AuthMiddleware {
	return &authMiddleware{
		logger:   logger,
		merchant: merchant,
		maker:    maker,
		biller:   biller,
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
			ppbc = a.biller[constant.PaymentProvider(strings.ToLower(constant.Zemen))]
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
				ctx.Request.Context(), constant.ContextKey("x-tenant"), tenant,
			),
		)

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey("x-domain"), domain.Name,
			),
		)
	}
}
