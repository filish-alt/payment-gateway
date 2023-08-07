package middleware

import (
	"errors"
	erorsc "paymentgateway/internal/constant/errors"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
	"paymentgateway/platform/utils"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"go.uber.org/zap"
)

type AuthMiddleware interface {
	// ExtractsResource(param, resource string) gin.HandlerFunc
	// ExtractFields() gin.HandlerFunc
	// Authorize() gin.HandlerFunc
	Authenticate() gin.HandlerFunc
	// VerifyPin() gin.HandlerFunc
	// InternalBasicAuth() gin.HandlerFunc
}
type authMiddleware struct {
	logger   logger.Logger
	token    platform.Token
	clientID string
}

func InitAuthMiddleware(
	logger logger.Logger,
	token platform.Token,
	clientID string,
) AuthMiddleware {
	return &authMiddleware{
		logger:   logger,
		token:    token,
		clientID: clientID,
	}
}
func (a *authMiddleware) Authenticate() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		bearer := "Bearer "
		authHeader := ctx.GetHeader("Authorization")

		if !strings.HasPrefix(authHeader, bearer) {
			err := erorsc.ErrInvalidAccessToken.Wrap(errors.New("Unauthorized"), "invalid token was tried")
			a.logger.Error(ctx, "invalid token was tried", zap.String("invalid-token", authHeader), zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()
			return
		}

		tokenString := authHeader[len(bearer):]
		valid, claims := a.token.VerifyToken(jwt.SigningMethodPS512, tokenString)
		if !valid {
			err := erorsc.ErrInvalidAccessToken.Wrap(errors.New("Unauthorized"), "invalid token was tried")
			a.logger.Error(ctx, "invalid token was tried", zap.String("invalid-token", tokenString), zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		// check if token is from this client
		if len(claims.Audience) != 0 {
			if !utils.Contains(a.clientID, claims.Audience) { // if this token is not for us
				// TODO: check scope
				err := erorsc.ErrInvalidAccessToken.Wrap(errors.New("Unauthorized"), "token didn't have the required scope")
				a.logger.Error(ctx, "unable to send InitTrans request", zap.Any("claims", claims), zap.Error(err))
				_ = ctx.Error(err)
				ctx.Abort()

				return
			}
		} else {
			err := erorsc.ErrInvalidAccessToken.Wrap(errors.New("Unauthorized"), "token without an audience was used!")
			a.logger.Error(ctx, "token without an audience was used!", zap.Any("claims", claims), zap.Error(err))
			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		// userStatus, err := a.authMiddlewareModules.User.GetUserByID(ctx.Request.Context(), claims.Subject)
		// if err != nil {
		// 	a.logger.Warn(ctx, "error while getting user status",
		// 		zap.Any("claims", claims),
		// 		zap.Error(err))
		// 	_ = ctx.Error(err)
		// 	ctx.Abort()

		// 	return
		// }

		// if userStatus.Status != constant.Active {
		// 	err := errors.ErrInvalidAccessToken.New(
		// 		"Your account has been deactivated, Please activate your account.")
		// 	a.logger.Info(ctx, "user is deactivated!",
		// 		zap.Any("claims", claims),
		// 		zap.Error(err))
		// 	_ = ctx.Error(err)
		// 	ctx.Abort()

		// 	return
		// }
		// ctx.Set("x-user", claims.Subject)
		// ctx.Set("x-user-pin", userStatus.Pin)
		ctx.Next()
	}
}
