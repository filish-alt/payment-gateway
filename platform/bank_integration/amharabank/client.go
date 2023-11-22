package amharabank

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type amharaBank struct {
	config     state.AmharaBankConfig
	log        logit.Logger
	httpClient platform.HTTPClient
	token      string
}

func Init(httpClient platform.HTTPClient, log logit.Logger,
	config state.AmharaBankConfig) platform.AmharaBank {

	return &amharaBank{
		config:     config,
		log:        log.Named("amhara_bank"),
		httpClient: httpClient,
	}
}
