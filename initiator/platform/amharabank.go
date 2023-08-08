package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/amharabank"
	"paymentgateway/platform/logger"
)

func InitAmharaBank(httpClient platform.HttpClient, log logger.Logger) platform.AmharaBank {
	return amharabank.Init(
		httpClient,
		log,
		state.AmharaBankConfig{},
	)
}
