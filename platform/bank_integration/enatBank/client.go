package enatbank

import (
	"context"
	enatbank "paymentgateway/internal/constant/model/dto/bankIntegration/enatBank"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type enatBank struct {
	httpclient    platform.HttpClient
	errorsp       platform.Errors
	paymentConfig enatbank.EnatBankConfig
	log           logger.Logger
}

func InitEnatBank(httpclient platform.HttpClient, errorsp platform.Errors, paymentConfig enatbank.EnatBankConfig, log logger.Logger) platform.EnatBank {
	if err := paymentConfig.Validate(); err != nil {
		log.Fatal(context.Background(), "Telebirr Config is mandatory")
	}
	return &enatBank{
		httpclient:    httpclient,
		errorsp:       errorsp,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
