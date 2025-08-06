package discount

import (
	"context"
	"encoding/json"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/errors/sqlcerr"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type discount struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func INIT(persistence persistencedb.PersistenceDB,
	logger logit.Logger,
) storage.Discount {
	return &discount{
		persistenceQueries: persistence,
		logger:             logger,
	}
}

func (d *discount) CreateDiscounts(ctx context.Context, req dto.CreateDiscountParams,
	merchantID uuid.UUID,
) (*dto.Discount, error) {
	discount, err := d.persistenceQueries.CreateMerchantDiscountnew(ctx,
		db.CreateMerchantDiscountnewParams{
			Code:                 sql.StringOrNull(req.DiscountCode),
			MerchantID:           merchantID,
			PaymentMethodIds:     req.PaymentMethodIDs,
			MaxBudget:            sql.Int64OrNull(req.MaxBudget),
			MaxRedemption:        sql.Int64OrNull(req.MaxRedemption),
			MaxRedemptionPerUser: req.MaxRedemptionPerUser,
			EffectiveTo:          req.EffectiveTo,
			EffectiveFrom:        req.EffectiveFrom,
			Duration:             db.DurationEnum(req.Duration),
			NumberOfCycles:       sql.Int64OrNull(req.NumberOfCycles),
			DiscountType:         db.AmountType(req.DiscountType),
			Amount:               req.Amount,
			PaymentType:          string(req.PaymentType),
			CurrencyID:           req.CurrencyID,
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create merchant discount")
		d.logger.Error(ctx, "unable to create merchant discount", zap.Error(err),
			zap.String("merchant_id", merchantID.String()), zap.String("discount_code", req.DiscountCode))

		return nil, err
	}

	if err := d.CreatePriceDiscountAmounts(ctx, dto.CreatePlanDiscount{
		PlanAmount: req.PriceAmount,
		DiscountID: discount.ID,
	}); err != nil {
		return nil, err
	}

	return &dto.Discount{
		MerchantDiscount: dto.MerchantDiscount{
			ID:         discount.DiscountCodesID,
			Code:       discount.MerchantDiscountCode.String,
			MerchantID: discount.MerchantID,
			Status:     constant.Status(discount.MerchantDiscountStatus),
			CreatedAt:  discount.MerchantDiscountCreatedAt,
			UpdatedAt:  discount.MerchantDiscountUpdatedAt,
		},
		ID:                   discount.ID,
		PaymentMethodIDs:     discount.PaymentMethodIds,
		MaxBudget:            req.MaxBudget,
		MaxRedemption:        req.MaxRedemption,
		MaxRedemptionPerUser: req.MaxRedemptionPerUser,
		EffectiveTo:          discount.EffectiveTo,
		EffectiveFrom:        discount.EffectiveFrom,
		Duration:             constant.Duration(discount.Duration),
		NumberOfCycles:       discount.NumberOfCycles.Int64,
		DiscountType:         constant.AmountType(discount.DiscountType),
		CurrencyID:           discount.CurrencyID,
		Status:               constant.Status(discount.Status),
		PaymentType:          constant.PaymentType(discount.PaymentType),
		Amount:               discount.Amount,
		CreatedAt:            discount.CreatedAt,
		UpdatedAt:            discount.UpdatedAt,
	}, nil
}

func (d *discount) GetDiscountListByCodes(ctx context.Context, param pagewave.FilterParams,
	discountCode string,
) ([]dto.DiscountList, *response.MetaData, error) {
	discounts, metadate, err := d.persistenceQueries.GetAllDiscounts(ctx, param, discountCode)
	if err != nil {
		err := errors.ErrUnableToGet.Wrap(err, "unable to get discount")
		d.logger.Error(ctx, "unable to get discount", zap.Error(err))

		return nil, nil, err
	}

	discountlist := []dto.DiscountList{}

	for _, discount := range discounts {
		planDiscounts := []dto.PlanDiscount{}
		if discount.PlanDiscounts.Bytes != nil {
			if err := json.Unmarshal(discount.PlanDiscounts.Bytes, &planDiscounts); err != nil {
				err = errors.ErrBadRequest.Wrap(err, "unable to unmarshal plan discount fields")
				d.logger.Error(ctx,
					"unable to unmarshal plan discount fields", zap.Error(err),
					zap.String("pland discount", string(discount.PlanDiscounts.Bytes)))

				return nil, nil, err
			}
		}

		discountlist = append(discountlist, dto.DiscountList{
			Discount: dto.Discount{
				ID:                   discount.ID,
				PaymentMethodIDs:     discount.PaymentMethodIDs,
				MaxBudget:            discount.MaxBudget.Int64,
				MaxRedemption:        discount.MaxRedemption.Int64,
				MaxRedemptionPerUser: discount.MaxRedemptionPerUser,
				EffectiveTo:          discount.EffectiveTo,
				EffectiveFrom:        discount.EffectiveFrom,
				Duration:             discount.Duration,
				NumberOfCycles:       discount.NumberOfCycles.Int64,
				DiscountType:         discount.DiscountType,
				CurrencyID:           discount.CurrencyID,
				Status:               discount.Status,
				PaymentType:          discount.PaymentType,
				Amount:               discount.Amount,
				CreatedAt:            discount.CreatedAt,
				UpdatedAt:            discount.UpdatedAt,
			},
			PlanDiscount: planDiscounts,
		})
	}

	return discountlist, metadate, nil
}

func (d *discount) GetDiscountCodesList(ctx context.Context, param pagewave.FilterParams,
) ([]dto.MerchantDiscount, *response.MetaData, error) {
	discounts, metadate, err := d.persistenceQueries.GetAllDiscountCodes(ctx, param)
	if err != nil {
		err := errors.ErrUnableToGet.Wrap(err, "unable to get discount_codes")
		d.logger.Error(ctx, "unable to get discount_codes", zap.Error(err))

		return nil, nil, err
	}

	discountlist := []dto.MerchantDiscount{}
	for _, discount := range discounts {
		discountlist = append(discountlist, dto.MerchantDiscount{
			ID:         discount.DiscountCodesID,
			Code:       discount.MerchantDiscountCode,
			MerchantID: discount.MerchantID,
			Status:     discount.MerchantDiscountStatus,
			CreatedAt:  discount.MerchantDiscountCreatedAt,
			UpdatedAt:  discount.MerchantDiscountUpdatedAt,
		})
	}

	return discountlist, metadate, nil
}

func (d *discount) GetActiveSubscriptionDiscount(ctx context.Context, req dto.FetchActiveDiscountParams) (
	*dto.Discount, bool, error,
) {
	discount, err := d.persistenceQueries.GetActiveSubscriptionDiscount(
		ctx,
		db.GetActiveSubscriptionDiscountParams{
			Code:             sql.StringOrNull(req.DiscountCode),
			MerchantID:       req.MerchantID,
			PriceID:          req.PriceID,
			PaymentMethodIds: sql.UUIDOrNull(req.PaymentMethodID),
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			d.logger.Error(ctx,
				"discount not found",
				zap.String("discount-code", req.DiscountCode),
			)

			return nil, false, nil
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get discount")
		d.logger.Error(ctx,
			"unable to get the discount",
			zap.String("discount-code", req.DiscountCode),
			zap.Error(err))

		return nil, false, err
	}

	return &dto.Discount{
		MerchantDiscount: dto.MerchantDiscount{
			ID:         discount.DiscountCodesID,
			Code:       discount.MerchantDiscountCode.String,
			MerchantID: discount.MerchantID,
			Status:     constant.Status(discount.MerchantDiscountStatus),
			CreatedAt:  discount.MerchantDiscountCreatedAt,
			UpdatedAt:  discount.MerchantDiscountUpdatedAt,
		},
		PlanDiscount: dto.PlanDiscount{
			ID:         discount.PerSubscriptionPlanID,
			PriceID:    discount.PerSubscriptionPlanID,
			DiscountID: discount.PerSubscriptionPlanDiscountID,
			Amount:     discount.PerSubscriptionPlanAmount,
			CreatedAt:  discount.PerSubscriptionPlanCreatedAt,
			UpdatedAt:  discount.PerSubscriptionPlanUpdatedAt,
		},
		ID:                   discount.ID,
		PaymentMethodIDs:     discount.PaymentMethodIds,
		MaxBudget:            discount.MaxBudget.Int64,
		MaxRedemption:        discount.MaxRedemption.Int64,
		MaxRedemptionPerUser: discount.MaxRedemptionPerUser,
		EffectiveTo:          discount.EffectiveTo,
		EffectiveFrom:        discount.EffectiveFrom,
		Duration:             constant.Duration(discount.Duration),
		NumberOfCycles:       discount.NumberOfCycles.Int64,
		DiscountType:         constant.AmountType(discount.DiscountType),
		CurrencyID:           discount.CurrencyID,
		Status:               constant.Status(discount.Status),
		Amount:               discount.Amount,
		PaymentType:          constant.PaymentType(discount.PaymentType),
		CreatedAt:            discount.CreatedAt,
		UpdatedAt:            discount.UpdatedAt,
	}, true, nil
}

func (d *discount) GetActivePaymentDiscount(ctx context.Context, req dto.FetchActiveDiscountParams) (
	*dto.Discount, bool, error,
) {
	discount, err := d.persistenceQueries.GetActivePaymentDiscount(ctx, db.GetActivePaymentDiscountParams{
		Code:             sql.StringOrNull(req.DiscountCode),
		MerchantID:       req.MerchantID,
		PaymentMethodIds: sql.UUIDOrNull(req.PaymentMethodID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			d.logger.Error(ctx,
				"discount not found",
				zap.String("discount-code", req.DiscountCode),
			)

			return nil, false, nil
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get discount")
		d.logger.Error(ctx,
			"unable to get the discount",
			zap.String("discount-code", req.DiscountCode),
			zap.Error(err))

		return nil, false, err
	}
	// ToDO: use amount for one time payment
	return &dto.Discount{
		MerchantDiscount: dto.MerchantDiscount{
			ID:         discount.DiscountCodesID,
			Code:       discount.MerchantDiscountCode.String,
			MerchantID: discount.MerchantID,
			Status:     constant.Status(discount.MerchantDiscountStatus),
			CreatedAt:  discount.MerchantDiscountCreatedAt,
			UpdatedAt:  discount.MerchantDiscountUpdatedAt,
		},
		ID:                   discount.ID,
		PaymentMethodIDs:     discount.PaymentMethodIds,
		MaxBudget:            discount.MaxBudget.Int64,
		MaxRedemption:        discount.MaxRedemption.Int64,
		MaxRedemptionPerUser: discount.MaxRedemptionPerUser,
		EffectiveTo:          discount.EffectiveTo,
		EffectiveFrom:        discount.EffectiveFrom,
		Duration:             constant.Duration(discount.Duration),
		NumberOfCycles:       discount.NumberOfCycles.Int64,
		DiscountType:         constant.AmountType(discount.DiscountType),
		CurrencyID:           discount.CurrencyID,
		Status:               constant.Status(discount.Status),
		PaymentType:          constant.PaymentType(discount.PaymentType),
		Amount:               discount.Amount,
		CreatedAt:            discount.CreatedAt,
		UpdatedAt:            discount.UpdatedAt,
	}, true, nil
}

func (d *discount) GetDiscountByID(ctx context.Context, merchantID,
	discountID uuid.UUID,
) (*dto.Discount, error) {
	discount, err := d.persistenceQueries.GetDiscountByID(ctx, db.GetDiscountByIDParams{
		ID:         discountID,
		MerchantID: sql.UUIDOrNull(merchantID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "discount not found")

			d.logger.Error(ctx,
				"discount not found",
				zap.String("discount-id", discountID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get discount")
		d.logger.Error(ctx,
			"unable to get the discount",
			zap.String("discount-id", discountID.String()),
			zap.Error(err))

		return nil, err
	}

	return &dto.Discount{
		MerchantDiscount: dto.MerchantDiscount{
			ID:         discount.DiscountCodesID,
			Code:       discount.MerchantDiscountCode.String,
			MerchantID: discount.MerchantID,
			Status:     constant.Status(discount.MerchantDiscountStatus),
			CreatedAt:  discount.MerchantDiscountCreatedAt,
			UpdatedAt:  discount.MerchantDiscountUpdatedAt,
		},
		ID:                   discount.ID,
		PaymentMethodIDs:     discount.PaymentMethodIds,
		MaxBudget:            discount.MaxBudget.Int64,
		MaxRedemption:        discount.MaxRedemption.Int64,
		MaxRedemptionPerUser: discount.MaxRedemptionPerUser,
		EffectiveTo:          discount.EffectiveTo,
		EffectiveFrom:        discount.EffectiveFrom,
		Duration:             constant.Duration(discount.Duration),
		NumberOfCycles:       discount.NumberOfCycles.Int64,
		DiscountType:         constant.AmountType(discount.DiscountType),
		CurrencyID:           discount.CurrencyID,
		Status:               constant.Status(discount.Status),
		PaymentType:          constant.PaymentType(discount.PaymentType),
		Amount:               discount.Amount,
		CreatedAt:            discount.CreatedAt,
		UpdatedAt:            discount.UpdatedAt,
	}, nil
}

func (d *discount) GetDiscountByPriceID(ctx context.Context, merchantID,
	discountID, priceID uuid.UUID,
) (*dto.Discount, error) {
	discount, err := d.persistenceQueries.GetDiscountByPriceID(ctx, db.GetDiscountByPriceIDParams{
		ID:         discountID,
		PriceID:    priceID,
		MerchantID: sql.UUIDOrNull(merchantID),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "discount not found")

			d.logger.Error(ctx,
				"discount not found",
				zap.String("discount-id", discountID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get discount")
		d.logger.Error(ctx,
			"unable to get the discount",
			zap.String("discount-id", discountID.String()),
			zap.Error(err))

		return nil, err
	}

	return &dto.Discount{
		MerchantDiscount: dto.MerchantDiscount{
			ID:         discount.DiscountCodesID,
			Code:       discount.MerchantDiscountCode.String,
			MerchantID: discount.MerchantID,
			Status:     constant.Status(discount.MerchantDiscountStatus),
			CreatedAt:  discount.MerchantDiscountCreatedAt,
			UpdatedAt:  discount.MerchantDiscountUpdatedAt,
		},
		PlanDiscount: dto.PlanDiscount{
			ID:         discount.PlanDiscountID,
			DiscountID: discount.PlanDiscountDiscountID,
			PriceID:    discount.PlanDiscountPriceID,
			Amount:     discount.PlandDiscountAmount,
			CreatedAt:  discount.PlanDiscountCreatedAt,
			UpdatedAt:  discount.PlanDiscountUpdatedAt,
		},
		ID:                   discount.ID,
		PaymentMethodIDs:     discount.PaymentMethodIds,
		MaxBudget:            discount.MaxBudget.Int64,
		MaxRedemption:        discount.MaxRedemption.Int64,
		MaxRedemptionPerUser: discount.MaxRedemptionPerUser,
		EffectiveTo:          discount.EffectiveTo,
		EffectiveFrom:        discount.EffectiveFrom,
		Duration:             constant.Duration(discount.Duration),
		NumberOfCycles:       discount.NumberOfCycles.Int64,
		DiscountType:         constant.AmountType(discount.DiscountType),
		CurrencyID:           discount.CurrencyID,
		Status:               constant.Status(discount.Status),
		PaymentType:          constant.PaymentType(discount.PaymentType),
		Amount:               discount.Amount,
		CreatedAt:            discount.CreatedAt,
		UpdatedAt:            discount.UpdatedAt,
	}, nil
}

func (d *discount) UpdateDiscount(ctx context.Context, req dto.UpdateDiscountParams,
	discountID uuid.UUID,
) (*dto.Discount, error) {
	discount, err := d.persistenceQueries.UpdateDiscount(ctx, db.UpdateDiscountParams{
		ID: discountID,
		Status: db.NullStatus{
			Status: db.Status(req.Status),
			Valid:  req.Status != "",
		},
		MaxBudget:            sql.Int64OrNull(req.MaxBudget),
		MaxRedemption:        sql.Int64OrNull(req.MaxRedemption),
		MaxRedemptionPerUser: sql.Int64OrNull(req.MaxRedemptionPerUser),
		PaymentMethodIds:     req.PaymentMethodIDs,
		EffectiveTo:          sql.TimeOrNull(req.EffectiveTo),
		EffectiveFrom:        sql.TimeOrNull(req.EffectiveFrom),
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "discount not found")

			d.logger.Error(ctx,
				"discount not found",
				zap.String("discount-id", discountID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update discount")
		d.logger.Error(ctx,
			"unable to update discount", zap.Error(err))

		return nil, err
	}

	return &dto.Discount{
		ID:                   discount.ID,
		PaymentMethodIDs:     discount.PaymentMethodIds,
		MaxBudget:            discount.MaxBudget.Int64,
		MaxRedemption:        discount.MaxRedemption.Int64,
		MaxRedemptionPerUser: discount.MaxRedemptionPerUser,
		EffectiveTo:          discount.EffectiveTo,
		EffectiveFrom:        discount.EffectiveFrom,
		Duration:             constant.Duration(discount.Duration),
		NumberOfCycles:       discount.NumberOfCycles.Int64,
		DiscountType:         constant.AmountType(discount.DiscountType),
		CurrencyID:           discount.CurrencyID,
		Status:               constant.Status(discount.Status),
		PaymentType:          constant.PaymentType(discount.PaymentType),
		Amount:               discount.Amount,
		CreatedAt:            discount.CreatedAt,
		UpdatedAt:            discount.UpdatedAt,
	}, nil
}
func (d *discount) UpdateDiscountStatus(ctx context.Context,
	discountID uuid.UUID,
) (*dto.Discount, error) {
	discount, err := d.persistenceQueries.UpdateDiscountStatus(ctx, discountID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "discount not found")

			d.logger.Error(ctx,
				"discount not found",
				zap.String("discount-id", discountID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToUpdate.Wrap(err, "unable to update discount")
		d.logger.Error(ctx,
			"unable to update discount", zap.Error(err))

		return nil, err
	}

	return discount, nil
}

func (d *discount) DiscountCodeExists(ctx context.Context, code string,
	merchantID uuid.UUID,
) (constant.StatusBool, error) {
	_, err := d.persistenceQueries.ValidateDiscountCode(ctx, db.ValidateDiscountCodeParams{
		Code:       sql.StringOrNull(code),
		MerchantID: merchantID,
	})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			return constant.StatusBoolNO, nil
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get discount code")
		d.logger.Error(ctx, "unable to get discount code", zap.Error(err),
			zap.String("discount_code", code))

		return constant.StatusBoolNO, err
	}

	return constant.StatusBoolYes, nil
}

func (d *discount) CreatePriceDiscountAmounts(ctx context.Context,
	req dto.CreatePlanDiscount,
) error {
	for _, p := range req.PlanAmount {
		err := d.persistenceQueries.CreatePlanDiscount(ctx,
			db.CreatePlanDiscountParams{
				PriceID:    p.PriceID,
				Amount:     p.Amount,
				DiscountID: req.DiscountID,
			})
		if err != nil {
			err = errors.ErrUnableToCreate.Wrap(err, "unable to create price discount amounts")
			d.logger.Error(ctx, "unable to create price discount amounts", zap.Error(err))

			return err
		}
	}

	return nil
}

func (d *discount) GetPerPlanDiscountByDiscountID(ctx context.Context,
	discountID uuid.UUID,
) ([]dto.PlanDiscount, error) {
	discounts, err := d.persistenceQueries.GetPlanDiscountByDiscountID(ctx, discountID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			err := errors.ErrNoRecordFound.Wrap(err, "discount not found")

			d.logger.Error(ctx,
				"discount not found",
				zap.String("discount-id", discountID.String()),
			)

			return nil, err
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get discount")
		d.logger.Error(ctx,
			"unable to get the discount",
			zap.String("discount-id", discountID.String()),
			zap.Error(err))

		return nil, err
	}

	discountlist := []dto.PlanDiscount{}
	for _, discount := range discounts {
		discountlist = append(discountlist, dto.PlanDiscount{
			ID:         discount.ID,
			PriceID:    discount.PriceID,
			DiscountID: discount.DiscountID,
			Amount:     discount.Amount,
			CreatedAt:  discount.CreatedAt,
			UpdatedAt:  discount.UpdatedAt,
		})
	}

	return discountlist, nil
}

func (d *discount) DeactivateDiscounts(ctx context.Context, discountID uuid.UUID) error {
	err := d.persistenceQueries.InactiveDiscounts(ctx, discountID)
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
				err := errors.ErrNoRecordFound.Wrap(err, "discount not found")
				d.logger.Error(ctx,
					"discount not found",
					zap.Error(err),
					zap.String("discount-id", discountID.String()),
				)

				return err
			}

			err = errors.ErrUnableToUpdate.Wrap(err, "unable to update discount")
			d.logger.Error(ctx,
				"unable to update discount",
				zap.Error(err),
				zap.String("discount-id", discountID.String()),
			)

			return err
		}
	}

	return nil
}

func (d *discount) CreateAutomaticDiscount(ctx context.Context,
	merchantID uuid.UUID, param dto.CreateDiscountParams) (*dto.Discount, error) {
	discount, err := d.persistenceQueries.CreateAutomaticDiscount(ctx, merchantID, param)
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create automatic merchant discount")
		d.logger.Error(ctx, "unable to create automatic merchant discount", zap.Error(err),
			zap.String("merchant_id", merchantID.String()), zap.Bool("is_automatic", param.IsAutomatic))

		return nil, err
	}

	return discount, nil
}

func (d *discount) GetActiveAutomaticOneTimeDiscount(ctx context.Context,
	param dto.FetchActiveDiscountParams) (*dto.Discount, bool, error) {
	discount, err := d.persistenceQueries.GetActiveAutomaticOneTimeDiscount(ctx,
		db.GetActiveAutomaticOneTimeDiscountParams{
			MerchantID:       param.MerchantID,
			PaymentMethodIds: sql.UUIDOrNull(param.PaymentMethodID),
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			d.logger.Warn(ctx, "automatic onetime discount not found",
				zap.String("merchant-id", param.MerchantID.String()),
			)

			return nil, false, nil
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get automatic onetime discount")
		d.logger.Error(ctx, "unable to get automatic onetime discount",
			zap.Error(err),
			zap.String("merchant-id", param.MerchantID.String()))

		return nil, false, err
	}

	return &dto.Discount{
		MerchantDiscount: dto.MerchantDiscount{
			ID:          discount.DiscountCodesID,
			IsAutomatic: constant.StatusBool(discount.DiscountCodeAutomatic),
			MerchantID:  discount.MerchantID,
			Status:      constant.Status(discount.MerchantDiscountStatus),
			CreatedAt:   discount.MerchantDiscountCreatedAt,
			UpdatedAt:   discount.MerchantDiscountUpdatedAt,
		},
		ID:                   discount.ID,
		PaymentMethodIDs:     discount.PaymentMethodIds,
		MaxBudget:            discount.MaxBudget.Int64,
		MaxRedemption:        discount.MaxRedemption.Int64,
		MaxRedemptionPerUser: discount.MaxRedemptionPerUser,
		EffectiveTo:          discount.EffectiveTo,
		EffectiveFrom:        discount.EffectiveFrom,
		Duration:             constant.Duration(discount.Duration),
		NumberOfCycles:       discount.NumberOfCycles.Int64,
		DiscountType:         constant.AmountType(discount.DiscountType),
		CurrencyID:           discount.CurrencyID,
		Status:               constant.Status(discount.Status),
		PaymentType:          constant.PaymentType(discount.PaymentType),
		Amount:               discount.Amount,
		CreatedAt:            discount.CreatedAt,
		UpdatedAt:            discount.UpdatedAt,
	}, true, nil
}

func (d *discount) GetActiveAutomaticRecurringDiscount(ctx context.Context,
	param dto.FetchActiveDiscountParams) (*dto.Discount, bool, error) {
	discount, err := d.persistenceQueries.GetActiveAutomaticRecurringDiscount(ctx,
		db.GetActiveAutomaticRecurringDiscountParams{
			MerchantID:       param.MerchantID,
			PriceID:          param.PriceID,
			PaymentMethodIds: sql.UUIDOrNull(param.PaymentMethodID),
		})
	if err != nil {
		if sqlcerr.Is(err, sqlcerr.ErrNoRows) {
			d.logger.Warn(ctx, "automatic recurring discount not found",
				zap.String("merchant-id", param.MerchantID.String()),
				zap.String("price-id", param.PriceID.String()),
			)

			return nil, false, nil
		}

		err = errors.ErrUnableToGet.Wrap(err, "unable to get automatic recurring discount")
		d.logger.Error(ctx, "unable to get automatic recurring discount",
			zap.Error(err),
			zap.String("merchant-id", param.MerchantID.String()),
			zap.String("price-id", param.PriceID.String()),
		)

		return nil, false, err
	}

	return &dto.Discount{
		MerchantDiscount: dto.MerchantDiscount{
			ID:          discount.DiscountCodesID,
			IsAutomatic: constant.StatusBool(discount.DiscountCodeAutomatic),
			MerchantID:  discount.MerchantID,
			Status:      constant.Status(discount.MerchantDiscountStatus),
			CreatedAt:   discount.MerchantDiscountCreatedAt,
			UpdatedAt:   discount.MerchantDiscountUpdatedAt,
		},
		PlanDiscount: dto.PlanDiscount{
			ID:         discount.PerSubscriptionPlanID,
			PriceID:    discount.PerSubscriptionPlanID,
			DiscountID: discount.PerSubscriptionPlanDiscountID,
			Amount:     discount.PerSubscriptionPlanAmount,
			CreatedAt:  discount.PerSubscriptionPlanCreatedAt,
			UpdatedAt:  discount.PerSubscriptionPlanUpdatedAt,
		},
		ID:                   discount.ID,
		PaymentMethodIDs:     discount.PaymentMethodIds,
		MaxBudget:            discount.MaxBudget.Int64,
		MaxRedemption:        discount.MaxRedemption.Int64,
		MaxRedemptionPerUser: discount.MaxRedemptionPerUser,
		EffectiveTo:          discount.EffectiveTo,
		EffectiveFrom:        discount.EffectiveFrom,
		Duration:             constant.Duration(discount.Duration),
		NumberOfCycles:       discount.NumberOfCycles.Int64,
		DiscountType:         constant.AmountType(discount.DiscountType),
		CurrencyID:           discount.CurrencyID,
		Status:               constant.Status(discount.Status),
		Amount:               discount.Amount,
		PaymentType:          constant.PaymentType(discount.PaymentType),
		CreatedAt:            discount.CreatedAt,
		UpdatedAt:            discount.UpdatedAt,
	}, true, nil
}
