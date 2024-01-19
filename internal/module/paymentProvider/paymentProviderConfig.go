package paymentprovider

import (
	"context"
	"paymentgateway/internal/constant/errors"
	paymentproviderconfig "paymentgateway/internal/constant/model/dto/BankIntegration/paymentProviderConfig"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type PaymentProvider struct {
	logger        logit.Logger
	persistence   storage.PaymentProvider
	paymentMethod storage.PaymentMethod
}

func Init(log logit.Logger, persistence storage.PaymentProvider,
	paymentMethod storage.PaymentMethod) module.PaymentProvider {
	return &PaymentProvider{
		logger:        log,
		persistence:   persistence,
		paymentMethod: paymentMethod,
	}
}

func (p *PaymentProvider) CreatePaymentProvider(ctx context.Context, merchantID,
	paymentMethodID string, req []byte) (*paymentproviderconfig.PaymentProviderConfig, error) {

	merchantIDUUID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
		p.logger.Error(ctx, "invalid merchant id", zap.Any("merchant-id", merchantID), zap.Error(err))
		return nil, err
	}
	paymentMethodIDUUID, err := uuid.Parse(paymentMethodID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid paymentMethod id")
		p.logger.Error(ctx, "invalid paymentMethod id", zap.Any("payment-method-id",
			paymentMethodID), zap.Error(err))
		return nil, err
	}
	paymentMethod, err := p.paymentMethod.GetPaymentMethodByID(ctx, paymentMethodIDUUID)
	if err != nil {
		return nil, err
	}
	if err := paymentproviderconfig.Validate(req, paymentMethod.Name); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid user input for creating payment provider config")
		p.logger.Error(ctx,
			"invalid user input for creating payment provider config", zap.Error(err))
		return nil, err
	}
	return p.persistence.CreatePaymentProvider(ctx, paymentproviderconfig.CreatePaymentProvider{
		MerchantID:      merchantIDUUID,
		PaymentMethodID: paymentMethodIDUUID,
		Config:          req,
	})
}
