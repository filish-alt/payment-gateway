package platform

import (
	"paymentgateway/initiator/foundation"
	"paymentgateway/mock/platform/enatbank"
	"paymentgateway/platform"
	enatbankp "paymentgateway/platform/bank_integration/enatBank"
	"paymentgateway/platform/logger"
)

type PlatformLayer struct {
	SSO      platform.SSO
	Telebirr platform.Telebirr
	Enatbank platform.EnatBank
}

func InitPlatform(log logger.Logger, States foundation.State) PlatformLayer {
	httpClient := InitHTTPClient(log)

	return PlatformLayer{
		SSO:      InitSSO(log.Named("platform-sso")),
		Telebirr: InitTelebirr(httpClient, log.Named("telebirr-platform")),
		Enatbank: enatbankp.InitEnatBank(httpClient, States.EnatbankConfig, log.Named("enat-bank-platform")),
	}
}

func InitPlatformMock(log logger.Logger, States foundation.State) PlatformLayer {
	httpClient := InitHTTPClient(log)

	return PlatformLayer{
		SSO:      InitSSO(log.Named("platform-sso")),
		Enatbank: enatbank.InitEnatBankMock(httpClient, States.EnatbankConfig, log.Named("enat-bank-platform")),
	}
}
