package platform

import (
	"paymentgateway/internal/constant/state"
	mock "paymentgateway/mock/platform/airtime"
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
func InitAirtimeMock(httpClient platform.HTTPClient, log logit.Logger,
	airtimeConfig state.AirtimeConfig) platform.Airtime {
	return mock.InitMock(
		httpClient,
		log,
		airtimeConfig,
	)
}
