package discount

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type discount struct {
	discountpersistance      storage.Discount
	pricePersistance         storage.Price
	subscriptionPersistance  storage.UserSubscription
	logger                   logit.Logger
	paymentIntentPersistance storage.PaymentIntent
}

func INIT(persistence storage.Discount,
	pricePersistance storage.Price,
	subscriptionPersistance storage.UserSubscription,
	paymentIntentPersistance storage.PaymentIntent,
	logger logit.Logger) module.Discount {
	return &discount{
		discountpersistance:      persistence,
		logger:                   logger,
		pricePersistance:         pricePersistance,
		subscriptionPersistance:  subscriptionPersistance,
		paymentIntentPersistance: paymentIntentPersistance,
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

	if req.PriceIDs != nil && len(req.PriceIDs) != 0 {
		if err := d.pricePersistance.CheckIfAllPricesAreValid(ctx,
			dto.CheckIfAllPricesAreValidParams{
				MerchantID: merchantID,
				PricesID:   req.PriceIDs,
				CurrencyID: req.CurrencyID,
			}); err != nil {
			return nil, err
		}
	}
	return d.discountpersistance.CreateDiscounts(ctx, req, merchantID)
}

func (d *discount) GetDiscountlistByCodes(ctx context.Context, param pagewave.PgnFltQueryParams,
	merchantID, discountCode string) ([]dto.Discount, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "d.updated_at",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "d.created_at",
		},
		{
			Name:   "max_budget",
			Type:   pagewave.Number,
			DBName: "d.max_budget",
		},

		{
			Name:   "max_redemption",
			Type:   pagewave.Number,
			DBName: "d.max_redemption",
		},
		{
			Name:   "max_redemption_per_user",
			Type:   pagewave.Number,
			DBName: "d.max_redemption_per_user",
		},
		{
			Name:   "effective_to",
			Type:   pagewave.Date,
			DBName: "d.effective_to",
		},
		{
			Name:   "effective_from",
			Type:   pagewave.Date,
			DBName: "d.effective_from",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "d.status",
		},

		{
			Name: "duration",
			Type: pagewave.Enum,
			Values: []string{string(constant.DurationEnumForever),
				string(constant.DurationEnumOnce),
				string(constant.DurationEnumRepeating),
			},
			DBName: "d.duration",
		},
		{
			Name:   "amount",
			Type:   pagewave.Number,
			DBName: "d.amount",
		},

		{
			Name:   "number_of_cycles",
			Type:   pagewave.Number,
			DBName: "d.number_of_cycles",
		},
		{
			Name: "discount_type",
			Type: pagewave.Enum,
			Values: []string{
				string(constant.DiscountTypeFLAT),
				string(constant.DiscountTypePERCENT)},
			DBName: "d.discount_type",
		},
		{
			Name:   "currency_id",
			Type:   pagewave.String,
			DBName: "d.currency_id",
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})

	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		d.logger.Error(ctx, "invalid filed provided for filter param", zap.Error(err))
		return nil, nil, err
	}
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "merchant_id must be valid uuid")
		d.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID), zap.Error(err))
		return nil, nil, err

	}
	return d.discountpersistance.GetDiscountlistByCodes(ctx, filter, mID, discountCode)
}

