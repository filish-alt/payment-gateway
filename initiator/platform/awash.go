package platform

import (
	"paymentgateway/internal/constant/state"
	awash_mock "paymentgateway/mock/platform/awash"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/awash"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitAwash(httpClient platform.HTTPClient, log logit.Logger, config state.AwashConfig) platform.Awash {
	return awash.Init(httpClient, config, log.Named("awash-bank-platform"))
}

func InitAwashMock(httpClient platform.HTTPClient, log logit.Logger, config state.AwashConfig) platform.Awash {
	return awash_mock.InitAwashMock(httpClient, config, log.Named("awash-bank-platform"))
}
