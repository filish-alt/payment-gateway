package biller

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/module"
	"paymentgateway/platform/token"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
)

type biller struct {
	logger     logit.Logger
	tokenMaker token.Maker
	cbeMobile  state.Cbemobile
}

func NewBiller(logger logit.Logger, cbemobile state.Cbemobile,
	tokenMaker token.Maker) module.Biller {
	return &biller{
		logger:     logger,
		tokenMaker: tokenMaker,
		cbeMobile:  cbemobile,
	}
}
func (b *biller) GenerateBillerToken(ctx context.Context,
	req dto.TokenRequest) (*dto.TokenResponse, error) {
	// some code here
	merchant, ok := ctx.Value("x-merchant").(dto.Merchant)
	if !ok {
		err := errors.ErrInternalServerError.New("unable to parse merchant")
		b.logger.Error(ctx, "unable to parse merchant")
		return nil, err
	}
	token, _, err := b.tokenMaker.CreatePasetoToken(merchant.ID, uuid.New(), b.cbeMobile.ExpireAt)
	if err != nil {
		return nil, err
	}
	return &dto.TokenResponse{
		TokenType:   "Bearer",
		AccessToken: token,
		Scope:       req.Scope,
		ExpiresIn:   int(b.cbeMobile.ExpireAt),
		ConsentedOn: int64(time.Now().Second()), // Example timestamp
	}, nil
}
