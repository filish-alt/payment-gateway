package domain

import (
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type Module struct {
}

func InitModule(persistence Persistence, log logger.Logger, sso platform.SSO) Module {

	return Module{}
}
