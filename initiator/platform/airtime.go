package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	airtime "paymentgateway/platform/bank_integration/Airtime"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitAirtime(httpClient platform.HTTPClient, log logit.Logger,
	airtimeConfig state.AirtimeConfig) platform.Airtime {
	return airtime.Init(
		httpClient,
		log,
		airtimeConfig,
	)
}
