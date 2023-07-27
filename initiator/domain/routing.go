package domain

import (
	"paymentgateway/platform/logger"

	"github.com/gin-gonic/gin"
)

func InitRouter(
	group *gin.RouterGroup,
	handler Handler,
	module Module,
	log logger.Logger,

) {
}
