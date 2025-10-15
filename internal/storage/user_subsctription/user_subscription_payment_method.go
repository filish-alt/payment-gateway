package usersubsctription

import (
	"context"
	"encoding/json"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"

	"dev.azure.com/2f-capital/go-packages/utils.git/sql"

	"github.com/google/uuid"
	"go.uber.org/zap"
)

func (s *userSubscriptionPersistence) CreateUserSubscriptionPaymentMethod(ctx context.Context,
	req dto.CreateUserSubscriptionMethodsParams) (
	*dto.UserSubscriptionPaymentMethod, error) {
	userPaymentMethod, err := s.persistenceQueries.CreateUserSubscriptionMethods(ctx,
		db.CreateUserSubscriptionMethodsParams{
			UserSubscriptionID: req.UserSubscriptionID,
			PaymentMethodID:    req.PaymentMethodID,
			Status:             db.SubscriptionStatus(req.Status),
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create the user subscription")
		s.logger.Error(ctx,
			"unable to create the user subscription", zap.Error(err))

		return nil, err
	}

	return &dto.UserSubscriptionPaymentMethod{
		ID:                 userPaymentMethod.ID,
		UserSubscriptionID: userPaymentMethod.UserSubscriptionID,
		PaymentMethodID:    userPaymentMethod.PaymentMethodID,
		Status:             constant.Status(userPaymentMethod.Status),
		TotalCyclesPaid:    userPaymentMethod.TotalCyclesPaid.Int64,
		CreatedAt:          userPaymentMethod.CreatedAt,
		UpdatedAt:          userPaymentMethod.UpdatedAt,
	}, nil
}
func (s *userSubscriptionPersistence) UpdateUserSubscriptionPaymentMethod(ctx context.Context,
	req dto.UpdateUserSubscriptionMethodsParams) (
	*dto.UserSubscriptionPaymentMethod, error) {
	userPaymentMethod, err := s.persistenceQueries.UpdateUserSubscriptionMethods(ctx,
		db.UpdateUserSubscriptionMethodsParams{
			ID: req.ID,
			Status: db.NullSubscriptionStatus{
				SubscriptionStatus: db.SubscriptionStatus(req.Status),
				Valid:              req.Status != "",
			},
			ReasonFailed:    sql.StringOrNullPntr(req.FailureReason),
			TotalCyclesPaid: sql.Int64OrNull(req.TotalCyclesPaid),
			FailedAttempts:  sql.Int32OrNullpntr(req.FailedAttempts),
			LastFailedAt:    sql.TimeOrNullpntr(req.LastFailedAt),
			NextRetryAt:     sql.TimeOrNullpntr(req.NextRetryAt),
		})
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update the user subscription")
		s.logger.Error(ctx,
			"unable to update the user subscription", zap.Error(err))

		return nil, err
	}

	return &dto.UserSubscriptionPaymentMethod{
		ID:                 userPaymentMethod.ID,
		UserSubscriptionID: userPaymentMethod.UserSubscriptionID,
		PaymentMethodID:    userPaymentMethod.PaymentMethodID,
		Status:             constant.Status(userPaymentMethod.Status),
		TotalCyclesPaid:    userPaymentMethod.TotalCyclesPaid.Int64,
		FailedAttempts:     userPaymentMethod.FailedAttempts.Int32,
		LastFailedAt:       userPaymentMethod.LastFailedAt.Time,
		NextRetryAt:        userPaymentMethod.NextRetryAt.Time,
		FailureReason:      userPaymentMethod.ReasonFailed.String,
		CreatedAt:          userPaymentMethod.CreatedAt,
		UpdatedAt:          userPaymentMethod.UpdatedAt,
	}, nil
}
func (s *userSubscriptionPersistence) GetUserSubscriptionMethodByUserSubIDandStatus(ctx context.Context,
	req dto.GetusersubscriptionMethodsParams) (
	*dto.UserSubscriptionPaymentMethod, error) {
	usermethod, err := s.persistenceQueries.GetusersubscriptionMethods(ctx, db.GetusersubscriptionMethodsParams{
		UserSubscriptionID: req.UserSubscriptionID,
		Status:             db.SubscriptionStatus(req.Status),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription with the specified status not found")
			s.logger.Warn(ctx,
				"user subscription with the specified status not found",
				zap.Error(err),
				zap.Any("user_subscription_id", req.UserSubscriptionID),
				zap.Any("status", req.Status),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get the user subscription with the specified status")
		s.logger.Error(ctx, "unable to get the user subscription with the specified status",
			zap.Any("userSubscriptionID", req.UserSubscriptionID),
			zap.Any("status", req.Status),
			zap.Error(err))
	}

	return &dto.UserSubscriptionPaymentMethod{
		ID:                 usermethod.ID,
		UserSubscriptionID: usermethod.UserSubscriptionID,
		PaymentMethodID:    usermethod.PaymentMethodID,
		Status:             constant.Status(usermethod.Status),
		TotalCyclesPaid:    usermethod.TotalCyclesPaid.Int64,
		CreatedAt:          usermethod.CreatedAt,
		UpdatedAt:          usermethod.UpdatedAt,
		FailedAttempts:     usermethod.FailedAttempts.Int32,
		LastFailedAt:       usermethod.LastFailedAt.Time,
		NextRetryAt:        usermethod.NextRetryAt.Time,
		FailureReason:      usermethod.ReasonFailed.String,
	}, nil
}

func (s *userSubscriptionPersistence) GetUserSubscriptionsByMethodID(ctx context.Context, id uuid.UUID) (
	*dto.UserSubscription, error) {
	userSubscription, err := s.persistenceQueries.GetUserSubscriptionsByMethodID(ctx, id)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription not found")
			s.logger.Error(ctx,
				"user subscription not found",
				zap.Error(err),
				zap.Any("user-subscription-method-id", id),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "Unable to get usersubscription")
		s.logger.Error(ctx, "Unable to get usersubscription", zap.Any("user-subscription-method-id", id),
			zap.Error(err))

		return nil, err
	}

	extraMap := make(map[string]any)
	if userSubscription.Extra.Bytes != nil {
		if err := json.Unmarshal(userSubscription.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			s.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(userSubscription.Extra.Bytes)))

			return nil, err
		}
	}

	priceExtraMap := make(map[string]any)
	if userSubscription.PriceExtra.Bytes != nil {
		if err := json.Unmarshal(userSubscription.PriceExtra.Bytes, &priceExtraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal price extra fields")
			s.logger.Error(ctx,
				"unable to unmarshal price extra fields", zap.Error(err),
				zap.String("extra", string(userSubscription.PriceExtra.Bytes)))

			return nil, err
		}
	}

	return &dto.UserSubscription{
		ID: userSubscription.ID,
		Customer: dto.Customer{
			ID:          userSubscription.CustomerID,
			FullName:    userSubscription.CustomerFullName.String,
			PhoneNumber: userSubscription.CustomerPhone,
			Email:       userSubscription.CustomerEmail.String,
			MerchantID:  userSubscription.MerchantID,
			Status:      constant.Status(userSubscription.CustomerStatus),
			CreatedAt:   userSubscription.CustomerCreatedAt,
			UpdatedAt:   userSubscription.CustomerUpdatedAt,
		},
		Price: dto.Price{
			ID:                     userSubscription.PriceID,
			Name:                   userSubscription.PriceName,
			Amount:                 userSubscription.PriceAmount,
			Description:            userSubscription.PriceDescription.String,
			ProductID:              userSubscription.PriceProductID,
			CurrencyID:             userSubscription.PriceCurrencyID,
			Expiration:             userSubscription.PriceExpiration.Time,
			Status:                 constant.Status(userSubscription.PriceStatus),
			Frequency:              constant.Frequency(userSubscription.PriceFrequency),
			RecurringCycle:         userSubscription.PriceRecurringCycle,
			CreatedAt:              userSubscription.PriceCreatedAt,
			UpdatedAt:              userSubscription.PriceUpdatedAt,
			FrequencyInterval:      userSubscription.PriceFrequencyInterval,
			Extra:                  priceExtraMap,
			GracePeriod:            userSubscription.PriceGracePeriod,
			SurchargeMerchant:      constant.StatusBool(userSubscription.PriceSurchargeMerchant.StatusBool),
			ImmediateCancelRequire: constant.StatusBool(userSubscription.PriceImmediateCancelRequire),
			ServiceID:              userSubscription.PriceServiceID.String,
		},
		ThirdPartyID:        userSubscription.ThirdPartyID.String,
		Status:              constant.Status(userSubscription.Status),
		CreatedAt:           userSubscription.CreatedAt,
		UpdatedAt:           userSubscription.UpdatedAt,
		LastPaid:            userSubscription.LastPaid.Time,
		NextPaymentExpected: userSubscription.NextPaymentExpected.Time,
		TotalCyclesPaid:     userSubscription.TotalCyclesPaid.Int64,
		Remark:              userSubscription.Remark.String,
		ProcessorInitiated:  constant.StatusBool(userSubscription.ProcessorInitiated.StatusBool),
		TrialStart:          userSubscription.TrialStart.Time,
		TrialEnd:            userSubscription.TrialEnd.Time,
		CurrentPeriodStart:  userSubscription.CurrentPeriodStart.Time,
		CurrentPeriodEnd:    userSubscription.CurrentPeriodEnd.Time,
		CancelledAt:         userSubscription.CancelledAt.Time,
		CancelAtPeriodEnd:   constant.StatusBool(userSubscription.CancelAtPeriodEnd.StatusBool),
		Extra:               extraMap,
		CallBackURL:         userSubscription.CallBackUrl,
		ReturnURL:           userSubscription.ReturnUrl,
		DiscountID:          userSubscription.DiscountID.UUID,
	}, nil
}

