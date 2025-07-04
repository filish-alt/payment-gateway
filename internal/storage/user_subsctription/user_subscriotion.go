package usersubsctription

import (
	"context"
	"encoding/json"
	"time"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/utils"

	"go.uber.org/zap"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"

	"github.com/google/uuid"
)

type userSubscriptionPersistence struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func InitUserSubscription(persistenceQueries persistencedb.PersistenceDB,
	logger logit.Logger) storage.UserSubscription {
	return &userSubscriptionPersistence{
		logger:             logger,
		persistenceQueries: persistenceQueries,
	}
}

func (u *userSubscriptionPersistence) CreateUserSubscription(ctx context.Context,
	param dto.CreateUserSubscription) (*dto.UserSubscription, error) {
	extra, err := json.Marshal(param.Extra)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling column extra")
		u.logger.Error(ctx, "error marshalling column extra", zap.Error(err))

		return nil, err
	}

	createdUserSubscription, err := u.persistenceQueries.CreateUserSubscription(ctx,
		db.CreateUserSubscriptionParams{
			CustomerID:        param.Customer.ID,
			PriceID:           param.PriceID,
			ThirdPartyID:      param.ThirdPartyID,
			CallBackUrl:       param.CallBackURL,
			ReturnUrl:         param.ReturnURL,
			Extra:             utils.MapJSONOrNull(extra),
			PaymentMethodList: param.PaymentMethodList,
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create user subscription")
		u.logger.Error(ctx,
			"unable to create user subscription", zap.Error(err))

		return nil, err
	}

	priceExtraMap := make(map[string]any)
	if createdUserSubscription.PriceExtra.Bytes != nil {
		if err := json.Unmarshal(createdUserSubscription.PriceExtra.Bytes, &priceExtraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal price extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal price extra fields", zap.Error(err),
				zap.String("extra", string(createdUserSubscription.PriceExtra.Bytes)))

			return nil, err
		}
	}

	//map created user subscription value to user subscription dto
	return &dto.UserSubscription{
		ID: createdUserSubscription.ID,
		Customer: dto.Customer{
			ID:          createdUserSubscription.CustomerID,
			FullName:    createdUserSubscription.CustomerFullName.String,
			PhoneNumber: createdUserSubscription.CustomerPhone,
			Email:       createdUserSubscription.CustomerEmail.String,
			MerchantID:  createdUserSubscription.MerchantID,
			Status:      constant.Status(createdUserSubscription.CustomerStatus),
			CreatedAt:   createdUserSubscription.CustomerCreatedAt,
			UpdatedAt:   createdUserSubscription.CustomerUpdatedAt,
		},
		Price: dto.Price{
			ID:                     createdUserSubscription.PriceID,
			Name:                   createdUserSubscription.PriceName,
			Amount:                 createdUserSubscription.PriceAmount,
			Description:            createdUserSubscription.PriceDescription.String,
			ProductID:              createdUserSubscription.PriceProductID,
			CurrencyID:             createdUserSubscription.PriceCurrencyID,
			Expiration:             createdUserSubscription.PriceExpiration.Time,
			Status:                 constant.Status(createdUserSubscription.PriceStatus),
			Frequency:              constant.Frequency(createdUserSubscription.PriceFrequency),
			RecurringCycle:         createdUserSubscription.PriceRecurringCycle,
			GracePeriod:            createdUserSubscription.PriceGracePeriod,
			CreatedAt:              createdUserSubscription.PriceCreatedAt,
			UpdatedAt:              createdUserSubscription.PriceUpdatedAt,
			FrequencyInterval:      createdUserSubscription.PriceFrequencyInterval,
			Extra:                  priceExtraMap,
			ImmediateCancelRequire: constant.StatusBool(createdUserSubscription.PriceImmediateCancelRequire),
			SurchargeMerchant:      constant.StatusBool(createdUserSubscription.PriceSurchargeMerchant.StatusBool),
			ServiceID:              createdUserSubscription.PriceServiceID.String,
		},
		ThirdPartyID:      createdUserSubscription.ThirdPartyID,
		Status:            constant.Status(createdUserSubscription.Status),
		CreatedAt:         createdUserSubscription.CreatedAt,
		UpdatedAt:         createdUserSubscription.UpdatedAt,
		CallBackURL:       createdUserSubscription.CallBackUrl,
		ReturnURL:         createdUserSubscription.ReturnUrl,
		Extra:             param.Extra,
		PaymentMethodList: param.PaymentMethodList,
	}, nil
}

