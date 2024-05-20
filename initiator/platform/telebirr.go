package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	telebirrp "paymentgateway/platform/bank_integration/telebirr"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitTelebirr(httpClient platform.HTTPClient, log logit.Logger,
	telebirrConfig state.TLConfig) platform.Telebirr {
	return telebirrp.Init(
		httpClient,
		telebirrConfig,
		log,
	)
}
