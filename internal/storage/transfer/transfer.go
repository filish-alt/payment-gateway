package transfer

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type transfer struct {
	db  persistencedb.PersistenceDB
	log logit.Logger
}

func Init(db persistencedb.PersistenceDB,
	log logit.Logger) storage.Transfer {
	return &transfer{
		log: log,
		db:  db,
	}
}

func (t *transfer) Create(
	ctx context.Context,
	merchantID uuid.UUID,
	param dto.CreateTransfer,
	transferSource constant.TransferSource) (*dto.Transfer, error) {
	extra, err := json.Marshal(param.Extra)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling column extra")
		t.log.Error(ctx, "error marshalling column extra", zap.Error(err))
		return nil, err
	}
	transfer, err := t.db.CreateTransfer(ctx, db.CreateTransferParams{
		RecipientAccount: param.RecipientAccount,
		RecipientName:    param.RecipientName,
		TransferAmount:   param.TransferAmount,
		PaymentReference: param.PaymentReference,
		BankIdentifier:   uuid.MustParse(param.BankIdentifier),
		TransferSource:   db.TransferSource(transferSource),
		ReturnUrl:        param.ReturnURL,
		CallbackUrl:      param.CallBackURL,
		Extra:            sql.MapJSONOrNull(extra),
		MerchantID:       merchantID,
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create transfer request")
		t.log.Error(ctx,
			"unable to create transfer request", zap.Error(err))
		return nil, err
	}

	return &dto.Transfer{
		ID: transfer.ID,
		CreateTransfer: dto.CreateTransfer{
			RecipientName:    transfer.RecipientName,
			RecipientAccount: transfer.RecipientAccount,
			TransferAmount:   param.TransferAmount,
			PaymentReference: param.PaymentReference,
			BankIdentifier:   param.BankIdentifier,
			ReturnURL:        param.ReturnURL,
			CallBackURL:      param.CallBackURL,
			Extra:            param.Extra,
		},
		CreatedAt:  transfer.CreatedAt,
		UpdatedAt:  transfer.UpdatedAt,
		MerchantID: transfer.MerchantID,
	}, nil
}
