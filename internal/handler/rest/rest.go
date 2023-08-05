package rest

import "github.com/gin-gonic/gin"

type WebPayment interface {
	EnatBankWebPaymentNotification(c *gin.Context)
}
