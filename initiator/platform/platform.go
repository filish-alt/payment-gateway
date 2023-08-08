package platform

import (
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type PlatformLayer struct {
	SSO      platform.SSO
	Telebirr platform.Telebirr
}

func InitPlatform(log logger.Logger) PlatformLayer {
	httpClient := InitHttpClient()
	return PlatformLayer{
		SSO:      InitSSO(log),
		Telebirr: InitTelebirr(httpClient, log),
	}
}
