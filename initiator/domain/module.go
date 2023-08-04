package domain

import (
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type Module struct {
}

func InitModule(persistence Persistence, log logger.Logger, errorsp platform.Errors, sso platform.SSO) Module {

	return Module{}
}
