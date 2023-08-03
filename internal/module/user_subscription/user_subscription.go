package usersubscription

import (
	"context"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/errorsp"
	"paymentgateway/platform/logger"

	"go.uber.org/zap"
)

type userSubscription struct {
	userSubscriptionPersistance storage.UserSubscription
	logger                      logger.Logger
}

func InitUserSubscription(userSubscriptionPersistance storage.UserSubscription,
	logger logger.Logger) module.UserSubscription {
	return &userSubscription{
		userSubscriptionPersistance: userSubscriptionPersistance,
		logger:                      logger,
	}
}

func (s *userSubscription) CreateUserSubscription(ctx context.Context,
	param *dto.CreateUserSubscription) (*dto.UserSubscription, error) {

	if err := param.Validate(); err != nil {
		err = errorsp.ErrInvalidUserInput.Wrap(err, "invalid user input")
		s.logger.Error(ctx, "Invalid Input", zap.Any("Create User Subscription", "Validation"), zap.Error(err))
		return nil, err
	}
	return s.userSubscriptionPersistance.CreateUserSubscription(ctx, param)
}
