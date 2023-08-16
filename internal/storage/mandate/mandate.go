package mandate

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type mandatePersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitMandate(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.Mandate {
	return &mandatePersistance{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (p *mandatePersistance) CreateUserMandate(ctx context.Context, paymentMethodID uuid.UUID) (
	*dto.CreateUserMandateRow, error) {
	mandate, err := p.persistenceQueries.CreateUserMandate(ctx, paymentMethodID)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create user mandate")
		p.logger.Error(ctx,
			"unable to create user mandate", zap.Error(err))
		return nil, err
	}

	return &dto.CreateUserMandateRow{
		ID:              mandate.ID,
		PaymentMethodID: mandate.PaymentMethodID,
		PayerRefID:      mandate.PayerRefID,
		Status:          dto.SubscriptionStatus(mandate.Status),
		CreatedAt:       mandate.CreatedAt,
		UpdatedAt:       mandate.UpdatedAt,
	}, nil
}

func (p *mandatePersistance) UpdateUserMandateStatus(ctx context.Context, req dto.UpdateUserMandateStatusParams) (
	*dto.CreateUserMandateRow, error) {
	mandate, err := p.persistenceQueries.UpdateUserMandateStatus(ctx, db.UpdateUserMandateStatusParams{
		Status:          db.SubscriptionStatus(req.Status),
		PaymentMethodID: req.PaymentMethodID,
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create user mandate")
		p.logger.Error(ctx,
			"unable to create user mandate", zap.Error(err))
		return nil, err
	}

	return &dto.CreateUserMandateRow{
		ID:              mandate.ID,
		PaymentMethodID: mandate.PaymentMethodID,
		PayerRefID:      mandate.PayerRefID,
		Status:          dto.SubscriptionStatus(mandate.Status),
		CreatedAt:       mandate.CreatedAt,
		UpdatedAt:       mandate.UpdatedAt,
	}, nil
}
