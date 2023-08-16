package platform

import (
	"paymentgateway/initiator/foundation"
	"paymentgateway/mock/telebirr"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type Layer struct {
	SSO      platform.SSO
	Telebirr platform.Telebirr
	MPesa    platform.MPesa
}

func InitPlatform(log logit.Logger, state foundation.State) Layer {
	httpClient := InitHTTPClient(state.HTTPConfig)
	platformLayer := Layer{
		Telebirr: InitTelebirr(httpClient, log, state.TelebirrConfig),
		MPesa:    InitMPesa(httpClient, log, state),
	}
	return platformLayer
}

// init platform mock if Available
func InitPlatformMock(log logit.Logger, state foundation.State) Layer {
	httpClient := InitHTTPClient(state.HTTPConfig)
	platformLayer := Layer{
		Telebirr: telebirr.InitTelebirrTest(httpClient, state.TelebirrConfig, log),
	}
	return platformLayer
}
