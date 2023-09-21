package zemenbank

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	zemenbankDto "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"
	"paymentgateway/internal/constant/state"

	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
)

type zemenbank struct {
	mpesaModule storage.ZemenBank
	log         logit.Logger
}

func Init(mpesaModule storage.ZemenBank, log logit.Logger) module.ZemenBank {
	return &zemenbank{
		mpesaModule: mpesaModule,
		log:         log,
	}
}

func (z *zemenbank) Query(ctx context.Context, id string) (*zemenbankDto.Payment, error) {
	return z.mpesaModule.Query(ctx, id)
}
func (z *zemenbank) Confirm(ctx context.Context,
	id string,
	param zemenbankDto.PaymentConfirmation,
) (*zemenbankDto.Payment, error) {
	ppbc, ok := ctx.Value("x-payment-provider").(state.Biller)
	if !ok {
		err := errors.ErrInternalServerError.New("unable to parse merchant")
		z.log.Error(ctx, "unable to parse merchant")
		return nil, err
	}

	biller, err := z.mpesaModule.Query(ctx, id)
	if err != nil {
		return nil, err
	}

	key := []byte(ppbc.Secret)
	h := hmac.New(sha256.New, key)
	h.Write([]byte(fmt.Sprintf("%v%v%v", param.Amount, param.TransactionID, param.Timestamp)))
	sign := hex.EncodeToString(h.Sum(nil))

	if sign != param.Signature {
		err := errors.ErrBadRequest.New("invalid signiture")
		z.log.Error(ctx, "invalid signiture")
		return nil, err
	}

	biller.Status = string(constant.StatusActive)
	return biller, nil
}
