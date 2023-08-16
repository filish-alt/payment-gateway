package telebirr

import (
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type TeleBirr struct {
	httpClient    platform.HTTPClient
	paymentConfig telebirr.TelebirrConfig
	log           logit.Logger
}

func Init(httpClient platform.HTTPClient, paymentConfig telebirr.TelebirrConfig,
	log logit.Logger) platform.Telebirr {
	return &TeleBirr{
		httpClient:    httpClient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
