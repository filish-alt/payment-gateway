package discount

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/db"
	"paymentgateway/internal/constant/model/dto"
	persistencedb "paymentgateway/internal/constant/persistenceDB"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/utils.git/sql"
	"github.com/google/uuid"
	"go.uber.org/zap"
)

type discount struct {
	persistenceQueries persistencedb.PersistenceDB
	logger             logit.Logger
}

func INIT(persistence persistencedb.PersistenceDB,
	logger logit.Logger) storage.Discount {
	return &discount{
		persistenceQueries: persistence,
		logger:             logger,
	}
}
func (d *discount) CreateDiscounts(ctx context.Context, req dto.CreateDiscountParams,
	merchantID uuid.UUID) (*dto.Discount, error) {
	Discount, err := d.persistenceQueries.Queries.CreateMerchantDiscountnew(ctx,
		db.CreateMerchantDiscountnewParams{
			Code:                 req.DiscountCode,
			PriceIds:             req.PriceIds,
			MerchantID:           merchantID,
			PaymentMethodIds:     req.PaymentMethodIds,
			MaxBudget:            sql.Int64OrNull(req.MaxBudget),
			MaxRedemption:        sql.Int64OrNull(req.MaxRedemption),
			MaxRedemptionPerUser: req.MaxRedemptionPerUser,
			EffectiveTo:          req.EffectiveTo,
			EffectiveFrom:        req.EffectiveFrom,
			Duration:             db.DurationEnum(req.Duration),
			NumberOfCycles:       sql.Int64OrNull(req.NumberOfCycles),
			DiscountType:         db.DiscountType(req.DiscountType),
			Amount:               sql.DecimalOrNull(req.Amount),
			CurrencyID:           sql.UUIDOrNull(req.CurrencyID),
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create merchant discount")
		d.logger.Error(ctx, "unable to create merchant discount", zap.Error(err),
			zap.String("merchant_id", merchantID.String()), zap.String("discount_code", req.DiscountCode))
		return nil, err
	}
	return &dto.Discount{
		MerchantDiscount: dto.MerchantDiscount{
			ID:           Discount.DiscountCodesID,
			DiscountCode: Discount.MerchantDiscountCode,
			MerchantID:   Discount.MerchantID,
			Status:       constant.Status(Discount.MerchantDiscountStatus),
			CreatedAt:    Discount.MerchantDiscountCreatedAt,
			UpdatedAt:    Discount.MerchantDiscountUpdatedAt,
		},
		ID:                   Discount.ID,
		PriceIds:             Discount.PriceIds,
		PaymentMethodIds:     Discount.PaymentMethodIds,
		MaxBudget:            req.MaxBudget,
		MaxRedemption:        req.MaxRedemption,
		MaxRedemptionPerUser: req.MaxRedemptionPerUser,
		EffectiveTo:          Discount.EffectiveTo,
		EffectiveFrom:        Discount.EffectiveFrom,
		Duration:             constant.Duration(Discount.Duration),
		NumberOfCycles:       Discount.NumberOfCycles.Int64,
		DiscountType:         constant.DiscountType(Discount.DiscountType),
		Amount:               Discount.Amount.Decimal,
		CurrencyID:           Discount.CurrencyID.UUID,
		Status:               constant.Status(Discount.Status),
		CreatedAt:            Discount.CreatedAt,
		UpdatedAt:            Discount.UpdatedAt,
	}, nil
}