func (u *userSubscriptionPersistence) GetUserSubscriptionByID(ctx context.Context,
	req dto.GetUserSubscriptionByIDParams) (*dto.UserSubscription, error) {
	userSubscription, err := u.persistenceQueries.GetUserSubscriptionByID(ctx, db.GetUserSubscriptionByIDParams(req))
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription not found")
			u.logger.Error(ctx,
				"user subscription not found",
				zap.Error(err),
				zap.String("user-subscription-id", req.ID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get user subscription")
		u.logger.Error(ctx,
			"unable to get user subscription", zap.Error(err))

		return nil, err
	}

	extraMap := make(map[string]any)
	if userSubscription.Extra.Bytes != nil {
		if err := json.Unmarshal(userSubscription.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(userSubscription.Extra.Bytes)))

			return nil, err
		}
	}

	cancellationDetailMap := dto.FeedBack{}
	if userSubscription.CancellationDetail.Bytes != nil {
		if err := json.Unmarshal(userSubscription.CancellationDetail.Bytes, &cancellationDetailMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal cancellationDetail fields")
			u.logger.Error(ctx,
				"unable to unmarshal cancellation detail fields", zap.Error(err),
				zap.String("cancellationDetail", string(userSubscription.CancellationDetail.Bytes)))

			return nil, err
		}
	}

	priceExtraMap := make(map[string]any)
	if userSubscription.PriceExtra.Bytes != nil {
		if err := json.Unmarshal(userSubscription.PriceExtra.Bytes, &priceExtraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal price extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal price extra fields", zap.Error(err),
				zap.String("extra", string(userSubscription.PriceExtra.Bytes)))

			return nil, err
		}
	}

	//map created user subscription value to user subscription dto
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
			GracePeriod:            userSubscription.PriceGracePeriod,
			ImmediateCancelRequire: constant.StatusBool(userSubscription.PriceImmediateCancelRequire),
			CreatedAt:              userSubscription.PriceCreatedAt,
			UpdatedAt:              userSubscription.PriceUpdatedAt,
			FrequencyInterval:      userSubscription.PriceFrequencyInterval,
			Extra:                  priceExtraMap,
			SurchargeMerchant:      constant.StatusBool(userSubscription.PriceSurchargeMerchant.StatusBool),
			ServiceID:              userSubscription.PriceServiceID.String,
		},
		ThirdPartyID:        userSubscription.ThirdPartyID,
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
		CallBackURL:         userSubscription.CallBackUrl,
		ReturnURL:           userSubscription.ReturnUrl,
		Extra:               extraMap,
		CancellationDetail:  cancellationDetailMap,
		PaymentMethodList:   userSubscription.PaymentMethodList,
	}, nil
}

func (u *userSubscriptionPersistence) UpdateUserSubscription(ctx context.Context,
	param dto.UserSubscription) (*dto.UserSubscription, error) {
	cancellationDetail, err := json.Marshal(param.CancellationDetail)
	if err != nil {
		err := errors.ErrInternalServerError.Wrap(err, "error marshalling column CancellationDetail")
		u.logger.Error(ctx, "error marshalling column CancellationDetail", zap.Error(err))

		return nil, err
	}

	updatedUserSubscription, err := u.persistenceQueries.UpdateUserSubscription(ctx,
		db.UpdateUserSubscriptionParams{
			ID:       param.ID,
			LastPaid: sql.TimeOrNull(param.LastPaid),
			Status: db.NullSubscriptionStatus{
				SubscriptionStatus: db.SubscriptionStatus(param.Status), Valid: param.Status != ""},
			NextPaymentExpected: sql.TimeOrNull(param.NextPaymentExpected),
			TotalCyclesPaid:     sql.PositiveInt64OrNull(param.TotalCyclesPaid),
			Remark:              sql.StringOrNull(param.Remark),
			TrialStart:          sql.TimeOrNull(param.TrialStart),
			TrialEnd:            sql.TimeOrNull(param.TrialEnd),
			CurrentPeriodStart:  sql.TimeOrNull(param.CurrentPeriodStart),
			CurrentPeriodEnd:    sql.TimeOrNull(param.CurrentPeriodEnd),
			CancelledAt:         sql.TimeOrNull(param.CancelledAt),
			DiscountID:          sql.UUIDOrNull(param.DiscountID),
			CancelAtPeriodEnd: db.NullStatusBool{
				StatusBool: db.StatusBool(param.CancelAtPeriodEnd),
				Valid:      param.CancelAtPeriodEnd != "",
			},
			CancellationDetail: utils.MapJSONOrNull(cancellationDetail),
			PaymentMethodList:  param.PaymentMethodList,
		})
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update user subscription")
		u.logger.Error(ctx,
			"unable to update user subscription", zap.Error(err))

		return nil, err
	}

	extraMap := make(map[string]any)
	if updatedUserSubscription.Extra.Bytes != nil {
		if err := json.Unmarshal(updatedUserSubscription.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(updatedUserSubscription.Extra.Bytes)))

			return nil, err
		}
	}

	cancellationDetailMap := dto.FeedBack{}
	if updatedUserSubscription.CancellationDetail.Bytes != nil {
		if err := json.Unmarshal(updatedUserSubscription.CancellationDetail.Bytes, &cancellationDetailMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(updatedUserSubscription.CancellationDetail.Bytes)))

			return nil, err
		}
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
		CallBackURL:         updatedUserSubscription.CallBackUrl,
		ReturnURL:           updatedUserSubscription.ReturnUrl,
		Extra:               extraMap,
		CancellationDetail:  cancellationDetailMap,
		PaymentMethodList:   param.PaymentMethodList,
	}, nil
}
func (u *userSubscriptionPersistence) GetActiveUserSubscriptions(ctx context.Context) ([]dto.UserSubscription, error) {
	return u.GetActiveUserSubscriptionsWithMaxRetries(ctx, 10) // Default value
}

