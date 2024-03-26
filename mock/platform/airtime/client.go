package airtime

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type airtime struct {
	config     state.AirtimeConfig
	log        logit.Logger
	httpClient platform.HTTPClient
}

func InitMock(httpClient platform.HTTPClient,
	log logit.Logger,
	config state.AirtimeConfig,
) platform.Airtime {

	return &airtime{
		httpClient: httpClient,
		log:        log,
		config:     config,
	}
}
