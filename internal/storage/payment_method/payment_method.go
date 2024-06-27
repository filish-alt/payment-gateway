package paymentmethod

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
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
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payment method is not found")
			p.logger.Error(ctx,
				"payment method is not found",
				zap.Error(err),
				zap.String("payment-method-id", id.String()),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "error getting payment method")
		p.logger.Error(ctx,
			"error getting payment method", zap.String("payment-method-id", id.String()), zap.Error(err))
		return nil, err
	}

	return &dto.PaymentMethod{
		ID:                       paymentMethod.ID,
		Name:                     constant.PaymentProvider(paymentMethod.Name),
		Logo:                     paymentMethod.Logo,
		Status:                   constant.Status(paymentMethod.Status),
		WebSupport:               constant.StatusBool(paymentMethod.WebSupport),
		BillSupport:              constant.StatusBool(paymentMethod.BillSupport),
		RecurringSupport:         constant.StatusBool(paymentMethod.RecurringSupport),
		PayoutSupport:            constant.StatusBool(paymentMethod.PayoutSupport),
		RequirePaymentInitiation: constant.StatusBool(paymentMethod.RequirePaymentInitiation),
		CreatedAt:                paymentMethod.CreatedAt,
		UpdatedAt:                paymentMethod.UpdatedAt,
		Label:                    paymentMethod.Label,
		RequireAccount:           constant.StatusBool(paymentMethod.RequireAccount),
	}, nil

}
func (p *paymentMethodPersistance) GetPaymentMethodByDetail(ctx context.Context,
	name constant.PaymentProvider) (*dto.PaymentMethod, error) {

	paymentMethod, err := p.persistenceQueries.GetPaymentMethodDetail(ctx, string(name))
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payment method is not found")
			p.logger.Error(ctx,
				"payment method is not found",
				zap.Error(err),
				zap.String("payment-method-name", string(name)),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "error getting payment method")
		p.logger.Error(ctx,
			"error getting payment method", zap.String("payment-method-name", string(name)), zap.Error(err))
		return nil, err
	}

	return &dto.PaymentMethod{
		ID:                       paymentMethod.ID,
		Name:                     constant.PaymentProvider(paymentMethod.Name),
		Logo:                     paymentMethod.Logo,
		Status:                   constant.Status(paymentMethod.Status),
		WebSupport:               constant.StatusBool(paymentMethod.WebSupport),
		BillSupport:              constant.StatusBool(paymentMethod.BillSupport),
		RecurringSupport:         constant.StatusBool(paymentMethod.RecurringSupport),
		PayoutSupport:            constant.StatusBool(paymentMethod.PayoutSupport),
		RequirePaymentInitiation: constant.StatusBool(paymentMethod.RequirePaymentInitiation),
		CreatedAt:                paymentMethod.CreatedAt,
		UpdatedAt:                paymentMethod.UpdatedAt,
		Label:                    paymentMethod.Label,
		RequireAccount:           constant.StatusBool(paymentMethod.RequireAccount),
	}, nil

}

