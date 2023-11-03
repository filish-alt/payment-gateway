package middleware

import (
	"context"
	"paymentgateway/internal/constant"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func GinLogger(log logit.Logger) gin.HandlerFunc {
	return func(ctx *gin.Context) {
		start := time.Now()
		path := ctx.Request.URL.Path
		query := ctx.Request.URL.RawQuery
		id := uuid.New().String()
		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey("x-request-id"), id,
			),
		)

		ctx.Request = ctx.Request.WithContext(
			context.WithValue(
				ctx.Request.Context(), constant.ContextKey("request-start-time"), start,
			),
		)

		ctx.Next()

		end := time.Now()
		latency := end.Sub(start)
		fields := []zapcore.Field{
			zap.Int("status", ctx.Writer.Status()),
			zap.String("method", ctx.Request.Method),
			zap.String("path", path),
			zap.String("query", query),
			zap.String("ip", ctx.ClientIP()),
			zap.String("user-agent", ctx.Request.UserAgent()),
			zap.Int64("request-latency", latency.Milliseconds()),
		}
		log.Info(ctx.Request.Context(), "GIN", fields...)
	}
}
