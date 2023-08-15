package platform

import (
	"paymentgateway/initiator/foundation"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type PltLayer struct {
	SSO      platform.SSO
	Telebirr platform.Telebirr
	Enatbank platform.EnatBank
}

func InitPlatform(log logit.Logger) PltLayer {
	httpClient := InitHTTPClient(log)
	platformLayer := PltLayer{
		Telebirr: InitTelebirr(httpClient, log),
	}
	return platformLayer
}
func InitPlatformMock(log logit.Logger, States foundation.State) PltLayer {
	httpClient := InitHTTPClient(log)
	platformLayer := PltLayer{
		Telebirr: InitTelebirr(httpClient, log),
	}
	return platformLayer
}