func (u *userSubscriptionPersistence) GetActiveUserSubscriptionsWithMaxRetries(
	ctx context.Context,
	maxRetryAttempts int32) ([]dto.UserSubscription, error) {
	usersub, err := u.persistenceQueries.GetActiveUserSubscriptions(ctx, maxRetryAttempts)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get user subscription")
		u.logger.Error(ctx,
			"unable to get user subscription", zap.Error(err))

		return nil, err
	}

	result := []dto.UserSubscription{}

	for _, userSubscription := range usersub {
		extraMap := make(map[string]any)
		if userSubscription.Extra.Bytes != nil {
			if err := json.Unmarshal(userSubscription.Extra.Bytes, &extraMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal extra fields", zap.Error(err),
					zap.String("extra", string(userSubscription.Extra.Bytes)))

				return nil, err
			}
		}

		priceExtraMap := make(map[string]any)
		if userSubscription.PriceExtra.Bytes != nil {
			if err := json.Unmarshal(userSubscription.PriceExtra.Bytes, &priceExtraMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal price extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal price extra fields", zap.Error(err),
					zap.String("extra", string(userSubscription.PriceExtra.Bytes)))

				return nil, err
			}
		}

		cancellationDetailMap := dto.FeedBack{}
		if userSubscription.CancellationDetail.Bytes != nil {
			if err := json.Unmarshal(userSubscription.CancellationDetail.Bytes,
				&cancellationDetailMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal extra fields", zap.Error(err),
					zap.String("extra", string(userSubscription.CancellationDetail.Bytes)))

				return nil, err
			}
		}

		result = append(result, dto.UserSubscription{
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
				GracePeriod:            userSubscription.PriceGracePeriod,
				ImmediateCancelRequire: constant.StatusBool(userSubscription.PriceImmediateCancelRequire),
				CreatedAt:              userSubscription.PriceCreatedAt,
				UpdatedAt:              userSubscription.PriceUpdatedAt,
				FrequencyInterval:      userSubscription.PriceFrequencyInterval,
				Extra:                  priceExtraMap,
				SurchargeMerchant:      constant.StatusBool(userSubscription.PriceSurchargeMerchant.StatusBool),
				ServiceID:              userSubscription.PriceServiceID.String,
			},
			ThirdPartyID:        userSubscription.ThirdPartyID,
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
			CallBackURL:         userSubscription.CallBackUrl,
			ReturnURL:           userSubscription.ReturnUrl,
			Extra:               extraMap,
			CancellationDetail:  cancellationDetailMap,
			PaymentMethodList:   userSubscription.PaymentMethodList,
		})
	}

	return result, nil
}
func (u *userSubscriptionPersistence) GetUserSubscriptionsToBeCancelled(ctx context.Context) (
	[]dto.UserSubscription, error) {
	usersub, err := u.persistenceQueries.GetUserSubscriptionsToBeCancelled(ctx)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get user subscription")
		u.logger.Error(ctx,
			"unable to get user subscription", zap.Error(err))

		return nil, err
	}

	result := []dto.UserSubscription{}

	for _, userSubscription := range usersub {
		extraMap := make(map[string]any)
		if userSubscription.Extra.Bytes != nil {
			if err := json.Unmarshal(userSubscription.Extra.Bytes, &extraMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal extra fields", zap.Error(err),
					zap.String("extra", string(userSubscription.Extra.Bytes)))

				return nil, err
			}
		}

		priceExtraMap := make(map[string]any)
		if userSubscription.PriceExtra.Bytes != nil {
			if err := json.Unmarshal(userSubscription.PriceExtra.Bytes, &priceExtraMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal price extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal price extra fields", zap.Error(err),
					zap.String("extra", string(userSubscription.PriceExtra.Bytes)))

				return nil, err
			}
		}

		cancellationDetailMap := dto.FeedBack{}
		if userSubscription.CancellationDetail.Bytes != nil {
			if err := json.Unmarshal(userSubscription.CancellationDetail.Bytes, &cancellationDetailMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal extra fields", zap.Error(err),
					zap.String("extra", string(userSubscription.CancellationDetail.Bytes)))

				return nil, err
			}
		}

		result = append(result, dto.UserSubscription{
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
				GracePeriod:            userSubscription.PriceGracePeriod,
				ImmediateCancelRequire: constant.StatusBool(userSubscription.PriceImmediateCancelRequire),
				CreatedAt:              userSubscription.PriceCreatedAt,
				UpdatedAt:              userSubscription.PriceUpdatedAt,
				FrequencyInterval:      userSubscription.PriceFrequencyInterval,
				Extra:                  priceExtraMap,
				SurchargeMerchant:      constant.StatusBool(userSubscription.PriceSurchargeMerchant.StatusBool),
				ServiceID:              userSubscription.PriceServiceID.String,
			},
			ThirdPartyID:        userSubscription.ThirdPartyID,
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
			CallBackURL:         userSubscription.CallBackUrl,
			ReturnURL:           userSubscription.ReturnUrl,
			Extra:               extraMap,
			CancellationDetail:  cancellationDetailMap,
			PaymentMethodList:   userSubscription.PaymentMethodList,
		})
	}

	return result, nil
}
func (u *userSubscriptionPersistence) GetUserSubscriptionDetailByID(
	ctx context.Context,
	ID uuid.UUID,
) (*dto.UserSubscriptionDetail, error) {
	sub, err := u.persistenceQueries.GetUserSubscriptionDetail(ctx, ID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription not found")
			u.logger.Error(ctx,
				"user subscription not found",
				zap.Error(err),
				zap.String("user-subscription-id", ID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get user subscription")
		u.logger.Error(ctx,
			"unable to get user subscription", zap.Error(err))

		return nil, err
	}

	//bind product data to dto
	product := dto.Product{}

	err = json.Unmarshal(sub.Product.Bytes, &product)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to bind product json to products dto")
		u.logger.Error(ctx,
			"unable to bind product json to products dto", zap.Error(err))

		return nil, err
	}

	//bind prices data to dto
	prices := dto.Price{}

	err = json.Unmarshal(sub.Price.Bytes, &prices)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to bind prices json to prices dto")
		u.logger.Error(ctx,
			"unable to bind prices json to prices dto", zap.Error(err))

		return nil, err
	}

	//bind prices data to dto
	merchant := dto.Merchant{}

	err = json.Unmarshal(sub.Merchant.Bytes, &merchant)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err,
			"unable to bind merchant json to merchant dto")
		u.logger.Error(ctx,
			"unable to bind merchant json to merchant dto", zap.Error(err))

		return nil, err
	}

	//bind prices data to dto
	currency := dto.Currency{}
	if sub.Currency.Bytes != nil {
		err = json.Unmarshal(sub.Currency.Bytes, &currency)
		if err != nil {
			err = errors.ErrUnableToGet.Wrap(err,
				"unable to bind currency json to currency dto")
			u.logger.Error(ctx,
				"unable to bind currency json to currency dto", zap.Error(err))

			return nil, err
		}
	}
	//bind prices data to dto
	uspm := []dto.UserSubscriptionPaymentMethod{}
	if sub.Uspm.Bytes != nil {
		err = json.Unmarshal(sub.Uspm.Bytes, &uspm)
		if err != nil {
			err = errors.ErrUnableToGet.Wrap(err,
				"unable to bind uspm json to currency dto")
			u.logger.Error(ctx,
				"unable to bind uspm json to array of uspm dto", zap.Error(err))

			return nil, err
		}
	}

	extraMap := make(map[string]any)
	if sub.Extra.Bytes != nil {
		if err := json.Unmarshal(sub.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(sub.Extra.Bytes)))

			return nil, err
		}
	}

	cancellationDetailMap := dto.FeedBack{}
	if sub.CancellationDetail.Bytes != nil {
		if err := json.Unmarshal(sub.CancellationDetail.Bytes, &cancellationDetailMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(sub.CancellationDetail.Bytes)))

			return nil, err
		}
	}

	return &dto.UserSubscriptionDetail{
		ID:           sub.ID,
		Price:        prices,
		ThirdPartyID: sub.ThirdPartyID,
		Status:       constant.Status(sub.Status),
		CreatedAt:    sub.CreatedAt,
		Currency:     currency,
		Customer: dto.Customer{
			ID:          sub.CustomerID,
			MerchantID:  sub.MerchantID,
			FullName:    sub.CustomerFullName.String,
			PhoneNumber: sub.CustomerPhone,
			Email:       sub.CustomerEmail.String,
			Status:      constant.Status(sub.CustomerStatus),
			CreatedAt:   sub.CustomerCreatedAt,
			UpdatedAt:   sub.CustomerUpdatedAt,
		},
		Merchant:           merchant,
		Product:            product,
		Remark:             sub.Remark.String,
		CallBackURL:        sub.CallBackUrl,
		ReturnURL:          sub.ReturnUrl,
		Extra:              extraMap,
		CancellationDetail: cancellationDetailMap,
		USPM:               uspm,
		PaymentMethodList:  sub.PaymentMethodList,
	}, nil
}