func (d *discount) GetDiscountCodesList(ctx context.Context, param pagewave.PgnFltQueryParams,
	merchantID string) ([]dto.MerchantDiscount, *response.MetaData, error) {
	filter, err := param.ToFilterParams([]pagewave.FieldType{
		{
			Name:   "code",
			Type:   pagewave.String,
			DBName: "md.code",
		},
		{
			Name: "status",
			Type: pagewave.Enum,
			Values: []string{string(constant.StatusActive),
				string(constant.StatusInactive),
				string(constant.StatusPending),
			},
			DBName: "md.status",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "md.updated_at",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "md.created_at",
		},
	}, pagewave.Defaults{
		Sort: []pagewave.Sort{
			{
				Field: "created_at",
				Sort:  pagewave.SortDesc,
			},
		},
		PerPage: 10,
	})

	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid filter params provided")
		d.logger.Error(ctx, "invalid filed provided for filter param", zap.Error(err))
		return nil, nil, err
	}
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "merchant_id must be valid uuid")
		d.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID), zap.Error(err))
		return nil, nil, err

	}
	return d.discountpersistance.GetDiscountCodesList(ctx, filter, mID)
}
func (d *discount) ValidateDiscount(ctx context.Context, req dto.ValidateDiscount) (
	*dto.DiscountedSubscriptionDetail, error) {
	if err := validation.Validate(req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		d.logger.Error(ctx,
			"Invalid Input", zap.Error(err), zap.String("subscription-id",
				req.ID.String()), zap.String("discount-code", req.DiscountCode))
		return nil, err
	}
	userSubscription, err := d.subscriptionPersistance.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
		ID: req.ID,
	})
	if err != nil {
		return nil, err
	}
	discount, ok, err := d.discountpersistance.GetActiveSubscriptionDiscount(ctx, dto.FetchActiveDiscountParams{
		DiscountCode: req.DiscountCode,
		PriceID:      userSubscription.Price.ID,
	})
	if err != nil {
		return nil, err
	}
	if !ok {
		err := errors.ErrInvalidUserInput.New("The discount is not currently active")
		d.logger.Error(ctx, "The discount is not currently active",
			zap.Error(err), zap.String("discount_code", req.DiscountCode))
		return nil, err
	}
	err = d.subscriptionPersistance.CheckDiscountUsage(ctx, dto.CheckDiscountUsageParams{
		DiscountID: discount.ID,
		CustomerID: userSubscription.Customer.ID,
	})
	if err != nil {
		return nil, err
	}
	discountvalue := discount.Amount
	if discount.DiscountType == constant.DiscountTypePERCENT {
		discountvalue = userSubscription.Price.Amount.Mul(
			discount.Amount.Div(decimal.NewFromInt(100)))
	}
	return &dto.DiscountedSubscriptionDetail{
		Discount:  *discount,
		OldAmount: userSubscription.Price.Amount,
		DiscountedAmount: userSubscription.Price.
			Amount.Sub(discountvalue),
	}, nil
}
func (d *discount) ValidateWebDiscount(ctx context.Context, req dto.ValidateDiscount) (
	*dto.DiscountedSubscriptionDetail, error) {
	if err := validation.Validate(req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		d.logger.Error(ctx,
			"Invalid Input", zap.Error(err), zap.String("subscription-id",
				req.ID.String()), zap.String("discount-code", req.DiscountCode))
		return nil, err
	}
	pi, err := d.paymentIntentPersistance.GetPaymentIntentDetail(ctx, req.ID, uuid.Nil)
	if err != nil {
		return nil, err
	}
	discount, ok, err := d.discountpersistance.GetActivePaymentDiscount(ctx, dto.FetchActiveDiscountParams{
		DiscountCode: req.DiscountCode,
	})
	if err != nil {
		return nil, err
	}
	if !ok {
		err := errors.ErrInvalidUserInput.New("The discount is not currently active")
		d.logger.Error(ctx, "The discount is not currently active",
			zap.Error(err), zap.String("discount_code", req.DiscountCode))
		return nil, err
	}
	err = d.paymentIntentPersistance.CheckWebDiscountUsage(ctx, dto.CheckDiscountUsageParams{
		DiscountID: discount.ID,
		CustomerID: pi.Customer.ID,
	})
	if err != nil {
		return nil, err
	}
	discountvalue := discount.Amount
	return &dto.DiscountedSubscriptionDetail{
		Discount:  *discount,
		OldAmount: pi.Amount,
		DiscountedAmount: pi.
			Amount.Sub(discountvalue),
	}, nil
}
func (d *discount) GetDiscountByID(ctx context.Context, discountID, merchantID string) (*dto.Discount, error) {
	dID, err := uuid.Parse(discountID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "discount_id must be valid uuid")
		d.logger.Error(ctx, "invalid discount id", zap.String("discount-id", merchantID), zap.Error(err))
		return nil, err

	}
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "merchant_id must be valid uuid")
		d.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID), zap.Error(err))
		return nil, err

	}
	return d.discountpersistance.GetDiscountByID(ctx, mID, dID)
}
func (d *discount) UpdateDiscount(ctx context.Context,
	req dto.UpdateDiscountParams, discountID, merchantID string) (*dto.Discount, error) {
	dID, err := uuid.Parse(discountID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "discount_id must be valid uuid")
		d.logger.Error(ctx, "invalid discount id", zap.String("discount-id", discountID), zap.Error(err))
		return nil, err

	}
	mID, err := uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "merchant_id must be valid uuid")
		d.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", discountID), zap.Error(err))
		return nil, err

	}
	discount, err := d.discountpersistance.GetDiscountByID(ctx, mID, dID)
	if err != nil {
		return nil, err
	}
	if err := req.Validate(*discount); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input to update discount")
		d.logger.Error(ctx,
			"Invalid Input to update discount", zap.Error(err), zap.String("discount-id",
				discountID))
		return nil, err
	}
	priceid := AppendUniqueUUIDs(discount.PriceIDs, req.PriceIDs)
	req.PaymentMethodIDs = AppendUniqueUUIDs(discount.PaymentMethodIDs, req.PaymentMethodIDs)
	if req.PriceIDs != nil {
		if err := d.pricePersistance.CheckIfAllPricesAreValid(ctx,
			dto.CheckIfAllPricesAreValidParams{
				MerchantID: discount.MerchantID,
				PricesID:   priceid,
				CurrencyID: discount.CurrencyID,
			}); err != nil {
			return nil, err
		}
	}
	return d.discountpersistance.UpdateDiscount(ctx,
		dto.UpdateDiscountParams{
			Status:               req.Status,
			PriceIDs:             priceid,
			PaymentMethodIDs:     req.PaymentMethodIDs,
			MaxBudget:            req.MaxBudget,
			MaxRedemption:        req.MaxRedemption,
			MaxRedemptionPerUser: req.MaxRedemptionPerUser,
			EffectiveTo:          req.EffectiveTo,
			EffectiveFrom:        req.EffectiveFrom,
		}, dID)
}
func (d *discount) DiscountCodeExists(ctx context.Context, code string) (constant.StatusBool, error) {
	return d.discountpersistance.DiscountCodeExists(ctx, code)
}
func AppendUniqueUUIDs(destination, source []uuid.UUID) []uuid.UUID {
	destMap := make(map[uuid.UUID]bool)
	for _, v := range destination {
		destMap[v] = true
	}

	for _, v := range source {
		if !destMap[v] {
			destination = append(destination, v)
		}
	}

	return destination
}
