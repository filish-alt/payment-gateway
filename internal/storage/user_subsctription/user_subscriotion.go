package usersubsctription

import (
	"context"
	"encoding/json"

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
		ThirdPartyID: createdUserSubscription.ThirdPartyID,
		Status:       dto.SubscriptionStatus(createdUserSubscription.Status),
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
		ThirdPartyID: userSubscription.ThirdPartyID,
		Status:       dto.SubscriptionStatus(userSubscription.Status),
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
		Status:              dto.SubscriptionStatus(updatedUserSubscription.Status),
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
		Status:                   dto.SubscriptionStatus(userSubscription.Status),
		LastPaid:                 userSubscription.LastPaid.Time,
		NextPaymentExpected:      userSubscription.NextPaymentExpected.Time,
		TotalCyclesPaid:          userSubscription.TotalCyclesPaid.Int64,
		Remark:                   userSubscription.Remark.String,
		ProcessorInitiated:       dto.StatusBool(userSubscription.ProcessorInitiated.StatusBool),
		TrialStart:               userSubscription.TrialStart.Time,
		TrialEnd:                 userSubscription.TrialEnd.Time,
		CurrentPeriodStart:       userSubscription.CurrentPeriodStart.Time,
		CurrentPeriodEnd:         userSubscription.CurrentPeriodEnd.Time,
		CancelAtPeriodEnd:        dto.StatusBool(userSubscription.CancelAtPeriodEnd.StatusBool),
		CancelledAt:              userSubscription.CancelledAt.Time,
		RequirePaymentInitiation: dto.StatusBool(userSubscription.RequirePaymentInitiation.StatusBool),
		CreatedAt:                userSubscription.CreatedAt,
		UpdatedAt:                userSubscription.UpdatedAt,
		ThirdPartyID:             userSubscription.ThirdPartyID,
	}, nil
}
func (s *userSubscriptionPersistance) GetUserSubscriptionDetailsByThirdPartyID(ctx context.Context,
	thirdpartyID string) (*dto.UserSubscriptionDetail, error) {
	subscriptionDetail, err := s.persistenceQueries.GetUserSubscriptionsByThirdPartyID(ctx, thirdpartyID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription method is not found")
			s.logger.Warn(ctx,
				"subscription is not found with this id",
				zap.Error(err),
				zap.Any("third_party_id", thirdpartyID),
			)
			return nil, err
		}
		err = errors.ErrUnableToGet.Wrap(err, "Unable to get usersubscription Details")
		s.logger.Error(ctx, "Unable to get usersubscription Details", zap.Any("third_party_id",
			thirdpartyID), zap.Error(err))
	}
	//bind Customer data to dto
	customer := dto.Customer{}
	err = json.Unmarshal(subscriptionDetail.Customer.Bytes, &customer)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to bind customer json to customer dto")
		s.logger.Error(ctx,
			"unable to bind customer json to customer dto", zap.Error(err))
		return nil, err
	}
	//bind userPaymentMethod data to dto
	userPaymentMethod := dto.UserSubscriptionPaymentMethod{}
	err = json.Unmarshal(subscriptionDetail.Userpaymentmethod.Bytes, &userPaymentMethod)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to bind userPaymentMethod json to userPaymentMethod dto")
		s.logger.Error(ctx,
			"unable to bind userPaymentMethod json to userPaymentMethod dto", zap.Error(err))
		return nil, err
	}
	//bind User Mandate data to dto
	userMandate := dto.Mandate{}
	err = json.Unmarshal(subscriptionDetail.Usermandate.Bytes, &userMandate)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to bind userMandate json to userMandate dto")
		s.logger.Error(ctx,
			"unable to bind userMandate json to userMandate dto", zap.Error(err))
		return nil, err
	}
	//bind paymentMethod data to dto
	paymentMethod := dto.PaymentMethod{}
	err = json.Unmarshal(subscriptionDetail.Paymentmethod.Bytes, &paymentMethod)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to bind paymentMethod json to paymentMethod dto")
		s.logger.Error(ctx,
			"unable to bind paymentMethod json to paymentMethod dto", zap.Error(err))
		return nil, err
	}

	return &dto.UserSubscriptionDetail{
		ID: subscriptionDetail.ID,
		Customer: dto.Customer{
			ID:          customer.ID,
			FullName:    customer.FullName,
			PhoneNumber: customer.PhoneNumber,
			Email:       customer.Email,
			MerchantID:  customer.MerchantID,
			Status:      dto.Status(customer.Status),
			CreatedAt:   customer.CreatedAt,
			UpdatedAt:   customer.UpdatedAt,
		},
		PaymentMethod: dto.PaymentMethod{
			ID:               paymentMethod.ID,
			Label:            paymentMethod.Label,
			Logo:             paymentMethod.Logo,
			Name:             paymentMethod.Name,
			Status:           paymentMethod.Status,
			WebSupport:       paymentMethod.WebSupport,
			BillSupport:      paymentMethod.BillSupport,
			RecurringSupport: paymentMethod.RecurringSupport,
			PayoutSupport:    paymentMethod.PayoutSupport,
			CreatedAt:        paymentMethod.CreatedAt,
			UpdatedAt:        paymentMethod.UpdatedAt,
		},
		UserMandate: dto.Mandate{
			ID:              userMandate.ID,
			PaymentMethodID: userMandate.PaymentMethodID,
			PayerRefID:      userMandate.PayerRefID,
			Status:          userMandate.Status,
			CreatedAt:       userMandate.CreatedAt,
			UpdatedAt:       userMandate.UpdatedAt,
		},
		UserPaymentMethod: dto.UserSubscriptionPaymentMethod{
			ID:                 userPaymentMethod.ID,
			UserSubscriptionID: userPaymentMethod.UserSubscriptionID,
			PaymentMethodID:    userPaymentMethod.PaymentMethodID,
			Status:             userPaymentMethod.Status,
			CreatedAt:          userPaymentMethod.CreatedAt,
			UpdatedAt:          userPaymentMethod.UpdatedAt,
		},
		Status:                   dto.SubscriptionStatus(subscriptionDetail.Status),
		LastPaid:                 subscriptionDetail.LastPaid.Time,
		NextPaymentExpected:      subscriptionDetail.NextPaymentExpected.Time,
		TotalCyclesPaid:          subscriptionDetail.TotalCyclesPaid.Int64,
		Remark:                   subscriptionDetail.Remark.String,
		ProcessorInitiated:       dto.StatusBool(subscriptionDetail.ProcessorInitiated.StatusBool),
		TrialStart:               subscriptionDetail.TrialStart.Time,
		TrialEnd:                 subscriptionDetail.TrialEnd.Time,
		CurrentPeriodStart:       subscriptionDetail.CurrentPeriodStart.Time,
		CurrentPeriodEnd:         subscriptionDetail.CurrentPeriodEnd.Time,
		CancelAtPeriodEnd:        dto.StatusBool(subscriptionDetail.CancelAtPeriodEnd.StatusBool),
		CancelledAt:              subscriptionDetail.CancelledAt.Time,
		RequirePaymentInitiation: dto.StatusBool(subscriptionDetail.RequirePaymentInitiation.StatusBool),
		CreatedAt:                subscriptionDetail.CreatedAt,
		UpdatedAt:                subscriptionDetail.UpdatedAt,
		ThirdPartyID:             subscriptionDetail.ThirdPartyID,
	}, nil
}
