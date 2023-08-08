package amharabank

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type amharaBank struct {
	config     state.AmharaBankConfig
	log        logger.Logger
	httpClient platform.HttpClient
	token      string
}

func Init(httpClient platform.HttpClient, log logger.Logger,
	config state.AmharaBankConfig) platform.AmharaBank {

	return &amharaBank{
		config:     config,
		log:        log,
		httpClient: httpClient,
	}
}
