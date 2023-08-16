package telebirr

import (
	bankintegration "paymentgateway/internal/constant/model/dto/bankIntegration"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type TeleBirr struct {
	httpClient    platform.HTTPClient
	paymentConfig bankintegration.TelebirrConfig
	log           logit.Logger
}

func Init(httpClient platform.HTTPClient, paymentConfig bankintegration.TelebirrConfig,
	log logit.Logger) platform.Telebirr {
	return &TeleBirr{
		httpClient:    httpClient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
