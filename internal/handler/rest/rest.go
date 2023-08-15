package rest

import "github.com/gin-gonic/gin"

type UserSubscription interface {
	CreateUserSubscription(ctx *gin.Context)
}

type Merchant interface {
	CreateMerchant(ctx *gin.Context)
}
