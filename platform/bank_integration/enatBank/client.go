package enatbank

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type enatBank struct {
	httpclient    platform.HTTPClient
	paymentConfig state.EnatBankConfig
	log           logit.Logger
}

func InitEnatBank(httpclient platform.HTTPClient,
	paymentConfig state.EnatBankConfig, log logit.Logger) platform.EnatBank {
	return &enatBank{
		httpclient:    httpclient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
