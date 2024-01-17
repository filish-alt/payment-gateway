package paymentprovider

import (
	"context"
	"encoding/json"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	paymentproviderconfig "paymentgateway/internal/constant/model/dto/BankIntegration/paymentProviderConfig"
	"paymentgateway/internal/constant/model/dto/BankIntegration/telebirr"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/constant/state"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/gofrs/uuid"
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

func (p *PaymentProvider) CreatePaymentProvider(ctx context.Context, req paymentproviderconfig.CreatePaymentProvider) (*paymentproviderconfig.PaymentProviderConfig, error) {
	pr, err := p.db.Queries.CreatePaymentProvider(ctx, db.CreatePaymentProviderParams{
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
	config, err := p.FindConfig(pr.Config.Bytes,
		constant.PaymentProvider(paymentMethod.Name),
		uuid.UUID(req.MerchantID))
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
func (p *PaymentProvider) GetPaymentProvider(ctx context.Context, req paymentproviderconfig.CheckMerchantProviderConfig) (*paymentproviderconfig.PaymentProviderConfig, error) {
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
			return nil, nil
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
	config, err := p.FindConfig(pr.Config.Bytes,
		constant.PaymentProvider(paymentMethod.Name),
		uuid.UUID(req.MerchantID))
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
func (p *PaymentProvider) CheckPaymentProvider(ctx context.Context, req paymentproviderconfig.CheckMerchantProviderConfig) (*paymentproviderconfig.PaymentProviderConfig, bool, error) {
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
	config, err := p.FindConfig(pr.Config.Bytes,
		constant.PaymentProvider(paymentMethod.Name),
		uuid.UUID(req.MerchantID))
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
func (p *PaymentProvider) FindConfig(config []byte,
	paymentMethodName constant.PaymentProvider,
	MercahantID uuid.UUID) (interface{}, error) {
	switch paymentMethodName {
	case constant.Telebirr:
		values := telebirr.TLConfig{}
		err := json.Unmarshal(config, &values)
		if err != nil {
			return nil, fmt.Errorf("invalid config value")
		}
		err = telebirr.ValidateTelebirrConfig(values)
		if err != nil {
			return nil, err
		}
		return values, nil
	case constant.EnatBank:
		values := state.EnatBankConfig{}
		err := json.Unmarshal(config, &values)
		if err != nil {
			return nil, fmt.Errorf("invalid config value")
		}
		err = values.Validate()
		if err != nil {
			return nil, err
		}
		return values, nil
	case constant.Amharabank:
		values := state.AmharaBankConfig{}
		err := json.Unmarshal(config, &values)
		if err != nil {
			return nil, fmt.Errorf("invalid config value")
		}
		err = values.Validate()
		if err != nil {
			return nil, err
		}
		return values, nil
	case constant.EtSwitch:
		values := state.EtSwitchConfig{}
		err := json.Unmarshal(nil, &values)
		if err != nil {
			return nil, fmt.Errorf("invalid config value")
		}
		err = values.Validate()
		if err != nil {
			return nil, err
		}
		return values, nil
	case constant.Zemen:
		values := state.Zemen{}
		err := json.Unmarshal(config, &values)
		if err != nil {
			return nil, fmt.Errorf("invalid config value")
		}
		err = values.Validate()
		if err != nil {
			return nil, err
		}
		return values, nil
	case constant.MPesa:
		values := state.MPesaConfig{}
		err := json.Unmarshal(config, &values)
		if err != nil {
			return nil, fmt.Errorf("invalid config value")
		}
		err = values.Validate()
		if err != nil {
			return nil, err
		}
		return values, nil
	default:
		return nil, fmt.Errorf("payment method not supported")
	}
}
