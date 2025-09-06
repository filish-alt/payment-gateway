package awash

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type AwashClient struct {
	httpClient platform.HTTPClient
	config     state.AwashConfig
	log        logit.Logger
}

// Init initializes and returns a new Awash client
func Init(httpClient platform.HTTPClient, config state.AwashConfig,
	log logit.Logger) platform.Awash {
	return &AwashClient{
		httpClient: httpClient,
		config:     config,
		log:        log,
	}
}