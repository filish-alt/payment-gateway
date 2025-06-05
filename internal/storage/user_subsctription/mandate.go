package usersubsctription

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (p *userSubscriptionPersistence) CreateUserMandate(ctx context.Context, param dto.Mandate) (
	*dto.Mandate, error) {
	mandate, err := p.persistenceQueries.CreateUserMandate(ctx, db.CreateUserMandateParams{
		PaymentMethodID: param.PaymentMethodID,
		Status: db.NullSubscriptionStatus{
			SubscriptionStatus: db.SubscriptionStatus(param.Status),
			Valid:              param.Status != constant.Status(""),
		},
		PaymentProviderMandateID: sql.StringOrNull(param.PaymentProviderMandateID),
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create user mandate")
		p.logger.Error(ctx,
			"unable to create user mandate", zap.Error(err))
		return nil, err
	}

	return &dto.Mandate{
		ID:                       mandate.ID,
		PaymentMethodID:          mandate.PaymentMethodID,
		PayerRefID:               mandate.PayerRefID,
		Status:                   constant.Status(mandate.Status),
		PaymentProviderMandateID: mandate.PaymentProviderMandateID.String,
		CreatedAt:                mandate.CreatedAt,
		UpdatedAt:                mandate.UpdatedAt,
	}, nil
}

func (p *userSubscriptionPersistence) GetExpiredMandates(ctx context.Context) ([]dto.ExpiredMandate, error) {
	res, err := p.persistenceQueries.GetExpiredMandates(ctx)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "Unable to get expired mandates")
		p.logger.Error(ctx, "Unable to get expired mandates", zap.Error(err))
		return nil, err
	}
	mandates := []dto.ExpiredMandate{}
	for _, m := range res {
		mandates = append(mandates, dto.ExpiredMandate{
			Mandate: dto.Mandate{
				ID:                       m.ID,
				PaymentMethodID:          m.PaymentMethodID,
				PayerRefID:               m.PayerRefID,
				Status:                   constant.Status(m.Status),
				PaymentProviderMandateID: m.PaymentProviderMandateID.String,
				CreatedAt:                m.CreatedAt,
				UpdatedAt:                m.UpdatedAt,
			},
			UserSubscriptionStatus: constant.Status(m.UserSubscriptionStatus),
			UserSubscriptionPaymentMethod: struct {
				Status          constant.Status
				PaymentMethodID uuid.UUID
				ID              uuid.UUID
			}{
				Status:          constant.Status(m.UserSubscriptionPaymentMethodStatus),
				PaymentMethodID: m.ProviderID,
				ID:              m.UserSubscriptionPaymentMethodID,
			},
			Customer: struct {
				PhoneNumber string
				MerchantID  uuid.UUID
			}{
				PhoneNumber: m.PhoneNumber,
				MerchantID:  m.MerchantID,
			},
		})
	}

	return mandates, nil
}

func (p *userSubscriptionPersistence) UpdateUserMandateStatus(ctx context.Context,
	req dto.UpdateUserMandateStatusParams) (
	*dto.Mandate, error) {
	mandate, err := p.persistenceQueries.UpdateUserMandateStatus(ctx, db.UpdateUserMandateStatusParams{
		Status: db.NullSubscriptionStatus{
			SubscriptionStatus: db.SubscriptionStatus(req.Status),
			Valid:              req.Status != "",
		},
		ID:                       req.ID,
		PaymentProviderMandateID: sql.StringOrNull(req.PaymentProviderMandateID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user mandate not found")
			p.logger.Error(ctx,
				"user mandate not found",
				zap.Error(err),
				zap.Any("mandate-id", req.ID),
			)
			return nil, err
		}
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update user mandate")
		p.logger.Error(ctx,
			"unable to update user mandate", zap.Error(err))
		return nil, err
	}

	return &dto.Mandate{
		ID:                       mandate.ID,
		PaymentMethodID:          mandate.PaymentMethodID,
		PayerRefID:               mandate.PayerRefID,
		Status:                   constant.Status(mandate.Status),
		PaymentProviderMandateID: mandate.PaymentProviderMandateID.String,
		CreatedAt:                mandate.CreatedAt,
		UpdatedAt:                mandate.UpdatedAt,
	}, nil
}
func (p *userSubscriptionPersistence) GetUserMandateByID(ctx context.Context, mandateID uuid.UUID) (
	*dto.Mandate, error) {
	mandate, err := p.persistenceQueries.GetuserMandateByID(ctx, mandateID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user mandate not found")
			p.logger.Error(ctx,
				"user mandate not found",
				zap.Error(err),
				zap.Any("mandate-id", mandateID),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "Unable to get User Mandate")
		p.logger.Error(ctx, "Unable to get User Mandate", zap.Any("userSubscriptionMethodID",
			mandateID), zap.Error(err))
	}
	return &dto.Mandate{
		ID:                       mandate.ID,
		PaymentMethodID:          mandate.PaymentMethodID,
		PayerRefID:               mandate.PayerRefID,
		Status:                   constant.Status(mandate.Status),
		PaymentProviderMandateID: mandate.PaymentProviderMandateID.String,
		CreatedAt:                mandate.CreatedAt,
		UpdatedAt:                mandate.UpdatedAt,
	}, nil
}
func (p *userSubscriptionPersistence) GetUserMandateBySubscriptionPaymnetMethodID(ctx context.Context,
	subscriptionPaymentMethodID uuid.UUID) (
	*dto.Mandate, error) {
	mandate, err := p.persistenceQueries.GetUSerMandateBySubscriptionPaymentMethodID(ctx, subscriptionPaymentMethodID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user mandate not found")
			p.logger.Error(ctx,
				"user mandate not found",
				zap.Error(err),
				zap.Any("subscription-payment-method-id", subscriptionPaymentMethodID),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "Unable to get User Mandate")
		p.logger.Error(ctx, "Unable to get User Mandate", zap.Any("user-subscription-method-id",
			subscriptionPaymentMethodID), zap.Error(err))
		return nil, err
	}

	return &dto.Mandate{
		ID:                       mandate.ID,
		PaymentMethodID:          mandate.PaymentMethodID,
		PayerRefID:               mandate.PayerRefID,
		Status:                   constant.Status(mandate.Status),
		PaymentProviderMandateID: mandate.PaymentProviderMandateID.String,
		CreatedAt:                mandate.CreatedAt,
		UpdatedAt:                mandate.UpdatedAt,
	}, nil
}
