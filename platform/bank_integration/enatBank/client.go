package enatbank

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type enatBank struct {
	httpclient    platform.HttpClient
	paymentConfig state.EnatBankConfig
	log           logger.Logger
}

func InitEnatBank(httpclient platform.HttpClient, paymentConfig state.EnatBankConfig, log logger.Logger) platform.EnatBank {
	return &enatBank{
		httpclient:    httpclient,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
