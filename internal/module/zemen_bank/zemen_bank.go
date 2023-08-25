package zemenbank

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	zemenbankDto "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"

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
	pay, err := z.mpesaModule.Query(ctx, id)
	if err != nil {
		return nil, err
	}
	sign := generateSignature(
		fmt.Sprintf("%v", param.Amount)+
			fmt.Sprintf("%v", param.TransactionID)+
			fmt.Sprintf("%v", param.Timestamp), "FYQwDD4YuE9JA74",
	)
	if sign != param.Signature {
		return nil, errors.ErrBadRequest.New("invalid signiture")
	}
	pay.Status = string(dto.StatusActive)
	return pay, nil
}

func generateSignature(data, secretKey string) string {
	key := []byte(secretKey)
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}
