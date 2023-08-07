package usersubsctription

import (
	"context"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/errorsp"
	"paymentgateway/platform/logger"

	"go.uber.org/zap"
)

type userSubscriptionPersistance struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logger.Logger
}

func InitUserSubscription(persistenceQueries persistencedb.PersistenceDB,
	logger logger.Logger) storage.UserSubscription {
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
		err = errorsp.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		s.logger.Named("Create User Subscription Persistance").Error(ctx,
			"unable to create user subscription", zap.Error(err))
		return nil, err
	}

	//map created user subscription value to user subscription dto
	return &dto.UserSubscription{
		ID:         createdUserSubscription.ID,
		CustomerID: createdUserSubscription.CustomerID,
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
		PriceID: createdUserSubscription.PriceID,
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
