package platform

import (
	"paymentgateway/initiator/foundation"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/amharabank"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Layer struct {
	SSO        platform.SSO
	Telebirr   platform.Telebirr
	MPesa      platform.MPesa
	AmharaBank amharabank.AmharaBank
}

func InitPlatform(log logit.Logger, state foundation.State) Layer {
	httpClient := InitHTTPClient()
	platformLayer := Layer{
		Telebirr:   InitTelebirr(httpClient, log),
		MPesa:      InitMPesa(httpClient, log, state),
		AmharaBank: InitAmharaBank(httpClient, state.AmharaBankConfig, log.Named("amhara-bank-platform")),
	}
	return platformLayer
}
