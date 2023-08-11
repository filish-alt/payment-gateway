package platform

import (
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type PltLayer struct {
	SSO      platform.SSO
	Telebirr platform.Telebirr
}

func InitPlatform(log logger.Logger) PltLayer {
	httpClient := InitHTTPClient()
	platformLayer := PltLayer{
		SSO:      InitSSO(log),
		Telebirr: InitTelebirr(httpClient, log),
	}
	return platformLayer
}
