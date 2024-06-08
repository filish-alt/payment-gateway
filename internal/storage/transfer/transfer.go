package transfer

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/utils"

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
		CallBackUrl:      param.CallBackURL,
		Extra:            utils.MapJSONOrNull(extra),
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
		TransferSource:  constant.TransferSource(transfer.TransferSource),
		TransactionID:   transfer.TransactionID.UUID,
		ReasonFailed:    transfer.ReasonFailed.String,
		ProviderTransID: transfer.ProviderTransID.String,
		Remark:          transfer.Remark.String,
		Status:          constant.Status(transfer.Status),
		CreatedAt:       transfer.CreatedAt,
		UpdatedAt:       transfer.UpdatedAt,
		MerchantID:      transfer.MerchantID,
	}, nil
}

func (t *transfer) GetTransferRequest(ctx context.Context, param, merchanID uuid.UUID) (*dto.Transfer, error) {
	transfer, err := t.db.GetTransferRequest(ctx, db.GetTransferRequestParams{
		ID:         param,
		MerchantID: sql.UUIDOrNull(merchanID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "transfer request is not found")
			t.log.Error(ctx,
				"transfer request is not found",
				zap.Error(err),
				zap.String("transfer-request-id", param.String()),
			)
			return nil, err
		}

		err := errors.ErrUnableToGet.Wrap(err, "error getting the transafer request")
		t.log.Error(ctx,
			"unable to get the transfer request",
			zap.Error(err),
			zap.String("transfer-request-id", param.String()),
		)
		return nil, err
	}

	extraMap := make(map[string]any)
	if transfer.Extra.Bytes != nil {
		if err := json.Unmarshal(transfer.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			t.log.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(transfer.Extra.Bytes)))
			return nil, err
		}
	}

	return &dto.Transfer{
		ID: transfer.ID,
		CreateTransfer: dto.CreateTransfer{
			RecipientName:    transfer.RecipientName,
			RecipientAccount: transfer.RecipientAccount,
			TransferAmount:   transfer.TransferAmount,
			PaymentReference: transfer.PaymentReference,
			BankIdentifier:   transfer.BankIdentifier.String(),
			ReturnURL:        transfer.ReturnUrl,
			CallBackURL:      transfer.CallBackUrl,
			Extra:            extraMap,
		},
		TransferSource:  constant.TransferSource(transfer.TransferSource),
		TransactionID:   transfer.TransactionID.UUID,
		ReasonFailed:    transfer.ReasonFailed.String,
		ProviderTransID: transfer.ProviderTransID.String,
		Remark:          transfer.Remark.String,
		CreatedAt:       transfer.CreatedAt,
		Status:          constant.Status(transfer.Status),
		UpdatedAt:       transfer.UpdatedAt,
		MerchantID:      transfer.MerchantID,
	}, nil
}

func (t *transfer) UpdateTransferRequest(ctx context.Context, param dto.Transfer) (*dto.Transfer, error) {
	transfer, err := t.db.UpdateTransfer(ctx, db.UpdateTransferParams{
		ID: param.ID,
		Status: db.NullPaymentStatus{
			PaymentStatus: db.PaymentStatus(param.Status),
			Valid:         param.Status != constant.Status(""),
		},
		TransactionID:   sql.UUIDOrNull(param.TransactionID),
		ReasonFailed:    sql.StringOrNull(param.ReasonFailed),
		ProviderTransID: sql.StringOrNull(param.ProviderTransID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "transfer request is not found")
			t.log.Error(ctx,
				"transfer request is not found",
				zap.Error(err),
				zap.String("transfer-request-id", param.ID.String()),
			)
			return nil, err
		}

		err := errors.ErrUnableToUpdate.Wrap(err, "error getting the transafer request")
		t.log.Error(ctx,
			"unable to get the transfer request",
			zap.Error(err),
			zap.String("transfer-request-id", param.ID.String()),
		)
		return nil, err
	}

	extraMap := make(map[string]any)
	if transfer.Extra.Bytes != nil {
		if err := json.Unmarshal(transfer.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			t.log.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(transfer.Extra.Bytes)))
			return nil, err
		}
	}

	return &dto.Transfer{
		ID: transfer.ID,
		CreateTransfer: dto.CreateTransfer{
			RecipientName:    transfer.RecipientName,
			RecipientAccount: transfer.RecipientAccount,
			TransferAmount:   transfer.TransferAmount,
			PaymentReference: transfer.PaymentReference,
			BankIdentifier:   transfer.BankIdentifier.String(),
			ReturnURL:        transfer.ReturnUrl,
			CallBackURL:      transfer.CallBackUrl,
			Extra:            extraMap,
		},
		TransferSource:  constant.TransferSource(transfer.TransferSource),
		TransactionID:   transfer.TransactionID.UUID,
		ReasonFailed:    transfer.ReasonFailed.String,
		ProviderTransID: transfer.ProviderTransID.String,
		Remark:          transfer.Remark.String,
		CreatedAt:       transfer.CreatedAt,
		Status:          constant.Status(transfer.Status),
		UpdatedAt:       transfer.UpdatedAt,
		MerchantID:      transfer.MerchantID,
	}, nil
}
