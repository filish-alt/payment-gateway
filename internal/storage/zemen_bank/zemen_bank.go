package zemenbank

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	zemenbankDto "paymentgateway/internal/constant/model/dto/BankIntegration/zemen_bank"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"time"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/shopspring/decimal"
)

type zemenbank struct {
	db  persistencedb.PersistenceDB
	log logit.Logger
}

func Init(log logit.Logger, db persistencedb.PersistenceDB) storage.ZemenBank {
	return &zemenbank{
		db:  db,
		log: log,
	}
}

func (z *zemenbank) Query(_ context.Context, id string) (*zemenbankDto.Payment, error) {
	if id != "87sdhj32298" {
		return nil, errors.ErrNoRecordFound.New("record not found")
	}

	return &zemenbankDto.Payment{
		Amount:      decimal.NewFromFloat(31267),
		Description: "some description",
		Merchant:    "elpa",
		Timestamp:   time.Now().Unix(),
		Status:      string(constant.StatusPending),
		BillRefNo:   "87sdhj32298",
	}, nil
}
func (z *zemenbank) Confirm(_ context.Context,
	id string,
	_ zemenbankDto.PaymentConfirmation,
) (*zemenbankDto.Payment, error) {
	if id != "87sdhj32298" {
		return nil, errors.ErrNoRecordFound.New("record not found")
	}

	return &zemenbankDto.Payment{
		Amount:      decimal.NewFromFloat(31267),
		Description: "some description",
		Merchant:    "elpa",
		Timestamp:   time.Now().Unix(),
		Status:      string(constant.StatusPending),
		BillRefNo:   "87sdhj32298",
	}, nil
}
