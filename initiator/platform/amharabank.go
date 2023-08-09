package platform

import (
	"paymentgateway/initiator/foundation"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/amharabank"
	"paymentgateway/platform/logger"
)

func InitAmharaBank(httpClient platform.HttpClient, state foundation.State, log logger.Logger) platform.AmharaBank {
	return amharabank.Init(
		httpClient,
		log,
		state.AmharaBankConfig,
	)
}
