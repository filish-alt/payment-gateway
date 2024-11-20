package biller

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/platform/token"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type biller struct {
	logger     logit.Logger
	tokenMaker token.Maker
}

func NewBiller(logger logit.Logger, tokenMaker token.Maker) module.Biller {
	return &biller{
		logger:     logger,
		tokenMaker: tokenMaker,
	}
}
func (b *biller) GenerateBillerToken(ctx context.Context, merchantID, paymentMethodID string) (*dto.TokenResponse, error) {
	// some code here
	token, _, err := b.tokenMaker.CreatePasetoToken(merchantID, 1)
}
