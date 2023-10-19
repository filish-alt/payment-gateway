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
	"github.com/shopspring/decimal"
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
func (d *discount) CreateDiscounts(ctx context.Context, req dto.CreateDiscountParams) (*dto.Discount, error) {
	Discount, err := d.persistenceQueries.Queries.CreateMerchantDiscountnew(ctx,
		db.CreateMerchantDiscountnewParams{
			DiscountCode:         req.DiscountCode,
			MerchantID:           req.MerchantID,
			ProductIds:           req.ProductIds,
			PriceIds:             req.PriceIds,
			PaymentMethodIds:     req.PaymentMethodIds,
			MaxBudget:            sql.Int64OrNull(req.MaxBudget),
			MaxRedemption:        sql.Int64OrNull(req.MaxRedemption),
			MaxRedemptionPerUser: req.MaxRedemptionPerUser,
			EffectiveTo:          req.EffectiveTo,
			EffectiveFrom:        req.EffectiveFrom,
			Duration:             db.DurationEnum(req.Duration),
			NumberOfCycles:       sql.Int64OrNull(req.NumberOfCycles),
			PercentageOff:        sql.DecimalOrNull(req.PercentageOff),
			AmountOff:            decimal.NullDecimal{},
			CurrencyID:           sql.UUIDOrNull(req.CurrencyID),
		})
	if err != nil {
		err = errors.ErrUnableToCreate.Wrap(err, "unable to create merchant discount")
		d.logger.Error(ctx, "unable to create merchant discount", zap.Error(err),
			zap.String("merchant_id", req.MerchantID.String()), zap.String("discount_code", req.DiscountCode))
		return nil, err
	}
	return &dto.Discount{
		MerchantDiscount: dto.MerchantDiscount{
			ID:           Discount.MerchantDiscountID,
			DiscountCode: Discount.MerchantDiscountCode,
			MerchantID:   Discount.MerchantID,
			Status:       constant.Status(Discount.MerchantDiscountStatus),
			CreatedAt:    Discount.MerchantDiscountCreatedAt,
			UpdatedAt:    Discount.MerchantDiscountUpdatedAt,
		},
		ProductIds:           Discount.ProductIds,
		PriceIds:             Discount.PriceIds,
		PaymentMethodIds:     Discount.PaymentMethodIds,
		MaxBudget:            req.MaxBudget,
		MaxRedemption:        req.MaxRedemption,
		MaxRedemptionPerUser: req.MaxRedemptionPerUser,
		EffectiveTo:          Discount.EffectiveTo,
		EffectiveFrom:        Discount.EffectiveFrom,
		Duration:             constant.Duration(Discount.Duration),
		NumberOfCycles:       Discount.NumberOfCycles.Int64,
		PercentageOff:        Discount.PercentageOff.Decimal,
		AmountOff:            Discount.AmountOff.Decimal,
		CurrencyID:           Discount.CurrencyID.UUID,
		Status:               constant.Status(Discount.Status),
		CreatedAt:            Discount.CreatedAt,
		UpdatedAt:            Discount.UpdatedAt,
	}, nil
}
