package platform

import (
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	"paymentgateway/platform"
	telebirrp "paymentgateway/platform/bank_integration/telebirr"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitTelebirr(httpClient platform.HTTPClient, log logit.Logger,
	telebirrConfig telebirr.TelebirrConfig) platform.Telebirr {
	return telebirrp.Init(
		httpClient,
		telebirrConfig,
		log,
	)
}
