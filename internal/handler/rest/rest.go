package rest

import "github.com/gin-gonic/gin"

type UserSubscription interface {
	CreateUserSubscription(ctx *gin.Context)
	EnatbankCallBackNotification(c *gin.Context)
}
