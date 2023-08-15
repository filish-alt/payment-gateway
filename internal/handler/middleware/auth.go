package middleware

import (
	"strings"

	"paymentgateway/internal/constant/errors"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/utils.git"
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
	logger   logit.Logger
	token    platform.Token
	clientID string
}

func InitAuthMiddleware(
	logger logit.Logger,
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
			err := errors.ErrInvalidAccessToken.New("Unauthorized")
			a.logger.Warn(ctx, "invalid token was tried", zap.String("invalid-token", authHeader), zap.Error(err))

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		tokenString := authHeader[len(bearer):]
		valid, claims := a.token.VerifyToken(jwt.SigningMethodPS512, tokenString)
		if !valid {
			err := errors.ErrInvalidAccessToken.New("Unauthorized")
			a.logger.Warn(ctx, "invalid token was tried", zap.String("invalid-token", tokenString), zap.Error(err))

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		// check if token is from this client
		if len(claims.Audience) != 0 {
			if !utils.Contains(a.clientID, claims.Audience) { // if this token is not for us
				// TODO: check scope
				err := errors.ErrInvalidAccessToken.New("Unauthorized")
				a.logger.Warn(ctx, "token didn't have the required scope",
					zap.Any("claims", claims),
					zap.Error(err))

				_ = ctx.Error(err)
				ctx.Abort()

				return
			}
		} else {
			err := errors.ErrInvalidAccessToken.New("Unauthorized")
			a.logger.Warn(ctx, "token without an audience was used!",
				zap.Any("claims", claims),
				zap.Error(err))

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}
		ctx.Next()
	}
}
