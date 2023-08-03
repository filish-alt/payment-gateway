package platform

import (
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/telebirr"
	"paymentgateway/platform/logger"
)

func INITTelebirr(httpClient platform.HttpClient, errorsp platform.Errors, log logger.Logger) platform.Telebirr {
	return telebirr.INIT(
		httpClient,
		errorsp,
		&dto.TelebirrConfig{},
		log,
	)
}
