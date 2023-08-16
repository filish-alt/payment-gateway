package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/amharabank"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitAmharaBank(httpClient platform.HTTPClient,
	state state.AmharaBankConfig, log logit.Logger) amharabank.AmharaBank {
	return amharabank.Init(
		httpClient,
		log.Named("amhara-bank-platform"),
		state,
	)
}
