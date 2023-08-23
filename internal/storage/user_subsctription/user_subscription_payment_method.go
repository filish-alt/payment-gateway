package usersubsctription

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (u *userSubscriptionPersistance) CreateUserSubscriptionPaymentMethod(ctx context.Context,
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
func (u *userSubscriptionPersistance) UpdateUserSubscriptionPaymentMethod(ctx context.Context,
	req dto.UpdateUserSubscriptionMethodsParams) (
	*dto.UserSubscriptionPaymentMethod, error) {
	userPaymentMethod, err := u.persistenceQueries.UpdateUserSubscriptionMethods(ctx,
		db.UpdateUserSubscriptionMethodsParams{
			Status: db.SubscriptionStatus(req.Status),
			ID:     req.ID,
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription method is not found")
			u.logger.Warn(ctx,
				"user subscription method is not found",
				zap.Error(err),
				zap.Any("user_subscription_method_id", req.ID),
			)
			return nil, err
		}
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
func (u *userSubscriptionPersistance) GetUserSubscriptionMethodByUserSubIDandStatus(ctx context.Context,
	req dto.GetusersubscriptionMethodsParams) (
	*dto.UserSubscriptionPaymentMethod, error) {
	usermethod, err := u.persistenceQueries.GetusersubscriptionMethods(ctx, db.GetusersubscriptionMethodsParams{
		UserSubscriptionID: req.UserSubscriptionID,
		Status:             db.SubscriptionStatus(req.Status),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription method is not found")
			u.logger.Warn(ctx,
				"user subscription method is not found",
				zap.Error(err),
				zap.Any("user_subscription_id", req.UserSubscriptionID),
			)
			return nil, err
		}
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
func (s *userSubscriptionPersistance) UpdateActiveMethod(ctx context.Context,
	subscriptionID uuid.UUID) (*dto.UserSubscriptionPaymentMethod, error) {
	method, err := s.persistenceQueries.UpdateActiveMethods(ctx, uuid.UUID(subscriptionID))
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription is not found")
			s.logger.Warn(ctx,
				"user subscription is not found",
				zap.Error(err))
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "unable to get active user subscription payment methods")
		s.logger.Error(ctx,
			"unable to update payment methods", zap.Error(err))
		return nil, err
	}

	return &dto.UserSubscriptionPaymentMethod{
		ID:                 method.ID,
		UserSubscriptionID: method.UserSubscriptionID,
		PaymentMethodID:    method.PaymentMethodID,
		Status:             dto.SubscriptionStatus(method.Status),
		CreatedAt:          method.CreatedAt,
		UpdatedAt:          method.UpdatedAt,
	}, nil
}

func (s *userSubscriptionPersistance) GetUserSubscriptionsByMethodID(ctx context.Context, id uuid.UUID) (
	*dto.GetUserSubscriptionPaymentMethod, error) {
	userSubscription, err := s.persistenceQueries.GetUserSubscriptionsByMethodID(ctx, id)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription is not found")
			s.logger.Warn(ctx,
				"user subscription is not found",
				zap.Error(err),
				zap.Any("user_subscription_method_id", id),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "Unable to get usersubscription")
		s.logger.Error(ctx, "Unable to get usersubscription", zap.Any("userSubscriptionMethodID",
			id), zap.Error(err))
	}

	//bind customer data to dto
	customer := dto.Customer{}
	err = json.Unmarshal(userSubscription.Customer.Bytes, &customer)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to bind customer json to customer dto")
		s.logger.Error(ctx,
			"unable to bind customer json to customer dto", zap.Error(err))
		return nil, err
	}
	//bind user subscription data to dto
	subscription := dto.UserSubscription{}
	err = json.Unmarshal(userSubscription.UserSubscription.Bytes, &subscription)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to bind user subscription json to user subscription dto")
		s.logger.Error(ctx,
			"unable to bind user subscription json to user subscription dto", zap.Error(err))
		return nil, err
	}

	//bind customer data to dto
	method := dto.PaymentMethod{}
	err = json.Unmarshal(userSubscription.PaymentMethod.Bytes, &method)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to bind payment methods json to payment method dto")
		s.logger.Error(ctx,
			"unable to bind payment methods json to payment method dto", zap.Error(err))
		return nil, err
	}

	//bind price data to dto
	price := dto.Price{}
	err = json.Unmarshal(userSubscription.Price.Bytes, &price)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to bind price  json to price  dto")
		s.logger.Error(ctx,
			"unable to bind price  json to price  dto", zap.Error(err))
		return nil, err
	}
	subscription.Customer = &customer
	subscription.Subscription = &price

	return &dto.GetUserSubscriptionPaymentMethod{
		ID:               userSubscription.ID,
		UserSubscription: subscription,
		PaymentMethod:    method,
		Status:           dto.SubscriptionStatus(userSubscription.Status),
	}, nil
}
