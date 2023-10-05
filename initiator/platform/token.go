package platform

import (
	"crypto/rsa"
	"paymentgateway/internal/constant/state"
	"paymentgateway/platform/token"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

func InitToken(tokenconfig state.TokenKey, log logit.Logger, publicKey *rsa.PublicKey) token.PassetoMaker {
	return token.PasetoInit(tokenconfig, log.Named("token-platform"), publicKey)
}
