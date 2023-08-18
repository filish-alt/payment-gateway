package usersubscriptionpaymentmethod

import (
	"context"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"go.uber.org/zap"
)

type userSubscriptionpaymentMethodPersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitMandate(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.UserSubscriptionPaymentMethod {
	return &userSubscriptionpaymentMethodPersistance{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}
func (u *userSubscriptionpaymentMethodPersistance) CreateUserSubscriptionPaymentMethod(ctx context.Context,
	req dto.CreateUserSubscriptionMethodsParams) (
	*dto.UserSubscriptionPaymentMethod, error) {
	userPaymentMethod, err := u.persistenceQueries.CreateUserSubscriptionMethods(ctx,
		db.CreateUserSubscriptionMethodsParams{
			UserSubscriptionID: req.UserSubscriptionID,
			PaymentMethodID:    req.PaymentMethodID,
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create user mandate")
		u.logger.Error(ctx,
			"unable to create user mandate", zap.Error(err))
		return nil, err
	}

	return &dto.UserSubscriptionPaymentMethod{
		ID:                 userPaymentMethod.ID,
		UserSubscriptionID: userPaymentMethod.UserSubscriptionID,
		PaymentMethodID:    userPaymentMethod.PaymentMethodID,
		Status:             dto.SubscriptionStatus(userPaymentMethod.Status),
		CreatedAt:          userPaymentMethod.CreatedAt,
		UpdatedAt:          userPaymentMethod.UpdatedAt,
	}, nil
}
func (u *userSubscriptionpaymentMethodPersistance) UpdateUserSubscriptionPaymentMethod(ctx context.Context,
	req dto.UpdateUserSubscriptionMethodsParams) (
	*dto.UserSubscriptionPaymentMethod, error) {
	userPaymentMethod, err := u.persistenceQueries.UpdateUserSubscriptionMethods(ctx,
		db.UpdateUserSubscriptionMethodsParams{
			Status: db.SubscriptionStatus(req.Status),
			ID:     req.ID,
		})
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to create user mandate")
		u.logger.Error(ctx,
			"unable to create user mandate", zap.Error(err))
		return nil, err
	}

	return &dto.UserSubscriptionPaymentMethod{
		ID:                 userPaymentMethod.ID,
		UserSubscriptionID: userPaymentMethod.UserSubscriptionID,
		PaymentMethodID:    userPaymentMethod.PaymentMethodID,
		Status:             dto.SubscriptionStatus(userPaymentMethod.Status),
		CreatedAt:          userPaymentMethod.CreatedAt,
		UpdatedAt:          userPaymentMethod.UpdatedAt,
	}, nil
}
func (u *userSubscriptionpaymentMethodPersistance) GetUserSubscriptionMethodByUserSubIDandStatus(ctx context.Context,
	req dto.GetusersubscriptionMethodsParams) (
	*dto.UserSubscriptionPaymentMethod, error) {
	usermethod, err := u.persistenceQueries.GetusersubscriptionMethods(ctx, db.GetusersubscriptionMethodsParams{
		UserSubscriptionID: req.UserSubscriptionID,
		Status:             db.SubscriptionStatus(req.Status),
	})
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "Unable to get usersubscription methods")
		u.logger.Error(ctx, "Unable to get usersubscription methods", zap.Any("userSubscriptionID",
			req.UserSubscriptionID), zap.Any("status", req.Status), zap.Error(err))
	}
	return &dto.UserSubscriptionPaymentMethod{
		ID:                 usermethod.ID,
		UserSubscriptionID: usermethod.UserSubscriptionID,
		PaymentMethodID:    usermethod.PaymentMethodID,
		Status:             dto.SubscriptionStatus(usermethod.Status),
		CreatedAt:          usermethod.CreatedAt,
		UpdatedAt:          usermethod.UpdatedAt,
	}, nil
}
