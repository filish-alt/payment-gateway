package discount

import (
	"context"
	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/constant/model/response"
	"paymentgateway/internal/module"
	"paymentgateway/internal/storage"
	"paymentgateway/platform/utils"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"dev.azure.com/2f-capital/go-packages/pagewave.git"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

type discount struct {
	discountPersistence      storage.Discount
	pricePersistence         storage.Price
	subscriptionPersistence  storage.UserSubscription
	logger                   logit.Logger
	paymentIntentPersistence storage.PaymentIntent
}

func INIT(persistence storage.Discount,
	pricePersistence storage.Price,
	subscriptionPersistence storage.UserSubscription,
	paymentIntentPersistence storage.PaymentIntent,
	logger logit.Logger) module.Discount {
	return &discount{
		discountPersistence:      persistence,
		logger:                   logger,
		pricePersistence:         pricePersistence,
		subscriptionPersistence:  subscriptionPersistence,
		paymentIntentPersistence: paymentIntentPersistence,
	}
}

func (d *discount) CreateDiscounts(ctx context.Context, req dto.CreateDiscountParams) (*dto.Discount, error) {
	mID, ok := ctx.Value("x-tenant").(string)
	if !ok {
		err := errors.ErrInvalidUserInput.New("merchant id not found")
		d.logger.Error(ctx, "merchant id not found", zap.Error(err))
		return nil, err
	}
	merchantID, err := uuid.Parse(mID)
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
	priceIDs := []uuid.UUID{}
	for _, p := range req.PriceAmount {
		priceIDs = append(priceIDs, p.PriceID)
	}
	if len(priceIDs) != 0 {
		if err := d.pricePersistence.CheckIfAllPricesAreValid(ctx,
			dto.CheckIfAllPricesAreValidParams{
				MerchantID: merchantID,
				PricesID:   priceIDs,
				CurrencyID: req.CurrencyID,
			}); err != nil {
			return nil, err
		}
	}
	return d.discountPersistence.CreateDiscounts(ctx, req, merchantID)
}

func (d *discount) GetDiscountListByCodes(ctx context.Context, param pagewave.PgnFltQueryParams,
	discountCode string) ([]dto.Discount, *response.MetaData, error) {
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
				string(constant.AmountTypeFlat),
				string(constant.AmountTypePercentage)},
			DBName: "d.discount_type",
		},
		{
			Name:   "currency_id",
			Type:   pagewave.String,
			DBName: "d.currency_id",
		},
		{
			Name:   "merchant_id",
			Type:   pagewave.String,
			DBName: "md.merchant_id",
		},
		{
			Name:   "discount_id",
			Type:   pagewave.String,
			DBName: "pd.discount_id",
		},
		{
			Name:   "price_id",
			Type:   pagewave.String,
			DBName: "pd.price_id",
		},
		{
			Name:   "amount",
			Type:   pagewave.Number,
			DBName: "pd.amount",
		},
		{
			Name:   "created_at",
			Type:   pagewave.Date,
			DBName: "pd.created_at",
		},
		{
			Name:   "updated_at",
			Type:   pagewave.Date,
			DBName: "pd.updated_at",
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
	return d.discountPersistence.GetDiscountListByCodes(ctx, filter, discountCode)
}

