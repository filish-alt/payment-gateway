package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/go-ozzo/ozzo-validation/v4/is"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type MerchantDiscount struct {
	ID           uuid.UUID       `json:"id"`
	DiscountCode string          `json:"discount_code"`
	MerchantID   uuid.UUID       `json:"merchant_id"`
	Status       constant.Status `json:"status"`
	CreatedAt    time.Time       `json:"created_at"`
	UpdatedAt    time.Time       `json:"updated_at"`
}

type CreateDiscountParams struct {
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
type Discount struct {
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

//	func (c CreateDiscountParams) Validate() error {
//		return validation.ValidateStruct(&c,
//			validation.Field(&c.EffectiveTo, validation.Required.Error("effective_to is required")),
//			validation.Field(&c.EffectiveFrom, validation.Required.Error("effective_from is required")),
//			validation.Field(&c.Duration, validation.Required.Error("duration is required")),
//			validation.Field(&c.CurrencyID, validation.Required.Error("currency_id is required"),
//				is.UUID.Error("currency_id should be a valid UUID")),
//		)
//	}
func (c CreateDiscountParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.MerchantID, validation.Required.Error("merchant_id is required"),
			is.UUID.Error("merchant_id should be a valid UUID")),
		validation.Field(&c.EffectiveTo, validation.Required.Error("effective_to is required")),
		validation.Field(&c.EffectiveFrom, validation.Required.Error("effective_from is required")),
		validation.Field(&c.Duration, validation.Required.Error("duration is required")),
		validation.Field(&c.MaxBudget, validation.When(c.MaxRedemption != 0, validation.Empty)),
		validation.Field(&c.PercentageOff, validation.When(c.AmountOff != decimal.NewFromInt(0),
			validation.By(func(valu interface{}) error {
				value := c.PercentageOff
				if Ok := value.IsZero(); Ok {
					return nil
				} else {
					return fmt.Errorf("percentage_off should be zer0")
				}
			})),
			validation.When(c.AmountOff == decimal.NewFromInt(0),
				validation.Required.Error("percentage_off is required"))),
		validation.Field(&c.CurrencyID, validation.When(c.AmountOff != decimal.NewFromInt(0),
			validation.Required.Error("currency_id is required"),
			is.UUID.Error("currency_id should be a valid UUID")),
			validation.When(c.AmountOff == decimal.NewFromInt(0), validation.Empty)),
		validation.Field(&c.NumberOfCycles, validation.When(c.Duration == "repeating",
			validation.Required.Error("number_of_cycles is required")),
			validation.When(c.Duration != "repeating", validation.Empty)),
	)
}