func (u *userSubscriptionPersistence) GetListOfUserSubscriptions(
	ctx context.Context,
	param pagewave.FilterParams) ([]dto.UserSubscriptionList, *response.MetaData, error) {
	data, metadata, err := u.persistenceQueries.GetAllUserSubscriptions(ctx, param)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get user subscriptions list")
		u.logger.Error(ctx,
			"unable to get user subscription", zap.Error(err))

		return nil, nil, err
	}

	userSubscriptionList := []dto.UserSubscriptionList{}

	for _, v := range data {
		cancellationDetailMap := dto.FeedBack{}
		if v.CancellationDetail.Bytes != nil {
			if err := json.Unmarshal(v.CancellationDetail.Bytes, &cancellationDetailMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal extra fields", zap.Error(err),
					zap.String("extra", string(v.CancellationDetail.Bytes)))

				return nil, nil, err
			}
		}
		//bind prices data to dto
		uspm := []dto.UserSubscriptionPaymentMethod{}
		if v.Uspm.Bytes != nil {
			err = json.Unmarshal(v.Uspm.Bytes, &uspm)
			if err != nil {
				err = errors.ErrUnableToGet.Wrap(err,
					"unable to bind uspm json to currency dto")
				u.logger.Error(ctx,
					"unable to bind uspm json to array of uspm dto", zap.Error(err))

				return nil, nil, err
			}
		}

		userSubscriptionList = append(userSubscriptionList, dto.UserSubscriptionList{
			PaymentMethod: v.PaymentMethod,
			UserSubscriptionDetail: dto.UserSubscriptionDetail{
				ID:                  v.ID,
				ThirdPartyID:        v.ThirdPartyID,
				Status:              constant.Status(v.Status),
				LastPaid:            v.LastPaid.Time,
				NextPaymentExpected: v.NextPaymentExpected.Time,
				TotalCyclesPaid:     v.TotalCyclesPaid.Int64,
				ProcessorInitiated:  constant.StatusBool(v.ProcessorInitiated.StatusBool),
				CurrentPeriodStart:  v.CurrentPeriodStart.Time,
				CurrentPeriodEnd:    v.CurrentPeriodEnd.Time,
				CancellationDetail:  cancellationDetailMap,
				CreatedAt:           v.CreatedAt,
				UpdatedAt:           v.UpdatedAt,
				CancelledAt:         v.CancelledAt.Time,
				Remark:              v.Remark.String,
				ReturnURL:           v.ReturnURL.String,
				CallBackURL:         v.CallBackURL.String,
				CancelAtPeriodEnd:   constant.StatusBool(v.CancelAtPeriodEnd.StatusBool),
				Merchant:            v.Merchant,
				Price:               v.Price,
				Customer:            v.Customer,
				Currency:            v.Currency,
				USPM:                uspm,
				PaymentMethodList:   v.PaymentMethodList,
			},
		},
		)
	}

	return userSubscriptionList, metadata, nil
}
func (u *userSubscriptionPersistence) CheckIfCustomerHaveSubscription(ctx context.Context,
	param dto.GetUserSubscriptionByCustomerIDandProductIDParams) (*dto.UserSubscription, bool, error) {
	userSubscription, err := u.persistenceQueries.GetActiveUserSubscriptionByCustomerIDandProductID(ctx,
		db.GetActiveUserSubscriptionByCustomerIDandProductIDParams{
			CustomerID: param.CustomerID,
			ProductID:  param.ProductID,
			ID:         param.PriceID,
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription not found")
			u.logger.Warn(ctx,
				"user subscription not found",
				zap.Error(err),
				zap.String("customer-id", param.CustomerID.String()),
			)

			return nil, false, nil
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get user subscription")
		u.logger.Warn(ctx,
			"unable to get user subscription", zap.Error(err))

		return nil, false, err
	}

	extraMap := make(map[string]any)

	if userSubscription.Extra.Bytes != nil {
		if err := json.Unmarshal(userSubscription.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(userSubscription.Extra.Bytes)))

			return nil, false, err
		}
	}

	priceExtraMap := make(map[string]any)
	if userSubscription.PriceExtra.Bytes != nil {
		if err := json.Unmarshal(userSubscription.PriceExtra.Bytes, &priceExtraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal price extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal price extra fields", zap.Error(err),
				zap.String("extra", string(userSubscription.PriceExtra.Bytes)))

			return nil, false, err
		}
	}

	//map created user subscription value to user subscription dto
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
			GracePeriod:            userSubscription.PriceGracePeriod,
			ImmediateCancelRequire: constant.StatusBool(userSubscription.PriceImmediateCancelRequire),
			CreatedAt:              userSubscription.PriceCreatedAt,
			UpdatedAt:              userSubscription.PriceUpdatedAt,
			FrequencyInterval:      userSubscription.PriceFrequencyInterval,
			Extra:                  priceExtraMap,
			SurchargeMerchant:      constant.StatusBool(userSubscription.PriceSurchargeMerchant.StatusBool),
			ServiceID:              userSubscription.PriceServiceID.String,
		},
		ThirdPartyID:        userSubscription.ThirdPartyID,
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
		CallBackURL:         userSubscription.CallBackUrl,
		ReturnURL:           userSubscription.ReturnUrl,
		Extra:               extraMap,
		PaymentMethodList:   userSubscription.PaymentMethodList,
	}, true, nil
}
func (u *userSubscriptionPersistence) CancelUserSubscriptionOnProductDelete(ctx context.Context,
	productID uuid.UUID) error {
	err := u.persistenceQueries.CancelUserSubscriptionOnProductDeletion(ctx, productID)
	if err != nil {
		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update user subscription to cancelling")
		u.logger.Error(ctx,
			"unable to update user subscription to cancelling", zap.Error(err))
	}

	return err
}
func (u *userSubscriptionPersistence) CancelSubscriptionsOnPlanDeletion(ctx context.Context,
	priceID uuid.UUID) error {
	err := u.persistenceQueries.CancelSubscriptionsOnPlanDeletion(ctx,
		priceID,
	)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to cancel user subscriptions by price id")
		u.logger.Error(ctx,
			"unable to cancel user subscriptions by price id", zap.Error(err))

		return err
	}

	return nil
}

