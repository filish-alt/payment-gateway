package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/etswitch"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitEtSwitch(httpClient platform.HTTPClient, log logit.Logger, config state.EtSwitchConfig) platform.EtSwitch {

	return etswitch.Init(
		httpClient,
		log.Named("et-switch-platform"),
		config,
	)
}

func InitEtSwitchMock(httpclient platform.HTTPClient, config state.EtSwitchConfig,
	log logit.Logger,
) platform.EtSwitch {
	return etswitch.Init(httpclient, log.Named("et-switch-platform"), config)
}
