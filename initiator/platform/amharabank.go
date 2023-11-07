package platform

import (
	"paymentgateway/internal/constant/state"
	amharabank_mock "paymentgateway/mock/platform/amharabank"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/amharabank"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitAmharaBank(httpClient platform.HTTPClient,
	state state.AmharaBankConfig, log logit.Logger) platform.AmharaBank {
	return amharabank.Init(
		httpClient,
		log.Named("amhara-bank-platform"),
		state,
	)
}

func InitAmharaBankMock(httpClient platform.HTTPClient,
	state state.AmharaBankConfig, log logit.Logger) platform.AmharaBank {
	return amharabank_mock.InitAmharaBankMock(
		httpClient,
		state,
		log.Named("amhara-bank-platform"),
	)
}
