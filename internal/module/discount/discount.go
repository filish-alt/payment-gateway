package discount

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type discount struct {
	discountpersistance     storage.Discount
	pricePersistance        storage.Price
	subscriptionPersistance storage.UserSubscription
	logger                  logit.Logger
}

func INIT(persistence storage.Discount,
	pricePersistance storage.Price,
	subscriptionPersistance storage.UserSubscription,
	logger logit.Logger) module.Discount {
	return &discount{
		discountpersistance:     persistence,
		logger:                  logger,
		pricePersistance:        pricePersistance,
		subscriptionPersistance: subscriptionPersistance,
	}
}
func (d *discount) CreateDiscounts(ctx context.Context, req dto.CreateDiscountParams) (*dto.Discount, error) {
	merchantID, err := uuid.Parse(ctx.Value("x-tenant").(string))
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
		d.logger.Error(ctx, "invalid merchant id", zap.Any("merchant-id", ctx.Value("x-tenant")), zap.Error(err))
		return nil, err
	}
	if err := validation.Validate(req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		d.logger.Error(ctx,
			"Invalid Input", zap.Error(err), zap.String("merchant-id", merchantID.String()))
		return nil, err
	}

	if req.PriceIds != nil {
		if err := d.pricePersistance.CheckIfAllPricesAreValid(ctx, dto.CheckIfAllPricesAreValidParams{
			MerchantID: merchantID,
			PricesID:   req.PriceIds,
			CurrencyID: req.CurrencyID,
		}); err != nil {
			return nil, err
		}
	}
	return d.discountpersistance.CreateDiscounts(ctx, req, merchantID)
}

func (d *discount) ValidateDiscount(ctx context.Context, req dto.ValidateDiscount) (
	*dto.DiscountedSubscriptionDetail, error) {
	if err := validation.Validate(req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		d.logger.Error(ctx,
			"Invalid Input", zap.Error(err), zap.String("subscription-id",
				req.SubscriptionID.String()), zap.String("discount-code", req.Code))
		return nil, err
	}
	userSubscription, err := d.subscriptionPersistance.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
		ID: req.SubscriptionID,
	})
	if err != nil {
		return nil, err
	}
	discount, ok, err := d.discountpersistance.FetchActiveDiscountByCode(ctx, dto.FetchActiveDiscountParams{
		Code:    req.Code,
		PriceID: userSubscription.Price.ID,
	})
	if err != nil {
		return nil, err
	}
	if !ok {
		err := errors.ErrInvalidUserInput.New("At present, this discount code is inactive")
		d.logger.Info(ctx, "At present, this discount code is inactive",
			zap.Error(err), zap.String("discount_code", req.Code))
		return nil, err
	}
	CustomerUsage, err := d.subscriptionPersistance.CheckCustomerDiscountUsage(ctx,
		dto.GetCustomerDiscountUsage{
			DiscountID: discount.ID,
			CustomerID: userSubscription.Customer.ID,
		})
	if err != nil {
		return nil, err
	}
	if CustomerUsage >= discount.MaxRedemptionPerUser {
		err := errors.ErrInvalidUserInput.New("At present, this discount code is inactive")
		d.logger.Info(ctx, "At present, this discount code is inactive",
			zap.Error(err), zap.String("discount_code", req.Code))
		return nil, err
	}
	discountvalue := discount.Amount
	if discount.DiscountType == constant.DiscountTypePERCENT {
		discountvalue = userSubscription.Price.Amount.Mul(
			discount.Amount.Div(decimal.NewFromInt(100)))
	}
	totalUsage, err := d.subscriptionPersistance.GetDiscountUsage(ctx, discount.ID)
	if err != nil {
		return nil, err
	}
	if discount.MaxBudget != 0 {
		usageAmount := discount.Amount.Mul(decimal.NewFromInt(totalUsage)).Add(discountvalue)
		if decimal.NewFromInt(discount.MaxBudget).LessThan(usageAmount) {
			err := errors.ErrInvalidUserInput.New("At present, this discount code is inactive")
			d.logger.Info(ctx, "At present, this discount code is inactive",
				zap.Error(err), zap.String("discount_code", req.Code))
			return nil, err
		}
	} else if discount.MaxRedemption <= totalUsage {
		err := errors.ErrInvalidUserInput.New("At present, this discount code is inactive")
		d.logger.Info(ctx, "At present, this discount code is inactive",
			zap.Error(err), zap.String("discount_code", req.Code))
		return nil, err
	}
	return &dto.DiscountedSubscriptionDetail{
		Discount:  *discount,
		OldAmount: userSubscription.Price.Amount,
		DiscountedAmount: userSubscription.Price.
			Amount.Sub(discountvalue),
	}, nil
}
