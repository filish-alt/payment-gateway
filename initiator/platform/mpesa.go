package platform

import (
	"paymentgateway/initiator/foundation"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/mpesa"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitMPesa(httpClient platform.HTTPClient, log logit.Logger, state foundation.State) platform.MPesa {

	return mpesa.Init(
		httpClient,
		state.Mpesa,
		log,
	)
}
