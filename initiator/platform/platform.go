package platform

import (
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type PltLayer struct {
	SSO      platform.SSO
	Telebirr platform.Telebirr
}

func InitPlatform(log logit.Logger) PltLayer {
	httpClient := InitHTTPClient()
	platformLayer := PltLayer{
		SSO:      InitSSO(log),
		Telebirr: InitTelebirr(httpClient, log),
	}
	return platformLayer
}
