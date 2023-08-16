package platform

import (
	bankintegration "paymentgateway/internal/constant/model/dto/bankIntegration"
	"paymentgateway/platform"
	"paymentgateway/platform/bank_integration/telebirr"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitTelebirr(httpClient platform.HTTPClient, log logit.Logger,
	telebirrConfig bankintegration.TelebirrConfig) platform.Telebirr {
	return telebirr.Init(
		httpClient,
		telebirrConfig,
		log,
	)
}
