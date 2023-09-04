package platform

import (
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/token"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitToken(tokenconfig state.TokenKey, log logit.Logger) token.PassetoMaker {
	return token.PasetoInit(tokenconfig, log.Named("token-platform"))
}
