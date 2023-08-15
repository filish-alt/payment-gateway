package rest

import "github.com/gin-gonic/gin"

type UserSubscription interface {
	CreateUserSubscription(ctx *gin.Context)
}

type PriceConfig interface {
	CreatePriceConfig(ctx *gin.Context)
}
