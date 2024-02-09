package telebirr

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type TeleBirr struct {
	httpClient    platform.HTTPClient
	paymentConfig state.TLConfig
	log           logit.Logger
}

func Init(httpClient platform.HTTPClient, paymentConfig state.TLConfig,
	log logit.Logger) platform.Telebirr {
	return &TeleBirr{
		httpClient:    httpClient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
