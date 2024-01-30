package paymentprovider

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	paymentproviderconfig "paymentgateway/internal/constant/model/dto/BankIntegration/paymentProviderConfig"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"go.uber.org/zap"
)

type PaymentProvider struct {
	db     persistencedb.PersistenceDB
	logger logit.Logger
}

func Init(db persistencedb.PersistenceDB, log logit.Logger) storage.PaymentProvider {
	return &PaymentProvider{
		logger: log,
		db:     db,
	}
}

func (p *PaymentProvider) CreatePaymentProvider(ctx context.Context,
	req paymentproviderconfig.CreatePaymentProvider) (
	*paymentproviderconfig.PaymentProviderConfig, error) {
	pr, err := p.db.Queries.CreatePaymentProvider(ctx,
		db.CreatePaymentProviderParams{
			MerchantID:      req.MerchantID,
			PaymentMethodID: req.PaymentMethodID,
			Config:          sql.MapJSONOrNull(req.Config),
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err,
			"unable to create payment provider configuration")
		p.logger.Error(ctx,
			"unable to create payment provider configuration", zap.Error(err))
		return nil, err
	}
	paymentMethod, err := p.db.Queries.GetPaymentMethodByID(ctx,
		req.PaymentMethodID)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"error getting payment method")
		p.logger.Error(ctx,
			"error getting payment method",
			zap.String("payment-method-id",
				req.PaymentMethodID.String()),
			zap.Error(err))
		return nil, err
	}
	config, err := paymentproviderconfig.FindConfig(pr.Config.Bytes,
		constant.PaymentProvider(paymentMethod.Name))
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"error marshalint payment provider configuration")
		p.logger.Error(ctx,
			"error marshalint payment provider configuration",
			zap.Error(err))
		return nil, err
	}

	return &paymentproviderconfig.PaymentProviderConfig{
		ID:              pr.ID,
		MerchantID:      pr.MerchantID,
		PaymentMethodID: pr.PaymentMethodID,
		Config:          config,
		Status:          constant.Status(pr.Status),
		CreatedAt:       pr.CreatedAt,
		UpdatedAt:       pr.UpdatedAt,
	}, nil
}
func (p *PaymentProvider) GetPaymentProvider(ctx context.Context,
	req paymentproviderconfig.CheckMerchantProviderConfig) (
	*paymentproviderconfig.PaymentProviderConfig, error) {
	pr, err := p.db.Queries.CheckMerchantProviderConfig(ctx,
		db.CheckMerchantProviderConfigParams{
			MerchantID:      req.MerchantID,
			PaymentMethodID: req.PaymentMethodID,
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "payment provider config is not found")
			p.logger.Error(ctx,
				"payment provider config is not found",
				zap.Error(err),
				zap.String("payment-method-id", req.PaymentMethodID.String()),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to get merchant payment provider configuration")
		p.logger.Error(ctx,
			"unable to get merchant payment provider configuration",
			zap.String("merchant-id", req.MerchantID.String()),
			zap.Error(err))
		return nil, err
	}
	paymentMethod, err := p.db.Queries.GetPaymentMethodByID(ctx,
		req.PaymentMethodID)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"error getting payment method")
		p.logger.Error(ctx,
			"error getting payment method",
			zap.String("payment-method-id",
				req.PaymentMethodID.String()),
			zap.Error(err))
		return nil, err
	}
	config, err := paymentproviderconfig.FindConfig(pr.Config.Bytes,
		constant.PaymentProvider(paymentMethod.Name))
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"error marshalint payment provider configuration")
		p.logger.Error(ctx,
			"error marshalint payment provider configuration",
			zap.Error(err))
		return nil, err
	}
	return &paymentproviderconfig.PaymentProviderConfig{
		ID:              pr.ID,
		MerchantID:      pr.MerchantID,
		PaymentMethodID: pr.PaymentMethodID,
		Config:          config,
		Status:          constant.Status(pr.Status),
		CreatedAt:       pr.CreatedAt,
		UpdatedAt:       pr.UpdatedAt,
	}, nil
}
func (p *PaymentProvider) CheckPaymentProvider(ctx context.Context,
	req paymentproviderconfig.CheckMerchantProviderConfig) (
	*paymentproviderconfig.PaymentProviderConfig, bool, error) {
	pr, err := p.db.Queries.CheckMerchantProviderConfig(ctx,
		db.CheckMerchantProviderConfigParams{
			MerchantID:      req.MerchantID,
			PaymentMethodID: req.PaymentMethodID,
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			return nil, false, nil
		}
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to get merchant payment provider configuration")
		p.logger.Error(ctx,
			"unable to get merchant payment provider configuration",
			zap.String("merchant-id", req.MerchantID.String()),
			zap.Error(err))
		return nil, false, err
	}
	paymentMethod, err := p.db.Queries.GetPaymentMethodByID(ctx,
		req.PaymentMethodID)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"error getting payment method")
		p.logger.Error(ctx,
			"error getting payment method",
			zap.String("payment-method-id",
				req.PaymentMethodID.String()),
			zap.Error(err))
		return nil, false, err
	}
	config, err := paymentproviderconfig.FindConfig(pr.Config.Bytes,
		constant.PaymentProvider(paymentMethod.Name))
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"error marshalint payment provider configuration")
		p.logger.Error(ctx,
			"error marshalint payment provider configuration",
			zap.Error(err))
		return nil, false, err
	}
	return &paymentproviderconfig.PaymentProviderConfig{
		ID:              pr.ID,
		MerchantID:      pr.MerchantID,
		PaymentMethodID: pr.PaymentMethodID,
		Config:          config,
		Status:          constant.Status(pr.Status),
		CreatedAt:       pr.CreatedAt,
		UpdatedAt:       pr.UpdatedAt,
	}, true, nil
}
