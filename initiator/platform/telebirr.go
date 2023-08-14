package platform

import (
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/telebirr"
	"paymentgateway/platform/logger"
)

func InitTelebirr(httpClient platform.HTTPClient, log logger.Logger) platform.Telebirr {
	return telebirr.Init(
		httpClient,
		dto.TelebirrConfig{},
		log.Named("telebirr-platform"),
	)
}
