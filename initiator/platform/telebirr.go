package platform

import (
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/telebirr"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitTelebirr(httpClient platform.HTTPClient, log logit.Logger) platform.Telebirr {
	return telebirr.Init(
		httpClient,
		dto.TelebirrConfig{},
		log.Named("relebirr-platform"),
	)
}
