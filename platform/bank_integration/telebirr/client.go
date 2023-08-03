package telebirr

import (
	dto "paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/logger"
)

type TeleBirr struct {
	httpclient    platform.HttpClient
	errorsp       platform.Errors
	paymentConfig *dto.TelebirrConfig
	log           logger.Logger
}

func INIT(httpclient platform.HttpClient, errorsp platform.Errors, paymentConfig *dto.TelebirrConfig, log logger.Logger) platform.Telebirr {
	return &TeleBirr{
		httpclient:    httpclient,
		errorsp:       errorsp,
		paymentConfig: paymentConfig,
		log:           log,
	}
}
