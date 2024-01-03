package middleware

import (
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (a *authMiddleware) AddPaymentVerificationID() gin.HandlerFunc {
	return func(ctx *gin.Context) {
		tenant := ctx.Param("id")
		ID, err := uuid.Parse(tenant)
		if err != nil {
			err := errors.ErrBadRequest.Wrap(err, "invalid subscription id")
			a.logger.Error(ctx, "invalid subscription id", zap.String("subscription-id", tenant))
			_ = ctx.Error(err)
			ctx.Abort()
			return
		}
		_, err = a.subscription.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
			ThirdPartyID: "",
			ID:           ID,
		})
		if err != nil {
			_ = ctx.Error(err)
			ctx.Abort()
			return
		}
		ctx.Set("payment_verification_id", tenant)
		ctx.Next()
	}
}