func (s *userSubscriptionPersistence) GetUserSubscriptionPaymentMethodByID(ctx context.Context,
	id uuid.UUID) (*dto.UserSubscriptionPaymentMethod, error) {
	usermethod, err := s.persistenceQueries.GetUserSubscriptionPaymentMethodByID(ctx, id)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription method not found")
			s.logger.Error(ctx,
				"user subscription method not found",
				zap.Error(err),
				zap.Any("user_subscription_payment_method_id", id),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "Unable to get user subscription method")
		s.logger.Error(ctx, "Unable to get user subscription method", zap.Any("userSubscriptionMethodID",
			id), zap.Error(err))
	}

	return &dto.UserSubscriptionPaymentMethod{
		ID:                 usermethod.ID,
		UserSubscriptionID: usermethod.UserSubscriptionID,
		PaymentMethodID:    usermethod.PaymentMethodID,
		Status:             constant.Status(usermethod.Status),
		TotalCyclesPaid:    usermethod.TotalCyclesPaid.Int64,
		CreatedAt:          usermethod.CreatedAt,
		UpdatedAt:          usermethod.UpdatedAt,
		FailedAttempts:     usermethod.FailedAttempts.Int32,
		LastFailedAt:       usermethod.LastFailedAt.Time,
		NextRetryAt:        usermethod.NextRetryAt.Time,
		FailureReason:      usermethod.ReasonFailed.String,
	}, nil
}
