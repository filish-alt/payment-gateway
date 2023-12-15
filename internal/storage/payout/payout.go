package payout

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type persistence struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func Init(
	persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger,
) storage.PayOut {
	return &persistence{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (p *persistence) GetPayOut(ctx context.Context, payoutID uuid.UUID) (*dto.PayOut, error) {
	payout, err := p.persistenceQueries.GetPayOut(ctx, payoutID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payout request is not found")
			p.logger.Error(ctx,
				"payout request is not found",
				zap.Error(err),
				zap.String("payout-id", payoutID.String()),
			)
			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "Unable to get payout request")
		p.logger.Error(ctx, "Error get payout request", zap.Error(err))
		return nil, err
	}

	return &dto.PayOut{
		ID:              payout.ID,
		CallBackURL:     payout.CallBackUrl,
		PaidTo:          payout.PaidTo,
		Status:          string(payout.Status),
		TransactionID:   payout.TransactionID.UUID,
		ReasonFailed:    payout.ReasonFailed.String,
		Amount:          payout.Amount,
		CreatedAt:       payout.CreatedAt,
		Remark:          payout.Remark.String,
		UpdatedAt:       payout.UpdatedAt,
		ProviderTransID: payout.ProviderTransID.String,
	}, nil
}

func (p *persistence) CreatePayOut(ctx context.Context, param dto.PayOut) (*dto.PayOut, error) {
	payout, err := p.persistenceQueries.CreatePayOut(ctx, db.CreatePayOutParams{
		PaidTo:      param.PaidTo,
		Amount:      param.Amount,
		CallBackUrl: param.CallBackURL,
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "Unable to create payout request")
		p.logger.Error(ctx, "Error create payout request", zap.Error(err))
		return nil, err
	}

	return &dto.PayOut{
		ID:              payout.ID,
		CallBackURL:     payout.CallBackUrl,
		PaidTo:          payout.PaidTo,
		Status:          string(payout.Status),
		ReasonFailed:    payout.ReasonFailed.String,
		Amount:          payout.Amount,
		CreatedAt:       payout.CreatedAt,
		UpdatedAt:       payout.UpdatedAt,
		Remark:          payout.Remark.String,
		TransactionID:   payout.TransactionID.UUID,
		ProviderTransID: payout.ProviderTransID.String,
	}, nil
}

func (p *persistence) UpdatePayOut(ctx context.Context, param dto.PayOut) (*dto.PayOut, error) {
	payout, err := p.persistenceQueries.UpdatePayOut(ctx, db.UpdatePayOutParams{
		ID:           param.ID,
		ReasonFailed: sql.StringOrNull(param.ReasonFailed),
		Status: db.NullPaymentStatus{
			PaymentStatus: db.PaymentStatus(param.Status),
			Valid:         param.Status != "",
		},
		ProviderTransID: sql.StringOrNull(param.ProviderTransID),
		TransactionID:   sql.UUIDOrNull(param.TransactionID),
		Remark:          sql.StringOrNull(param.Remark),
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "Unable to create payout request")
		p.logger.Error(ctx, "Error create payout request", zap.Error(err))
		return nil, err
	}

	return &dto.PayOut{
		ID:              payout.ID,
		CallBackURL:     payout.CallBackUrl,
		PaidTo:          payout.PaidTo,
		Status:          string(payout.Status),
		ReasonFailed:    payout.ReasonFailed.String,
		Amount:          payout.Amount,
		CreatedAt:       payout.CreatedAt,
		UpdatedAt:       payout.UpdatedAt,
		Remark:          payout.Remark.String,
		ProviderTransID: payout.ProviderTransID.String,
		TransactionID:   payout.TransactionID.UUID,
	}, nil
}