func (u *userSubscriptionPersistence) GetCancellingUserSubscriptions(
	ctx context.Context) ([]dto.UserSubscription, error) {
	usersub, err := u.persistenceQueries.GetUserSubscriptionsWithStatusCancelling(ctx)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get user subscription")
		u.logger.Error(ctx,
			"unable to get user subscription", zap.Error(err))

		return nil, err
	}

	result := []dto.UserSubscription{}

	for _, userSubscription := range usersub {
		extraMap := make(map[string]any)
		if userSubscription.Extra.Bytes != nil {
			if err := json.Unmarshal(userSubscription.Extra.Bytes, &extraMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal extra fields", zap.Error(err),
					zap.String("extra", string(userSubscription.Extra.Bytes)))

				return nil, err
			}
		}

		priceExtraMap := make(map[string]any)
		if userSubscription.PriceExtra.Bytes != nil {
			if err := json.Unmarshal(userSubscription.PriceExtra.Bytes, &priceExtraMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal price extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal price extra fields", zap.Error(err),
					zap.String("extra", string(userSubscription.PriceExtra.Bytes)))

				return nil, err
			}
		}

		cancellationDetailMap := dto.FeedBack{}
		if userSubscription.CancellationDetail.Bytes != nil {
			if err := json.Unmarshal(userSubscription.CancellationDetail.Bytes, &cancellationDetailMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal extra fields", zap.Error(err),
					zap.String("extra", string(userSubscription.CancellationDetail.Bytes)))

				return nil, err
			}
		}

		result = append(result, dto.UserSubscription{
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
				GracePeriod:            userSubscription.PriceGracePeriod,
				ImmediateCancelRequire: constant.StatusBool(userSubscription.PriceImmediateCancelRequire),
				CreatedAt:              userSubscription.PriceCreatedAt,
				UpdatedAt:              userSubscription.PriceUpdatedAt,
				FrequencyInterval:      userSubscription.PriceFrequencyInterval,
				Extra:                  priceExtraMap,
				SurchargeMerchant:      constant.StatusBool(userSubscription.PriceSurchargeMerchant.StatusBool),
				ServiceID:              userSubscription.PriceServiceID.String,
			},
			ThirdPartyID:        userSubscription.ThirdPartyID,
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
			CallBackURL:         userSubscription.CallBackUrl,
			ReturnURL:           userSubscription.ReturnUrl,
			Extra:               extraMap,
			CancellationDetail:  cancellationDetailMap,
			PaymentMethodList:   userSubscription.PaymentMethodList,
		})
	}

	return result, nil
}
func (u *userSubscriptionPersistence) CheckDiscountUsage(ctx context.Context,
	req dto.CheckDiscountUsageParams) (bool, error) {
	_, err := u.persistenceQueries.CheckDiscountUsage(ctx, db.CheckDiscountUsageParams{
		DiscountID: req.DiscountID,
		CustomerID: req.CustomerID,
		PriceID:    req.PriceID,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err,
				"Discount may not be applicable due to expiration or reaching maximum usage")
			u.logger.Error(ctx,
				"Discount may not be applicable due to expiration or reaching maximum usage",
				zap.Error(err),
				zap.String("discount-id", req.DiscountID.String()))

			return false, nil
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to check discount usage")
		u.logger.Error(ctx,
			"unable to check discount usage",
			zap.String("discount-id", req.DiscountID.String()),
			zap.Error(err))

		return false, err
	}

	return true, nil
}

