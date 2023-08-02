package middleware

import (
	"errors"
	"paymentgateway/internal/constant/model/dto/platform/errorsp"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
	"paymentgateway/platform/utils"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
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
	errorsp  platform.Errors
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
			err := a.errorsp.WrapError(ctx, a.logger, errorsp.ErrorParams{
				Error:   errors.New("Unauthorized"),
				ErrType: errorsp.ErrInvalidAccessToken,
				Msg:     "invalid token was tried",
				Fields: []zapcore.Field{
					zap.String("invalid-token", authHeader),
				},
			})
			_ = ctx.Error(err)
			ctx.Abort()
			return
		}

		tokenString := authHeader[len(bearer):]
		valid, claims := a.token.VerifyToken(jwt.SigningMethodPS512, tokenString)
		if !valid {
			err := a.errorsp.WrapError(ctx, a.logger, errorsp.ErrorParams{
				Error:   errors.New("Unauthorized"),
				ErrType: errorsp.ErrInvalidAccessToken,
				Msg:     "invalid token was tried",
				Fields: []zapcore.Field{
					zap.String("invalid-token", tokenString),
				},
			})

			_ = ctx.Error(err)
			ctx.Abort()

			return
		}

		// check if token is from this client
		if len(claims.Audience) != 0 {
			if !utils.Contains(a.clientID, claims.Audience) { // if this token is not for us
				// TODO: check scope
				err := a.errorsp.WrapError(ctx, a.logger, errorsp.ErrorParams{
					Error:   errors.New("Unauthorized"),
					ErrType: errorsp.ErrInvalidAccessToken,
					Msg:     "token didn't have the required scope",
					Fields: []zapcore.Field{
						zap.Any("claims", claims),
					},
				})
				_ = ctx.Error(err)
				ctx.Abort()

				return
			}
		} else {
			err := a.errorsp.WrapError(ctx, a.logger, errorsp.ErrorParams{
				Error:   errors.New("Unauthorized"),
				ErrType: errorsp.ErrInvalidAccessToken,
				Msg:     "token without an audience was used!",
				Fields: []zapcore.Field{
					zap.Any("claims", claims),
				},
			})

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
