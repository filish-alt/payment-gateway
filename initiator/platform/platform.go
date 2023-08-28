package platform

import (
	"paymentgateway/initiator/foundation"
	"paymentgateway/mock/platform/telebirr"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/amharabank"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Layer struct {
	SSO        platform.SSO
	Telebirr   platform.Telebirr
	MPesa      platform.MPesa
	Enatbank   platform.EnatBank
	AmharaBank amharabank.AmharaBank
}

func InitPlatform(log logit.Logger, state foundation.State) Layer {
	httpClient := InitHTTPClient(state.HTTPConfig, log)
	return Layer{
		Telebirr: InitTelebirr(httpClient, log, state.TelebirrConfig),
		MPesa:    InitMPesa(httpClient, log, state.Mpesa),
		Enatbank: InitEnatBank(httpClient, state.EnatbankConfig, log),
	}
}
func InitPlatformMock(log logit.Logger, state foundation.State) Layer {
	httpClient := InitHTTPClient(state.HTTPConfig, log)
	return Layer{
		Telebirr:   telebirr.InitTelebirrTest(httpClient, state.TelebirrConfig, log),
		MPesa:      InitMpesaMock(httpClient, state.Mpesa, log),
		Enatbank:   InitEnatBankMock(httpClient, state.EnatbankConfig, log),
		AmharaBank: InitAmharaBank(httpClient, state.AmharaBankConfig, log.Named("amhara-bank-platform")),
	}
}
