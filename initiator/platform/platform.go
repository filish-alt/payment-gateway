package platform

import (
	"paymentgateway/initiator/foundation"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/amharabank"
	"paymentgateway/platform/logger"
)

type PlatformLayer struct {
	SSO        platform.SSO
	Telebirr   platform.Telebirr
	state      foundation.State
	amharaBank amharabank.AmharaBank
}

func InitPlatform(log logger.Logger, state foundation.State) PlatformLayer {
	httpClient := InitHttpClient()
	return PlatformLayer{
		SSO:        InitSSO(log.Named("sso-platform")),
		Telebirr:   InitTelebirr(httpClient, log.Named("telebirr-platform")),
		state:      state,
		amharaBank: InitAmharaBank(httpClient, state.AmharaBankConfig, log.Named("amhara-bank-platform")),
	}
}
