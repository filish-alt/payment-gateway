package middleware

import (
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/argon"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type AuthMiddleware interface {
	BasicAuth() gin.HandlerFunc
	AuthenticateMerchant() gin.HandlerFunc
}
type authMiddleware struct {
	logger   logit.Logger
	merchant storage.Merchant
}

func InitAuthMiddleware(
	logger logit.Logger,
	merchant storage.Merchant,
) AuthMiddleware {
	return &authMiddleware{
		logger:   logger,
		merchant: merchant,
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
		a.logger.Info(
			ctx,
			"successfully extracted service credentials",
			zap.String("service-id", ID),
		)
		serviceID, err := uuid.Parse(ID)
		if err != nil {
			err := errors.ErrInvalidUserInput.Wrap(err, "invalid service id")
			a.logger.Error(ctx, "parse error", zap.Error(err), zap.Any("service-id", ID))
			_ = ctx.Error(err)
			ctx.Abort()
			return
		}

		service, err := a.merchant.GetMerchantByID(ctx, serviceID)
		if err != nil {
			_ = ctx.Error(err)
			ctx.Abort()
			return
		}

		ok, err = argon.ComparePasswordAndHash(secret, service.Secret)
		if err != nil {
			err = errors.ErrAuthError.Wrap(err, "unable to identify third party")
			a.logger.Warn(ctx,
				"unable to identify third party",
				zap.Error(err),
				zap.String("service-id", service.ID.String()),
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
				zap.String("service-id", service.ID.String()),
				zap.String("provided-password", secret),
			)
			_ = ctx.Error(err)
			ctx.Abort()
			return

		}

		switch service.Status {
		case constant.StatusInactive:
			Err := errors.ErrAuthError.New(
				"Your service is not active, Please consult the system administrator to activate your service",
			)
			a.logger.Warn(ctx, "service status is not active", zap.String("service-id", service.ID.String()))
			_ = ctx.Error(Err)
			ctx.Abort()
			return
		case constant.StatusPending:
			Err := errors.ErrAuthError.New(
				"Your service is on pending state, Please consult the system administrator to activate your service",
			)
			a.logger.Warn(ctx, "service status is pending", zap.String("service-id", service.ID.String()))
			_ = ctx.Error(Err)
			ctx.Abort()
			return
		}
		a.logger.Info(
			ctx,
			"service authentication completed",
			zap.Any("service", serviceID),
		)

		ctx.Set("x-service-id", serviceID.String())
		ctx.Next()
	}
}

func (a *authMiddleware) AuthenticateMerchant() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		// TODO: authenticate merchant

		ctx.Set("x-merchant", "j")
	}
}