func (d *discount) GetDiscountCodesList(
	ctx context.Context,
	param pagewave.PgnFltQueryParams) ([]dto.MerchantDiscount, *response.MetaData, error) {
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
		{
			Name:   "merchant_id",
			Type:   pagewave.String,
			DBName: "md.merchant_id",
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
	return d.discountPersistence.GetDiscountCodesList(ctx, filter)
}

func (d *discount) ValidateDiscount(ctx context.Context, req dto.ValidateDiscount) (
	*dto.DiscountApplicationDetail, error) {
	if err := validation.Validate(req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		d.logger.Error(ctx,
			"Invalid Input", zap.Error(err), zap.String("subscription-id",
				req.ID.String()), zap.String("discount-code", req.DiscountCode))
		return nil, err
	}
	userSubscription, err := d.subscriptionPersistence.GetUserSubscriptionByID(ctx, dto.GetUserSubscriptionByIDParams{
		ID: req.ID,
	})
	if err != nil {
		return nil, err
	}
	discount, ok, err := d.discountPersistence.GetActiveSubscriptionDiscount(ctx, dto.FetchActiveDiscountParams{
		DiscountCode: req.DiscountCode,
		MerchantID:   userSubscription.Customer.MerchantID,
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
	eligible, err := d.subscriptionPersistence.CheckDiscountUsage(ctx, dto.CheckDiscountUsageParams{
		DiscountID: discount.ID,
		CustomerID: userSubscription.Customer.ID,
		PriceID:    userSubscription.Price.ID,
	})
	if err != nil {
		return nil, err
	}
	if !eligible {
		return &dto.DiscountApplicationDetail{
			Applied: false,
			Message: "Discount cannot be applied. It may be expired or has reached its usage limit.",
		}, nil
	}
	// Check if discount is valid for the current payment method
	if len(userSubscription.PaymentMethodList) > 0 && len(discount.PaymentMethodIDs) > 0 {
		validPaymentMethodIDs := make([]uuid.UUID, 0)
		for _, pm := range discount.PaymentMethodIDs {
			if utils.Contains(pm, userSubscription.PaymentMethodList) {
				validPaymentMethodIDs = append(validPaymentMethodIDs, pm)
			}
		}
		if len(validPaymentMethodIDs) == 0 {
			return &dto.DiscountApplicationDetail{
				Applied: false,
				Message: "This discount is not valid for the selected payment method.",
			}, nil
		}
		discount.PaymentMethodIDs = validPaymentMethodIDs
	}
	// Calculate discount value
	discountvalue := discount.PlanDiscount.Amount
	if discount.DiscountType == constant.AmountTypePercentage {
		discountvalue = userSubscription.Price.Amount.Mul(
			discount.PlanDiscount.Amount.Div(decimal.NewFromInt(100)))
	}
	return &dto.DiscountApplicationDetail{
		Applied:   true,
		Message:   "Discount applied successfully",
		Discount:  *discount,
		OldAmount: userSubscription.Price.Amount,
		DiscountedAmount: userSubscription.Price.
			Amount.Sub(discountvalue),
	}, nil
}

func (d *discount) ValidateWebDiscount(ctx context.Context, req dto.ValidateDiscount) (
	*dto.DiscountApplicationDetail, error) {
	if err := validation.Validate(req); err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "invalid input")
		d.logger.Error(ctx,
			"Invalid Input", zap.Error(err), zap.String("subscription-id",
				req.ID.String()), zap.String("discount-code", req.DiscountCode))
		return nil, err
	}
	pi, err := d.paymentIntentPersistence.GetPaymentIntentDetail(ctx, req.ID, uuid.Nil)
	if err != nil {
		return nil, err
	}
	discount, ok, err := d.discountPersistence.GetActivePaymentDiscount(ctx, dto.FetchActiveDiscountParams{
		DiscountCode: req.DiscountCode,
		MerchantID:   pi.MerchantID,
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
	eligible, err := d.paymentIntentPersistence.CheckWebDiscountUsage(ctx, dto.CheckWebDiscountUsageParams{
		ID:         req.ID,
		DiscountID: discount.ID,
		CustomerID: pi.Customer.ID,
	})
	if err != nil {
		return nil, err
	}
	if !eligible {
		return &dto.DiscountApplicationDetail{
			Applied: false,
			Message: "Discount cannot be applied. It may be expired or has reached its usage limit.",
		}, nil
	}
	// Check if discount is valid for the current payment method
	if len(pi.PaymentMethodList) > 0 && len(discount.PaymentMethodIDs) > 0 {
		validPaymentMethodIDs := make([]uuid.UUID, 0)
		for _, pm := range discount.PaymentMethodIDs {
			if utils.Contains(pm, pi.PaymentMethodList) {
				validPaymentMethodIDs = append(validPaymentMethodIDs, pm)
			}
		}
		if len(validPaymentMethodIDs) == 0 {
			return &dto.DiscountApplicationDetail{
				Applied: false,
				Message: "This discount is not valid for the selected payment method.",
			}, nil
		}
		discount.PaymentMethodIDs = validPaymentMethodIDs
	}
	// Calculate discount value
	discountValue := discount.Amount
	if discount.DiscountType == constant.AmountTypePercentage {
		discountValue = pi.Amount.Mul(discount.Amount.Div(decimal.NewFromInt(100)))
	}
	return &dto.DiscountApplicationDetail{
		Applied:   true,
		Message:   "Discount applied successfully",
		Discount:  *discount,
		OldAmount: pi.Amount,
		DiscountedAmount: pi.
			Amount.Sub(discountValue),
	}, nil
}

func (d *discount) GetDiscountByID(ctx context.Context, discountID, merchantID string) (*dto.DiscountList, error) {
	dID, err := uuid.Parse(discountID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "discount_id must be valid uuid")
		d.logger.Error(ctx, "invalid discount id", zap.String("discount-id", merchantID), zap.Error(err))
		return nil, err
	}
	var mID uuid.UUID
	mID, err = uuid.Parse(merchantID)
	if err != nil {
		err = errors.ErrInvalidUserInput.Wrap(err, "merchant_id must be valid uuid")
		d.logger.Error(ctx, "invalid merchant id", zap.String("merchant-id", merchantID), zap.Error(err))
		return nil, err
	}
	discount, err := d.discountPersistence.GetDiscountByID(ctx, mID, dID)
	if err != nil {
		return nil, err
	}
	planDiscount, err := d.discountPersistence.GetPerPlanDiscountByDiscountID(ctx, dID)
	if err != nil {
		return nil, err
	}
	return &dto.DiscountList{
		Discount:     *discount,
		PlanDiscount: planDiscount,
	}, nil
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
	discount, err := d.discountPersistence.GetDiscountByID(ctx, mID, dID)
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
	if req.Status == constant.StatusActive {
		return d.discountPersistence.UpdateDiscountStatus(ctx, dID)
	}
	req.PaymentMethodIDs = AppendUniqueUUIDs(discount.PaymentMethodIDs, req.PaymentMethodIDs)
	return d.discountPersistence.UpdateDiscount(ctx,
		dto.UpdateDiscountParams{
			Status:               req.Status,
			PaymentMethodIDs:     req.PaymentMethodIDs,
			MaxBudget:            req.MaxBudget,
			MaxRedemption:        req.MaxRedemption,
			MaxRedemptionPerUser: req.MaxRedemptionPerUser,
			EffectiveTo:          req.EffectiveTo,
			EffectiveFrom:        req.EffectiveFrom,
		}, dID)
}

func (d *discount) DiscountCodeExists(ctx context.Context, code string) (*dto.ValidateDiscountCodeResponse, error) {
	var merchantID uuid.UUID
	if domain, ok := ctx.Value("x-domain").(string); ok {
		switch domain {
		case string(constant.Merchant):
			mID, ok := ctx.Value("x-tenant").(string)
			if !ok {
				err := errors.ErrInvalidUserInput.New("invalid merchant id")
				d.logger.Error(ctx, "invalid merchant id", zap.Error(err))
				return nil, err
			}
			ID, err := uuid.Parse(mID)
			if err != nil {
				err := errors.ErrInvalidUserInput.Wrap(err, "invalid merchant id")
				d.logger.Error(ctx, "invalid merchant id",
					zap.String("merchant-id", mID), zap.Error(err))
				return nil, err
			}
			merchantID = ID
		case string(constant.User):
			m, ok := ctx.Value("x-merchant").(dto.Merchant)
			if !ok {
				err := errors.ErrInvalidUserInput.New("invalid merchant")
				d.logger.Error(ctx, "invalid merchant",
					zap.Any("merchant", m), zap.Error(err))
				return nil, err
			}
			merchantID = m.ID
		}
	}

	existsYESorNO, err := d.discountPersistence.DiscountCodeExists(ctx, code, merchantID)
	return &dto.ValidateDiscountCodeResponse{
		Exists: existsYESorNO,
	}, err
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
