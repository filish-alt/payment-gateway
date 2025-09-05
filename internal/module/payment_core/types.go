package paymentcore

import (
	"context"

	"paymentgateway/internal/constant/model/dto"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// DiscountService centralizes discount operations.
type DiscountService interface {
	Calculate(
		ctx context.Context,
		discountCode string,
		paymentMethodID uuid.UUID,
		intent dto.PaymentIntent,
	) (decimal.Decimal, error)
	AutoValidate(
		ctx context.Context,
		intent dto.PaymentIntent,
	) (*dto.DiscountApplicationDetail, error)
}
