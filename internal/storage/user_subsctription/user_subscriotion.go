package usersubsctription

import (
	"context"
	"database/sql"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"go.uber.org/zap"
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
	param *dto.CreateUserSubscription) (*dto.UserSubscription, error) {
	createdUserSubscription, err := s.persistenceQueries.CreateUserSubscription(ctx,
		db.CreateUserSubscriptionParams{
			CustomerID: param.Customer.ID,
			PriceID:    param.PriceID,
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
			Status:      dto.Status(createdUserSubscription.CustomerStatus),
			CreatedAt:   createdUserSubscription.CustomerCreatedAt,
			UpdatedAt:   createdUserSubscription.CustomerUpdatedAt,
		},
		Subscription: &dto.Price{
			ID:             createdUserSubscription.PriceID,
			Name:           createdUserSubscription.PriceName,
			Amount:         createdUserSubscription.PriceAmount.Decimal,
			Description:    createdUserSubscription.PriceDescription.String,
			ProductID:      createdUserSubscription.PriceProductID,
			CurrencyID:     createdUserSubscription.PriceCurrencyID,
			Expiration:     createdUserSubscription.PriceExpiration.Time,
			Status:         dto.Status(createdUserSubscription.PriceStatus),
			Frequency:      dto.Frequency(createdUserSubscription.PriceFrequency),
			RecurringCycle: createdUserSubscription.PriceRecurringCycle.Int64,
			CreatedAt:      createdUserSubscription.PriceCreatedAt,
			UpdatedAt:      createdUserSubscription.PriceUpdatedAt,
		},
		Status:    dto.SubscriptionStatus(createdUserSubscription.Status),
		CreatedAt: createdUserSubscription.CreatedAt,
		UpdatedAt: createdUserSubscription.UpdatedAt,
	}, nil
}

func (s *userSubscriptionPersistance) GetUserSubscriptionByID(ctx context.Context,
	id uuid.UUID) (*dto.UserSubscription, error) {
	userSubscription, err := s.persistenceQueries.GetUserSubscriptionByID(ctx, id)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		s.logger.Error(ctx,
			"unable to create user subscription", zap.Error(err))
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
			Status:      dto.Status(userSubscription.CustomerStatus),
			CreatedAt:   userSubscription.CustomerCreatedAt,
			UpdatedAt:   userSubscription.CustomerUpdatedAt,
		},
		Subscription: &dto.Price{
			ID:             userSubscription.PriceID,
			Name:           userSubscription.PriceName,
			Amount:         userSubscription.PriceAmount.Decimal,
			Description:    userSubscription.PriceDescription.String,
			ProductID:      userSubscription.PriceProductID,
			CurrencyID:     userSubscription.PriceCurrencyID,
			Expiration:     userSubscription.PriceExpiration.Time,
			Status:         dto.Status(userSubscription.PriceStatus),
			Frequency:      dto.Frequency(userSubscription.PriceFrequency),
			RecurringCycle: userSubscription.PriceRecurringCycle.Int64,
			CreatedAt:      userSubscription.PriceCreatedAt,
			UpdatedAt:      userSubscription.PriceUpdatedAt,
		},
		Status:    dto.SubscriptionStatus(userSubscription.Status),
		CreatedAt: userSubscription.CreatedAt,
		UpdatedAt: userSubscription.UpdatedAt,
	}, nil
}

func (s *userSubscriptionPersistance) UpdateUserSubscription(ctx context.Context,
	param *dto.UserSubscription) (*dto.UserSubscription, error) {

	updatedUserSubscription, err := s.persistenceQueries.UpdateUserSubscription(ctx,
		db.UpdateUserSubscriptionParams{
			LastPaid: sql.NullTime{Time: param.LastPaid, Valid: !param.LastPaid.IsZero()},
			Status: db.NullSubscriptionStatus{
				SubscriptionStatus: db.SubscriptionStatus(param.Status), Valid: param.Status != ""},
			NextPaymentExpected: sql.NullTime{
				Time: param.NextPaymentExpected, Valid: !param.NextPaymentExpected.IsZero()},
			TotalCyclesPaid: sql.NullInt64{
				Int64: param.TotalCyclesPaid, Valid: param.TotalCyclesPaid > int64(0)},
			Remark: sql.NullString{String: param.Remark, Valid: param.Remark != ""},
			ProcessorInitiated: db.NullStatusBool{
				StatusBool: db.StatusBool(param.Status), Valid: param.Status != ""},
			TrialStart: sql.NullTime{Time: param.TrialStart, Valid: !param.TrialStart.IsZero()},
			TrialEnd:   sql.NullTime{Time: param.TrialEnd, Valid: !param.TrialEnd.IsZero()},
			CurrentPeriodStart: sql.NullTime{
				Time: param.CurrentPeriodStart, Valid: !param.CurrentPeriodStart.IsZero()},
			CurrentPeriodEnd: sql.NullTime{
				Time: param.CurrentPeriodEnd, Valid: !param.CurrentPeriodEnd.IsZero()},
			RequirePaymentInitiation: db.NullStatusBool{
				StatusBool: db.StatusBool(param.RequirePaymentInitiation), Valid: param.RequirePaymentInitiation != ""},
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		s.logger.Error(ctx,
			"unable to create user subscription", zap.Error(err))
		return nil, err
	}

	//map created user subscription value to user subscription dto
	return &dto.UserSubscription{
		ID: updatedUserSubscription.ID,
		Customer: &dto.Customer{
			ID:          updatedUserSubscription.CustomerID,
			FullName:    updatedUserSubscription.CustomerFullName.String,
			PhoneNumber: updatedUserSubscription.CustomerPhone,
			Email:       updatedUserSubscription.CustomerEmail.String,
			MerchantID:  updatedUserSubscription.MerchantID,
			Status:      dto.Status(updatedUserSubscription.CustomerStatus),
			CreatedAt:   updatedUserSubscription.CustomerCreatedAt,
			UpdatedAt:   updatedUserSubscription.CustomerUpdatedAt,
		},
		Subscription: &dto.Price{
			ID:             updatedUserSubscription.PriceID,
			Name:           updatedUserSubscription.PriceName,
			Amount:         updatedUserSubscription.PriceAmount.Decimal,
			Description:    updatedUserSubscription.PriceDescription.String,
			ProductID:      updatedUserSubscription.PriceProductID,
			CurrencyID:     updatedUserSubscription.PriceCurrencyID,
			Expiration:     updatedUserSubscription.PriceExpiration.Time,
			Status:         dto.Status(updatedUserSubscription.PriceStatus),
			Frequency:      dto.Frequency(updatedUserSubscription.PriceFrequency),
			RecurringCycle: updatedUserSubscription.PriceRecurringCycle.Int64,
			CreatedAt:      updatedUserSubscription.PriceCreatedAt,
			UpdatedAt:      updatedUserSubscription.PriceUpdatedAt,
		},
		Status:    dto.SubscriptionStatus(updatedUserSubscription.Status),
		CreatedAt: updatedUserSubscription.CreatedAt,
		UpdatedAt: updatedUserSubscription.UpdatedAt,
	}, nil
}
