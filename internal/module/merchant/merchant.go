package merchant

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

type merchant struct {
	merchantPersistance storage.Merchant
	logger              logit.Logger
}

func InitMerchant(
	merchantPersistance storage.Merchant,
	logger logit.Logger) module.Merchant {
	return &merchant{
		merchantPersistance: merchantPersistance,
		logger:              logger,
	}
}

func (s *merchant) CreateMerchant(ctx context.Context,
	param *dto.Merchant) (*dto.Merchant, error) {

	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		s.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	if err := dto.ValidatePhone(param.PhoneNumber); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		s.logger.Error(ctx,
			"Invalid Input Phone Number", zap.Error(err))
		return nil, err
	}

	return s.merchantPersistance.CreateMerchant(ctx, param)
}
