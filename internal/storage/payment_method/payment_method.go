package paymentmethod

import (
	"context"
	"database/sql"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type paymentMethodPersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitPaymentMethod(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.PaymentMethod {
	return &paymentMethodPersistance{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (p *paymentMethodPersistance) GetPaymentMethodByID(ctx context.Context,
	id uuid.UUID) (*dto.PaymentMethod, error) {

	paymentMethod, err := p.persistenceQueries.GetPaymentMethodByID(ctx, id)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get payment method")
		p.logger.Named("Get Payment Method ByID Storage").Error(ctx,
			"unable to get payment method", zap.Error(err))
		return nil, err
	}

	return &dto.PaymentMethod{
		ID:               paymentMethod.ID,
		Name:             paymentMethod.Name,
		Logo:             paymentMethod.Logo,
		Status:           dto.Status(paymentMethod.Status),
		WebSupport:       dto.StatusBool(paymentMethod.WebSupport),
		BillSupport:      dto.StatusBool(paymentMethod.BillSupport),
		RecurringSupport: dto.StatusBool(paymentMethod.RecurringSupport),
		PayoutSupport:    dto.StatusBool(paymentMethod.PayoutSupport),
		CreatedAt:        paymentMethod.CreatedAt,
		UpdatedAt:        paymentMethod.UpdatedAt,
	}, nil

}

func (p *paymentMethodPersistance) CreatePaymentMethod(ctx context.Context,
	param *dto.PaymentMethod) (*dto.PaymentMethod, error) {

	paymentMethod, err := p.persistenceQueries.CreatePaymentMethod(ctx, db.CreatePaymentMethodParams{
		Label:            param.Label,
		Name:             param.Name,
		Logo:             param.Logo,
		Status:           db.Status(param.Status),
		WebSupport:       db.StatusBool(param.WebSupport),
		BillSupport:      db.StatusBool(param.BillSupport),
		RecurringSupport: db.StatusBool(param.RecurringSupport),
		PayoutSupport:    db.StatusBool(param.PayoutSupport),
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create payment method")
		p.logger.Named("Create Payment Method Storage").Error(ctx,
			"unable to create payment method", zap.Error(err))
		return nil, err
	}

	return &dto.PaymentMethod{
		ID:               paymentMethod.ID,
		Name:             paymentMethod.Name,
		Logo:             paymentMethod.Logo,
		Status:           dto.Status(paymentMethod.Status),
		WebSupport:       dto.StatusBool(paymentMethod.WebSupport),
		BillSupport:      dto.StatusBool(paymentMethod.BillSupport),
		RecurringSupport: dto.StatusBool(paymentMethod.RecurringSupport),
		PayoutSupport:    dto.StatusBool(paymentMethod.PayoutSupport),
		CreatedAt:        paymentMethod.CreatedAt,
		UpdatedAt:        paymentMethod.UpdatedAt,
	}, nil
}

func (p *paymentMethodPersistance) UpdatePaymentMethod(ctx context.Context,
	param *dto.PaymentMethod) (*dto.PaymentMethod, error) {

	paymentMethod, err := p.persistenceQueries.UpdatePaymentMethod(ctx, db.UpdatePaymentMethodParams{
		ID:               param.ID,
		Label:            sql.NullString{String: param.Label, Valid: param.Label != ""},
		Name:             sql.NullString{String: param.Name, Valid: param.Name != ""},
		Logo:             sql.NullString{String: param.Logo, Valid: param.Logo != ""},
		Status:           db.NullStatus{Status: db.Status(param.Status), Valid: param.Status != ""},
		WebSupport:       db.NullStatusBool{StatusBool: db.StatusBool(param.WebSupport), Valid: param.WebSupport != ""},
		BillSupport:      db.NullStatusBool{StatusBool: db.StatusBool(param.BillSupport), Valid: param.BillSupport != ""},
		RecurringSupport: db.NullStatusBool{StatusBool: db.StatusBool(param.RecurringSupport), Valid: param.RecurringSupport != ""},
		PayoutSupport:    db.NullStatusBool{StatusBool: db.StatusBool(param.PayoutSupport), Valid: param.PayoutSupport != ""},
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to update payment method")
		p.logger.Named("Update Payment Method Storage").Error(ctx,
			"unable to update payment method", zap.Error(err))
		return nil, err
	}

	return &dto.PaymentMethod{
		ID:               paymentMethod.ID,
		Name:             paymentMethod.Name,
		Logo:             paymentMethod.Logo,
		Status:           dto.Status(paymentMethod.Status),
		WebSupport:       dto.StatusBool(paymentMethod.WebSupport),
		BillSupport:      dto.StatusBool(paymentMethod.BillSupport),
		RecurringSupport: dto.StatusBool(paymentMethod.RecurringSupport),
		PayoutSupport:    dto.StatusBool(paymentMethod.PayoutSupport),
		CreatedAt:        paymentMethod.CreatedAt,
		UpdatedAt:        paymentMethod.UpdatedAt,
	}, nil
}
