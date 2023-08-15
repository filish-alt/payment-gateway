package platform

import (
	"paymentgateway/internal/constant/state"
	mpesa_mock "paymentgateway/mock/platform/mpesa"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/mpesa"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitMPesa(httpClient platform.HTTPClient, log logit.Logger, config state.MPesaConfig) platform.MPesa {

	return mpesa.Init(
		httpClient,
		config,
		log.Named("mpesa-platform"),
	)
}

func InitMpesaMock(httpclient platform.HTTPClient, config state.MPesaConfig,
	log logit.Logger,
) platform.MPesa {
	return mpesa_mock.Init(httpclient, config, log.Named("mpesa-platform"))
}
