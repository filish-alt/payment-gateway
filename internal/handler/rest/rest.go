package rest

import "github.com/gin-gonic/gin"

type UserSubscription interface {
	CreateUserSubscription(ctx *gin.Context)
}
type EnatBankSubscription interface {
	EnatbankCallBackNotification(c *gin.Context)
}