func (p *paymentMethodPersistance) CreatePaymentMethod(ctx context.Context,
	param *dto.PaymentMethod) (*dto.PaymentMethod, error) {

	paymentMethod, err := p.persistenceQueries.CreatePaymentMethod(ctx, db.CreatePaymentMethodParams{
		Label:                    param.Label,
		Name:                     string(param.Name),
		Logo:                     param.Logo,
		Status:                   db.Status(param.Status),
		WebSupport:               db.StatusBool(param.WebSupport),
		BillSupport:              db.StatusBool(param.BillSupport),
		RecurringSupport:         db.StatusBool(param.RecurringSupport),
		RequirePaymentInitiation: db.StatusBool(param.RequirePaymentInitiation),
		PayoutSupport:            db.StatusBool(param.PayoutSupport),
		RequireAccount:           db.StatusBool(param.RequireAccount),
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create payment method")
		p.logger.Named("Create Payment Method Storage").Error(ctx,
			"unable to create payment method", zap.Error(err))
		return nil, err
	}

	return &dto.PaymentMethod{
		ID:                       paymentMethod.ID,
		Name:                     constant.PaymentProvider(paymentMethod.Name),
		Logo:                     paymentMethod.Logo,
		Status:                   constant.Status(paymentMethod.Status),
		WebSupport:               constant.StatusBool(paymentMethod.WebSupport),
		BillSupport:              constant.StatusBool(paymentMethod.BillSupport),
		RecurringSupport:         constant.StatusBool(paymentMethod.RecurringSupport),
		RequirePaymentInitiation: constant.StatusBool(paymentMethod.RequirePaymentInitiation),
		PayoutSupport:            constant.StatusBool(paymentMethod.PayoutSupport),
		CreatedAt:                paymentMethod.CreatedAt,
		UpdatedAt:                paymentMethod.UpdatedAt,
		RequireAccount:           constant.StatusBool(paymentMethod.RequireAccount),
	}, nil
}

func (p *paymentMethodPersistance) UpdatePaymentMethod(ctx context.Context,
	param *dto.PaymentMethod) (*dto.PaymentMethod, error) {

	paymentMethod, err := p.persistenceQueries.UpdatePaymentMethod(ctx, db.UpdatePaymentMethodParams{
		ID:         param.ID,
		Label:      sql.StringOrNull(param.Label),
		Name:       sql.StringOrNull(string(param.Name)),
		Logo:       sql.StringOrNull(param.Logo),
		Status:     db.NullStatus{Status: db.Status(param.Status), Valid: param.Status != ""},
		WebSupport: db.NullStatusBool{StatusBool: db.StatusBool(param.WebSupport), Valid: param.WebSupport != ""},
		BillSupport: db.NullStatusBool{
			StatusBool: db.StatusBool(param.BillSupport),
			Valid:      param.BillSupport != "",
		},
		RecurringSupport: db.NullStatusBool{
			StatusBool: db.StatusBool(param.RecurringSupport),
			Valid:      param.RecurringSupport != "",
		},
		PayoutSupport: db.NullStatusBool{
			StatusBool: db.StatusBool(param.PayoutSupport),
			Valid:      param.PayoutSupport != "",
		},
	})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to update payment method")
		p.logger.Named("Update Payment Method Storage").Error(ctx,
			"unable to update payment method", zap.Error(err))
		return nil, err
	}

	return &dto.PaymentMethod{
		ID:                       paymentMethod.ID,
		Name:                     constant.PaymentProvider(paymentMethod.Name),
		Logo:                     paymentMethod.Logo,
		Status:                   constant.Status(paymentMethod.Status),
		WebSupport:               constant.StatusBool(paymentMethod.WebSupport),
		BillSupport:              constant.StatusBool(paymentMethod.BillSupport),
		RecurringSupport:         constant.StatusBool(paymentMethod.RecurringSupport),
		RequirePaymentInitiation: constant.StatusBool(paymentMethod.RequirePaymentInitiation),
		PayoutSupport:            constant.StatusBool(paymentMethod.PayoutSupport),
		RequireAccount:           constant.StatusBool(paymentMethod.RequireAccount),
		CreatedAt:                paymentMethod.CreatedAt,
		UpdatedAt:                paymentMethod.UpdatedAt,
	}, nil
}

func (p *paymentMethodPersistance) GetAllPaymentMethods(ctx context.Context,
	param pagewave.FilterParams) ([]dto.PaymentMethod, *response.MetaData, error) {

	paymentMethod, metadata, err := p.persistenceQueries.GetAllPaymentMethods(ctx, param)

	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "error unable to get the list of payment methods")
		p.logger.Error(ctx,
			"error unable to get the list of payment methods", zap.Error(err))
		return nil, nil, err
	}

	return paymentMethod, metadata, nil

}
func (p *paymentMethodPersistance) VerifyPaymentMethods(ctx context.Context, pm []uuid.UUID) (bool, error) {
	paymentMethod, _, err := p.GetAllPaymentMethods(ctx, pagewave.FilterParams{})
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "error unable to get the list of payment methods")
		p.logger.Error(ctx,
			"error unable to get the list of payment methods", zap.Error(err))
		return false, err
	}
	for _, v := range pm {
		if !contains(paymentMethod, v) {
			return false, nil
		}
	}
	return true, nil
}

func contains(pm []dto.PaymentMethod, id uuid.UUID) bool {
	for _, v := range pm {
		if v.ID == id {
			return true
		}
	}
	return false
}
