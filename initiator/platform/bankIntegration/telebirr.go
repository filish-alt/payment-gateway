package bankintegration

import (
	telebirrconst "paymentgateway/internal/constant/model/dto/platform/bankIntegration/telebirr"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/telebirr"
	"paymentgateway/platform/logger"
)

func INIT(httpClient platform.HttpClient, errorsp platform.Errors, paymentConfig *telebirrconst.TelebirrConfig, log logger.Logger) platform.Telebirr {
	return telebirr.INIT(
		httpClient,
		errorsp,
		paymentConfig,
		log,
	)
}
