package middleware

import (
	"github.com/gin-gonic/gin"
)

func (a *authMiddleware) AddPaymentVerificationID() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tenant := ctx.Param("id")
		ctx.Set("payment_verification_id", tenant)
		ctx.Next()
	}
}
