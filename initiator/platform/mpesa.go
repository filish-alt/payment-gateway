package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/mpesa"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitMPesa(httpClient platform.HTTPClient, log logit.Logger, config state.MPesaConfig) platform.MPesa {

	return mpesa.Init(
		httpClient,
		config,
		log,
	)
}
