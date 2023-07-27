package domain

import (
	"paymentgateway/platform/errorsp"
	"paymentgateway/platform/logger"
	"time"
)

type Handler struct {
}

func InitHandler(module Module, log logger.Logger, timeout time.Duration, errorsp errorsp.Errors) Handler {
	return Handler{}
}
