package usersubsctription

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (p *userSubscriptionPersistance) CreateUserMandate(ctx context.Context, paymentMethodID uuid.UUID) (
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

func (p *userSubscriptionPersistance) UpdateUserMandateStatus(ctx context.Context,
	req dto.UpdateUserMandateStatusParams) (
	*dto.CreateUserMandateRow, error) {
	mandate, err := p.persistenceQueries.UpdateUserMandateStatus(ctx, db.UpdateUserMandateStatusParams{
		Status: db.SubscriptionStatus(req.Status),
		ID:     req.ID,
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
