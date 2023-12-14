package etswitch

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type etSwitch struct {
	config     state.EtSwitchConfig
	log        logit.Logger
	httpClient platform.HTTPClient
}

func Init(httpClient platform.HTTPClient, log logit.Logger,
	config state.EtSwitchConfig) platform.EtSwitch {

	return &etSwitch{
		config:     config,
		httpClient: httpClient,
		log:        log,
	}
}
