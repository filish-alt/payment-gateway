package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreateDiscount struct {
	MerchantDiscountID   uuid.UUID         `json:"merchant_discount_id"`
	ProductIds           []uuid.UUID       `json:"product_ids"`
	PriceIds             []uuid.UUID       `json:"price_ids"`
	PaymentMethodIds     []uuid.UUID       `json:"payment_method_ids"`
	MaxBudget            int64             `json:"max_budget"`
	MaxRedemption        int64             `json:"max_redemption"`
	MaxRedemptionPerUser int64             `json:"max_redemption_per_user"`
	EffectiveTo          time.Time         `json:"effective_to"`
	EffectiveFrom        time.Time         `json:"effective_from"`
	Duration             constant.Duration `json:"duration"`
	NumberOfCycles       int32             `json:"number_of_cycles"`
	PercentageOff        decimal.Decimal   `json:"percentage_off"`
	AmountOff            decimal.Decimal   `json:"amount_off"`
	CurrencyID           uuid.UUID         `json:"currency_id"`
}
type CreateMerchantDiscount struct {
	DiscountCode string    `json:"discount_code"`
	MerchantID   uuid.UUID `json:"merchant_id"`
}
type Discount struct {
	MerchantDiscountID   uuid.UUID         `json:"merchant_discount_id"`
	ProductIds           []uuid.UUID       `json:"product_ids"`
	PriceIds             []uuid.UUID       `json:"price_ids"`
	PaymentMethodIds     []uuid.UUID       `json:"payment_method_ids"`
	MaxBudget            int64             `json:"max_budget"`
	MaxRedemption        int64             `json:"max_redemption"`
	MaxRedemptionPerUser int64             `json:"max_redemption_per_user"`
	EffectiveTo          time.Time         `json:"effective_to"`
	EffectiveFrom        time.Time         `json:"effective_from"`
	Duration             constant.Duration `json:"duration"`
	NumberOfCycles       int64             `json:"number_of_cycles"`
	PercentageOff        decimal.Decimal   `json:"percentage_off"`
	AmountOff            decimal.Decimal   `json:"amount_off"`
	CurrencyID           uuid.UUID         `json:"currency_id"`
	Status               constant.Status   `json:"status"`
	CreatedAt            time.Time         `json:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at"`
}
type MerchantDiscount struct {
	ID           uuid.UUID       `json:"id"`
	DiscountCode string          `json:"discount_code"`
	MerchantID   uuid.UUID       `json:"merchant_id"`
	Status       constant.Status `json:"status"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type CreateDiscountnewParams struct {
	DiscountCode         string            `json:"discount_code,omitempty"`
	MerchantID           uuid.UUID         `json:"merchant_id,omitempty"`
	ProductIds           []uuid.UUID       `json:"product_ids,omitempty"`
	PriceIds             []uuid.UUID       `json:"price_ids,omitempty"`
	PaymentMethodIds     []uuid.UUID       `json:"payment_method_ids,omitempty"`
	MaxBudget            int64             `json:"max_budget,omitempty"`
	MaxRedemption        int64             `json:"max_redemption,omitempty"`
	MaxRedemptionPerUser int64             `json:"max_redemption_per_user,omitempty"`
	EffectiveTo          time.Time         `json:"effective_to,omitempty"`
	EffectiveFrom        time.Time         `json:"effective_from,omitempty"`
	Duration             constant.Duration `json:"duration,omitempty"`
	NumberOfCycles       int64             `json:"number_of_cycles,omitempty"`
	PercentageOff        decimal.Decimal   `json:"percentage_off,omitempty"`
	AmountOff            decimal.Decimal   `json:"amount_off,omitempty"`
	CurrencyID           uuid.UUID         `json:"currency_id,omitempty"`
}
type Discountnew struct {
	MerchantDiscount
	ProductIds           []uuid.UUID       `json:"product_ids"`
	PriceIds             []uuid.UUID       `json:"price_ids"`
	PaymentMethodIds     []uuid.UUID       `json:"payment_method_ids"`
	MaxBudget            int64             `json:"max_budget"`
	MaxRedemption        int64             `json:"max_redemption"`
	MaxRedemptionPerUser int64             `json:"max_redemption_per_user"`
	EffectiveTo          time.Time         `json:"effective_to"`
	EffectiveFrom        time.Time         `json:"effective_from"`
	Duration             constant.Duration `json:"duration"`
	NumberOfCycles       int64             `json:"number_of_cycles"`
	PercentageOff        decimal.Decimal   `json:"percentage_off"`
	AmountOff            decimal.Decimal   `json:"amount_off"`
	CurrencyID           uuid.UUID         `json:"currency_id"`
	Status               constant.Status   `json:"status"`
	CreatedAt            time.Time         `json:"created_at"`
	UpdatedAt            time.Time         `json:"updated_at"`
}
