package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform"
	"paymentgateway/platform/sso"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitSSO(log logit.Logger, ssoConfig state.SSOConfig) platform.SSO {
	return sso.InitSSO(log.Named("token-platform"), ssoConfig)
}
