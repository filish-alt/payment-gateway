package paymentcore

import (
	"context"

	"paymentgateway/internal/constant"
	"paymentgateway/internal/constant/errors"
	"paymentgateway/internal/constant/model/dto"
	"paymentgateway/internal/storage"

	"dev.azure.com/2f-capital/go-packages/logit.git"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
	"go.uber.org/zap"
)

// DiscountSvc is the concrete DiscountService implementation that reuses existing storage logic.
type DiscountSvc struct {
	logger   logit.Logger
	discount storage.Discount
	payments storage.PaymentIntent
}

func NewDiscountService(logger logit.Logger, discount storage.Discount, payments storage.PaymentIntent) *DiscountSvc {
	return &DiscountSvc{logger: logger, discount: discount, payments: payments}
}

func (s *DiscountSvc) Calculate(
	ctx context.Context, discountCode string, paymentMethodID uuid.UUID, pi dto.PaymentIntent,
) (decimal.Decimal, error) {
	if discountCode == "" {
		return s.handleAutomatic(ctx, paymentMethodID, pi)
	}

	discount, ok, err := s.discount.GetActivePaymentDiscount(ctx, dto.FetchActiveDiscountParams{
		DiscountCode:    discountCode,
		MerchantID:      pi.MerchantID,
		PaymentMethodID: paymentMethodID,
	})
	if err != nil {
		return decimal.Zero, err
	} 

	if !ok {
		err := errors.ErrInvalidUserInput.New("The discount is not currently active")
		s.logger.Error(ctx, "The discount is not currently active",
			zap.Error(err), zap.String("discount_code", discountCode))

		return decimal.Zero, err
	}

	exist, err := s.payments.CheckWebDiscountUsage(ctx, dto.CheckWebDiscountUsageParams{
		ID:         pi.ID,
		DiscountID: discount.ID,
		CustomerID: pi.Customer.ID,
	})
	if err != nil || !exist {
		return decimal.Zero, err
	}

	// Persist discount usage on the payment intent
	if _, err := s.payments.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:         pi.ID,
		DiscountID: discount.ID,
	}); err != nil {
		return decimal.Zero, err
	}

	if discount.DiscountType == constant.AmountTypePercentage {
		return pi.Amount.Mul(discount.Amount.Div(decimal.NewFromInt(100))), nil
	}

	return discount.Amount, nil
}

func (s *DiscountSvc) AutoValidate(ctx context.Context, pi dto.PaymentIntent) (*dto.DiscountApplicationDetail, error) {
	autoDiscount, eligible, err := s.discount.GetActiveAutomaticOneTimeDiscount(
		ctx, dto.FetchActiveDiscountParams{MerchantID: pi.MerchantID},
	)
	if err != nil {
		return nil, err
	}

	if !eligible {
		return &dto.DiscountApplicationDetail{
			Applied: constant.StatusBoolNO,
			Message: "Discount cannot be applied. It may be expired or has reached its usage limit.",
		}, nil
	}

	// If the discount has a payment method restriction, intersect with allowed list on intent
	if len(pi.PaymentMethodList) > 0 && len(autoDiscount.PaymentMethodIDs) > 0 {
		validPaymentMethodIDs := make([]uuid.UUID, 0)

		for _, pm := range autoDiscount.PaymentMethodIDs {
			if containsUUID(pm, pi.PaymentMethodList) {
				validPaymentMethodIDs = append(validPaymentMethodIDs, pm)
			}
		}

		if len(validPaymentMethodIDs) == 0 {
			return &dto.DiscountApplicationDetail{
				Applied: constant.StatusBoolNO,
				Message: "This discount is not valid for the selected payment method.",
			}, nil
		}

		autoDiscount.PaymentMethodIDs = validPaymentMethodIDs
	}

	discountValue := autoDiscount.Amount
	if autoDiscount.DiscountType == constant.AmountTypePercentage {
		discountValue = pi.Amount.Mul(autoDiscount.Amount.Div(decimal.NewFromInt(100)))
	}

	return &dto.DiscountApplicationDetail{
		Applied:          constant.StatusBoolYes,
		Message:          "Discount applied successfully",
		Discount:         *autoDiscount,
		OldAmount:        pi.Amount,
		DiscountedAmount: pi.Amount.Sub(discountValue),
	}, nil
}

func (s *DiscountSvc) handleAutomatic(
	ctx context.Context, paymentMethodID uuid.UUID, pi dto.PaymentIntent,
) (decimal.Decimal, error) {
	autoDiscount, ok, err := s.discount.GetActiveAutomaticOneTimeDiscount(ctx, dto.FetchActiveDiscountParams{
		MerchantID:      pi.MerchantID,
		PaymentMethodID: paymentMethodID,
	})
	if err != nil {
		return decimal.Zero, err
	}

	if !ok {
		return decimal.Zero, nil
	}

	exist, err := s.payments.CheckWebDiscountUsage(ctx, dto.CheckWebDiscountUsageParams{
		ID:         pi.ID,
		DiscountID: autoDiscount.ID,
		CustomerID: pi.Customer.ID,
	})
	if err != nil {
		return decimal.Zero, err
	}

	if !exist {
		return decimal.Zero, nil
	}

	if _, err := s.payments.UpdatePaymentIntent(ctx, dto.CreatePaymentIntent{
		ID:         pi.ID,
		DiscountID: autoDiscount.ID,
	}); err != nil {
		return decimal.Zero, err
	}

	if autoDiscount.DiscountType == constant.AmountTypePercentage {
		return pi.Amount.Mul(autoDiscount.Amount.Div(decimal.NewFromInt(100))), nil
	}

	return autoDiscount.Amount, nil
}

func containsUUID(x uuid.UUID, list []uuid.UUID) bool {
	for _, id := range list {
		if id == x {
			return true
		}
	}

	return false
}
