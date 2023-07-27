package domain

import (
	"paymentgateway/platform"
	"paymentgateway/platform/errorsp"
	"paymentgateway/platform/logger"
)

type Module struct {
}

func InitModule(persistence Persistence, log logger.Logger, errorsp errorsp.Errors, sso platform.SSO) Module {

	return Module{}
}
