package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/amharabank"
	"paymentgateway/platform/logger"
)

func InitAmharaBank(httpClient platform.HttpClient, state state.AmharaBankConfig, log logger.Logger) amharabank.AmharaBank {
	return amharabank.Init(
		httpClient,
		log.Named("Amhara Bank Platform"),
		state,
	)
}
