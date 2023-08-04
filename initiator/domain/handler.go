package domain

import (
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
	"time"
)

type Handler struct {
}

func InitHandler(module Module, log logger.Logger, timeout time.Duration, errorsp platform.Errors) Handler {
	return Handler{}
}
