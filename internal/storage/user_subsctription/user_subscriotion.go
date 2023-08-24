package usersubsctription

import (
	"context"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"go.uber.org/zap"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"

	"github.com/google/uuid"
)

type userSubscriptionPersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitUserSubscription(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.UserSubscription {
	return &userSubscriptionPersistance{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (s *userSubscriptionPersistance) CreateUserSubscription(ctx context.Context,
	param dto.CreateUserSubscription) (*dto.UserSubscription, error) {
	createdUserSubscription, err := s.persistenceQueries.CreateUserSubscription(ctx,
		db.CreateUserSubscriptionParams{
			CustomerID:   param.Customer.ID,
			PriceID:      param.PriceID,
			ThirdPartyID: param.ThirdPartyID,
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		s.logger.Error(ctx,
			"unable to create user subscription", zap.Error(err))
		return nil, err
	}

	//map created user subscription value to user subscription dto
	return &dto.UserSubscription{
		ID: createdUserSubscription.ID,
		Customer: &dto.Customer{
			ID:          createdUserSubscription.CustomerID,
			FullName:    createdUserSubscription.CustomerFullName.String,
			PhoneNumber: createdUserSubscription.CustomerPhone,
			Email:       createdUserSubscription.CustomerEmail.String,
			MerchantID:  createdUserSubscription.MerchantID,
			Status:      constant.Status(createdUserSubscription.CustomerStatus),
			CreatedAt:   createdUserSubscription.CustomerCreatedAt,
			UpdatedAt:   createdUserSubscription.CustomerUpdatedAt,
		},
		Price: &dto.Price{
			ID:             createdUserSubscription.PriceID,
			Name:           createdUserSubscription.PriceName,
			Amount:         createdUserSubscription.PriceAmount.Decimal,
			Description:    createdUserSubscription.PriceDescription.String,
			ProductID:      createdUserSubscription.PriceProductID,
			CurrencyID:     createdUserSubscription.PriceCurrencyID,
			Expiration:     createdUserSubscription.PriceExpiration.Time,
			Status:         constant.Status(createdUserSubscription.PriceStatus),
			Frequency:      constant.Frequency(createdUserSubscription.PriceFrequency),
			RecurringCycle: createdUserSubscription.PriceRecurringCycle.Int64,
			CreatedAt:      createdUserSubscription.PriceCreatedAt,
			UpdatedAt:      createdUserSubscription.PriceUpdatedAt,
		},
		ThirdPartyID: createdUserSubscription.ThirdPartyID,
		Status:       constant.Status(createdUserSubscription.Status),
		CreatedAt:    createdUserSubscription.CreatedAt,
		UpdatedAt:    createdUserSubscription.UpdatedAt,
	}, nil
}

func (s *userSubscriptionPersistance) GetUserSubscriptionByID(ctx context.Context,
	id uuid.UUID) (*dto.UserSubscription, error) {
	userSubscription, err := s.persistenceQueries.GetUserSubscriptionByID(ctx, id)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription is not found")
			s.logger.Warn(ctx,
				"user subscription is not found",
				zap.Error(err),
				zap.String("user-subscription-id", id.String()),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "unable to get user subscription")
		s.logger.Error(ctx,
			"unable to get user subscription", zap.Error(err))
		return nil, err
	}

	//map created user subscription value to user subscription dto
	return &dto.UserSubscription{
		ID: userSubscription.ID,
		Customer: &dto.Customer{
			ID:          userSubscription.CustomerID,
			FullName:    userSubscription.CustomerFullName.String,
			PhoneNumber: userSubscription.CustomerPhone,
			Email:       userSubscription.CustomerEmail.String,
			MerchantID:  userSubscription.MerchantID,
			Status:      constant.Status(userSubscription.CustomerStatus),
			CreatedAt:   userSubscription.CustomerCreatedAt,
			UpdatedAt:   userSubscription.CustomerUpdatedAt,
		},
		Price: &dto.Price{
			ID:             userSubscription.PriceID,
			Name:           userSubscription.PriceName,
			Amount:         userSubscription.PriceAmount.Decimal,
			Description:    userSubscription.PriceDescription.String,
			ProductID:      userSubscription.PriceProductID,
			CurrencyID:     userSubscription.PriceCurrencyID,
			Expiration:     userSubscription.PriceExpiration.Time,
			Status:         constant.Status(userSubscription.PriceStatus),
			Frequency:      constant.Frequency(userSubscription.PriceFrequency),
			RecurringCycle: userSubscription.PriceRecurringCycle.Int64,
			CreatedAt:      userSubscription.PriceCreatedAt,
			UpdatedAt:      userSubscription.PriceUpdatedAt,
		},
		ThirdPartyID: userSubscription.ThirdPartyID,
		Status:       constant.Status(userSubscription.Status),
		CreatedAt:    userSubscription.CreatedAt,
		UpdatedAt:    userSubscription.UpdatedAt,
	}, nil
}

func (s *userSubscriptionPersistance) UpdateUserSubscription(ctx context.Context,
	param dto.UserSubscription) (*dto.UserSubscription, error) {

	updatedUserSubscription, err := s.persistenceQueries.UpdateUserSubscription(ctx,
		db.UpdateUserSubscriptionParams{
			ID:       param.ID,
			LastPaid: sql.TimeOrNull(&param.LastPaid),
			Status: db.NullSubscriptionStatus{
				SubscriptionStatus: db.SubscriptionStatus(param.Status), Valid: param.Status != ""},
			NextPaymentExpected: sql.TimeOrNull(&param.NextPaymentExpected),
			TotalCyclesPaid:     sql.Int64OrNull(param.TotalCyclesPaid),
			Remark:              sql.StringOrNull(param.Remark),
			TrialStart:          sql.TimeOrNull(&param.TrialStart),
			TrialEnd:            sql.TimeOrNull(&param.TrialEnd),
			CurrentPeriodStart:  sql.TimeOrNull(&param.CurrentPeriodStart),
			CurrentPeriodEnd:    sql.TimeOrNull(&param.CurrentPeriodEnd),
			RequirePaymentInitiation: db.NullStatusBool{
				StatusBool: db.StatusBool(param.RequirePaymentInitiation),
				Valid:      param.RequirePaymentInitiation != "",
			},
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription is not found")
			s.logger.Warn(ctx,
				"user subscription is not found",
				zap.Error(err),
				zap.Any("user_subscription_id", param.ID),
			)
			return nil, err
		}
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update user subscription")
		s.logger.Error(ctx,
			"unable to update user subscription", zap.Error(err))
		return nil, err
	}

	//map created user subscription value to user subscription dto
	return &dto.UserSubscription{
		ID:                  updatedUserSubscription.ID,
		LastPaid:            updatedUserSubscription.LastPaid.Time,
		Status:              constant.Status(updatedUserSubscription.Status),
		CreatedAt:           updatedUserSubscription.CreatedAt,
		UpdatedAt:           updatedUserSubscription.UpdatedAt,
		NextPaymentExpected: updatedUserSubscription.NextPaymentExpected.Time,
		TotalCyclesPaid:     updatedUserSubscription.TotalCyclesPaid.Int64,
		TrialStart:          updatedUserSubscription.TrialStart.Time,
		TrialEnd:            updatedUserSubscription.TrialEnd.Time,
		CurrentPeriodStart:  updatedUserSubscription.CurrentPeriodStart.Time,
		CurrentPeriodEnd:    updatedUserSubscription.CurrentPeriodEnd.Time,
		CancelledAt:         updatedUserSubscription.CancelledAt.Time,
		ThirdPartyID:        updatedUserSubscription.ThirdPartyID,
	}, nil
}

func (s *userSubscriptionPersistance) GetUserSubscriptionsByMethodID(ctx context.Context, id uuid.UUID) (
	*dto.UserSubscription, error) {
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
	return &dto.UserSubscription{
		ID: userSubscription.ID,
		Customer: &dto.Customer{
			ID:          userSubscription.CustomerID,
			FullName:    userSubscription.CustomerFullName.String,
			PhoneNumber: userSubscription.CustomerPhone,
			Email:       userSubscription.CustomerEmail.String,
			MerchantID:  userSubscription.MerchantID,
			Status:      constant.Status(userSubscription.CustomerStatus),
			CreatedAt:   userSubscription.CustomerCreatedAt,
			UpdatedAt:   userSubscription.CustomerUpdatedAt,
		},
		Price: &dto.Price{
			ID:             userSubscription.PriceID,
			Name:           userSubscription.PriceName,
			Amount:         userSubscription.PriceAmount.Decimal,
			Description:    userSubscription.PriceDescription.String,
			ProductID:      userSubscription.PriceProductID,
			CurrencyID:     userSubscription.PriceCurrencyID,
			Expiration:     userSubscription.PriceExpiration.Time,
			Status:         constant.Status(userSubscription.PriceStatus),
			Frequency:      constant.Frequency(userSubscription.PriceFrequency),
			RecurringCycle: userSubscription.PriceRecurringCycle.Int64,
			CreatedAt:      userSubscription.PriceCreatedAt,
			UpdatedAt:      userSubscription.PriceUpdatedAt,
		},
		Status:                   constant.Status(userSubscription.Status),
		LastPaid:                 userSubscription.LastPaid.Time,
		NextPaymentExpected:      userSubscription.NextPaymentExpected.Time,
		TotalCyclesPaid:          userSubscription.TotalCyclesPaid.Int64,
		Remark:                   userSubscription.Remark.String,
		ProcessorInitiated:       constant.StatusBool(userSubscription.ProcessorInitiated.StatusBool),
		TrialStart:               userSubscription.TrialStart.Time,
		TrialEnd:                 userSubscription.TrialEnd.Time,
		CurrentPeriodStart:       userSubscription.CurrentPeriodStart.Time,
		CurrentPeriodEnd:         userSubscription.CurrentPeriodEnd.Time,
		CancelAtPeriodEnd:        constant.StatusBool(userSubscription.CancelAtPeriodEnd.StatusBool),
		CancelledAt:              userSubscription.CancelledAt.Time,
		RequirePaymentInitiation: constant.StatusBool(userSubscription.RequirePaymentInitiation.StatusBool),
		CreatedAt:                userSubscription.CreatedAt,
		UpdatedAt:                userSubscription.UpdatedAt,
		ThirdPartyID:             userSubscription.ThirdPartyID,
	}, nil
}

func (s *userSubscriptionPersistance) CreateUserSubscriptionPaymentMethods(ctx context.Context,
	param dto.UserSubscriptionPaymentMethod) (*dto.UserSubscriptionPaymentMethod, error) {
	createdMethod, err := s.persistenceQueries.CreateUserSubscriptionMethods(ctx,
		db.CreateUserSubscriptionMethodsParams{
			PaymentMethodID:    param.PaymentMethodID,
			UserSubscriptionID: param.UserSubscriptionID,
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription payment method")
		s.logger.Error(ctx,
			"unable to create user subscription payment method", zap.Error(err))
		return nil, err
	}

	//map created user subscription value to user subscription dto
	return &dto.UserSubscriptionPaymentMethod{
		ID:                 createdMethod.ID,
		PaymentMethodID:    createdMethod.PaymentMethodID,
		UserSubscriptionID: createdMethod.UserSubscriptionID,
		Status:             constant.Status(createdMethod.Status),
		CreatedAt:          createdMethod.CreatedAt,
		UpdatedAt:          createdMethod.UpdatedAt,
	}, nil
}
