package rest

import (
	"github.com/gin-gonic/gin"
)

type UserSubscription interface {
	CreateUserSubscription(ctx *gin.Context)
	EnatbankCallBackNotification(c *gin.Context)
	CheckoutSubscription(ctx *gin.Context)
}

type MPesa interface {
	Validate(ctx *gin.Context)
	Confirm(ctx *gin.Context)
	Callback(ctx *gin.Context)
}

type ZemenBank interface {
	Query(ctx *gin.Context)
	Confirm(ctx *gin.Context)
}
