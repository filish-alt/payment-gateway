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
	param dto.Merchant) (*dto.Merchant, error) {

	if err := param.Validate(); err != nil {
		err := errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		s.logger.Error(ctx,
			"Invalid Input", zap.Error(err))
		return nil, err
	}

	// check if merchant exists by license number
	check, err := s.merchantPersistance.CheckIFExist(ctx, param.LicenseNumber)
	if err != nil {
		return nil, err
	}
	if check {
		err := errors.ErrBadRequest.New("merchant already exist")
		s.logger.Error(ctx,
			"merchant already exist", zap.Error(err))
		return nil, err
	}

	return s.merchantPersistance.CreateMerchant(ctx, param)
}