func (u *userSubscriptionPersistence) ExpireSubscription(
	ctx context.Context,
	upperLimit,
	lowerLimit time.Duration) error {
	err := u.persistenceQueries.CleanUpExpireSubscriptions(ctx, upperLimit, lowerLimit)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to expire subscription")
		u.logger.Error(ctx, "unable to expire subscription", zap.Error(err))

		return err
	}

	return nil
}

func (u *userSubscriptionPersistence) CheckIfCustomerHaveInProcessSubscriptions(ctx context.Context,
	customerID uuid.UUID) (bool, error) {
	Yes, err := u.persistenceQueries.CheckIfCustomerHaveInProcessSubscriptions(ctx, customerID)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to check subscription for customer")
		u.logger.Error(ctx, "unable to check subscription for customer",
			zap.Error(err),
			zap.String("customer_id", customerID.String()),
		)

		return false, err
	}

	return Yes, nil
}
func (u *userSubscriptionPersistence) GetUserSubscriptionByStatus(ctx context.Context,
	param dto.GetUserSubscriptionsStatus) (*dto.UserSubscription, error) {
	userSubscription, err := u.persistenceQueries.GetUserSubscriptionByToCancelled(ctx,
		db.GetUserSubscriptionByToCancelledParams{
			CustomerID: param.CustomerID,
			PriceID:    param.PriceID,
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "user subscription not found")
			u.logger.Warn(ctx,
				"user subscription not found",
				zap.Error(err),
				zap.String("customer-id", param.CustomerID.String()),
				zap.String("price-id", param.PriceID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get user subscription")
		u.logger.Warn(ctx,
			"unable to get user subscription", zap.Error(err),
			zap.String("customer-id", param.CustomerID.String()),
			zap.String("price-id", param.PriceID.String()))

		return nil, err
	}

	extraMap := make(map[string]any)

	if userSubscription.Extra.Bytes != nil {
		if err := json.Unmarshal(userSubscription.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(userSubscription.Extra.Bytes)))

			return nil, err
		}
	}

	priceExtraMap := make(map[string]any)
	if userSubscription.PriceExtra.Bytes != nil {
		if err := json.Unmarshal(userSubscription.PriceExtra.Bytes, &priceExtraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal price extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal price extra fields", zap.Error(err),
				zap.String("extra", string(userSubscription.PriceExtra.Bytes)))

			return nil, err
		}
	}

	//map created user subscription value to user subscription dto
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
			GracePeriod:            userSubscription.PriceGracePeriod,
			ImmediateCancelRequire: constant.StatusBool(userSubscription.PriceImmediateCancelRequire),
			CreatedAt:              userSubscription.PriceCreatedAt,
			UpdatedAt:              userSubscription.PriceUpdatedAt,
			FrequencyInterval:      userSubscription.PriceFrequencyInterval,
			Extra:                  priceExtraMap,
			SurchargeMerchant:      constant.StatusBool(userSubscription.PriceSurchargeMerchant.StatusBool),
			ServiceID:              userSubscription.PriceServiceID.String,
		},
		ThirdPartyID:        userSubscription.ThirdPartyID,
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
		CallBackURL:         userSubscription.CallBackUrl,
		ReturnURL:           userSubscription.ReturnUrl,
		Extra:               extraMap,
		PaymentMethodList:   userSubscription.PaymentMethodList,
	}, nil
}
func (u *userSubscriptionPersistence) GetUserSubscriptionsWithStatusPending(
	ctx context.Context) ([]dto.UserSubscription, error) {
	usersub, err := u.persistenceQueries.GetUserSubscriptionsWithStatusPending(ctx)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to get user subscription")
		u.logger.Error(ctx,
			"unable to get user subscription", zap.Error(err))

		return nil, err
	}

	result := []dto.UserSubscription{}

	for _, userSubscription := range usersub {
		extraMap := make(map[string]any)
		if userSubscription.Extra.Bytes != nil {
			if err := json.Unmarshal(userSubscription.Extra.Bytes, &extraMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal extra fields", zap.Error(err),
					zap.String("extra", string(userSubscription.Extra.Bytes)))

				return nil, err
			}
		}

		priceExtraMap := make(map[string]any)
		if userSubscription.PriceExtra.Bytes != nil {
			if err := json.Unmarshal(userSubscription.PriceExtra.Bytes, &priceExtraMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal price extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal price extra fields", zap.Error(err),
					zap.String("extra", string(userSubscription.PriceExtra.Bytes)))

				return nil, err
			}
		}

		cancellationDetailMap := dto.FeedBack{}
		if userSubscription.CancellationDetail.Bytes != nil {
			if err := json.Unmarshal(userSubscription.CancellationDetail.Bytes, &cancellationDetailMap); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
				u.logger.Error(ctx,
					"unable to unmarshal extra fields", zap.Error(err),
					zap.String("extra", string(userSubscription.CancellationDetail.Bytes)))

				return nil, err
			}
		}

		result = append(result, dto.UserSubscription{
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
				GracePeriod:            userSubscription.PriceGracePeriod,
				ImmediateCancelRequire: constant.StatusBool(userSubscription.PriceImmediateCancelRequire),
				CreatedAt:              userSubscription.PriceCreatedAt,
				UpdatedAt:              userSubscription.PriceUpdatedAt,
				FrequencyInterval:      userSubscription.PriceFrequencyInterval,
				Extra:                  priceExtraMap,
				SurchargeMerchant:      constant.StatusBool(userSubscription.PriceSurchargeMerchant.StatusBool),
				ServiceID:              userSubscription.PriceServiceID.String,
			},
			ThirdPartyID:        userSubscription.ThirdPartyID,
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
			CallBackURL:         userSubscription.CallBackUrl,
			ReturnURL:           userSubscription.ReturnUrl,
			Extra:               extraMap,
			CancellationDetail:  cancellationDetailMap,
			PaymentMethodList:   userSubscription.PaymentMethodList,
		})
	}

	return result, nil
}
func (u *userSubscriptionPersistence) CheckExistedUSPMToday(ctx context.Context,
	userSubscriptionID uuid.UUID) (bool, error) {
	Yes, err := u.persistenceQueries.CheckExistedUSPMToday(ctx, userSubscriptionID)
	if err != nil {
		err = errors.ErrUnableToGet.Wrap(err, "unable to check failed payment intent today")
		u.logger.Error(ctx, "unable to check failed payment intent today", zap.Error(err))

		return false, err
	}

	return Yes, nil
}
func (u *userSubscriptionPersistence) CheckIfCustomerHaveActiveSubscription(ctx context.Context,
	customerID uuid.UUID) (*dto.UserSubscription, bool, error) {
	userSubscription, err := u.persistenceQueries.CheckIfCustomerHaveActiveSubscription(ctx, customerID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			return nil, false, nil
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get Active user subscription")
		u.logger.Warn(ctx,
			"unable to get Active user subscription", zap.Error(err),
			zap.String("customer-id", customerID.String()))

		return nil, false, err
	}

	extraMap := make(map[string]any)

	if userSubscription.Extra.Bytes != nil {
		if err := json.Unmarshal(userSubscription.Extra.Bytes, &extraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal extra fields", zap.Error(err),
				zap.String("extra", string(userSubscription.Extra.Bytes)))

			return nil, false, err
		}
	}

	priceExtraMap := make(map[string]any)
	if userSubscription.PriceExtra.Bytes != nil {
		if err := json.Unmarshal(userSubscription.PriceExtra.Bytes, &priceExtraMap); err != nil {
			err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal price extra fields")
			u.logger.Error(ctx,
				"unable to unmarshal price extra fields", zap.Error(err),
				zap.String("extra", string(userSubscription.PriceExtra.Bytes)))

			return nil, false, err
		}
	}

	//map created user subscription value to user subscription dto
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
			GracePeriod:            userSubscription.PriceGracePeriod,
			ImmediateCancelRequire: constant.StatusBool(userSubscription.PriceImmediateCancelRequire),
			CreatedAt:              userSubscription.PriceCreatedAt,
			UpdatedAt:              userSubscription.PriceUpdatedAt,
			FrequencyInterval:      userSubscription.PriceFrequencyInterval,
			Extra:                  priceExtraMap,
			SurchargeMerchant:      constant.StatusBool(userSubscription.PriceSurchargeMerchant.StatusBool),
			ServiceID:              userSubscription.PriceServiceID.String,
		},
		ThirdPartyID:        userSubscription.ThirdPartyID,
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
		CallBackURL:         userSubscription.CallBackUrl,
		ReturnURL:           userSubscription.ReturnUrl,
		Extra:               extraMap,
		PaymentMethodList:   userSubscription.PaymentMethodList,
	}, true, nil
}
