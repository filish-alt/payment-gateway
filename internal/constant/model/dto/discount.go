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
	// unique identifier for the merchant discount
	ID uuid.UUID `json:"id"`
	// Didcount code to be viewed by the end user
	DiscountCode string `json:"discount_code"`
	// merchant id who creates the discount
	MerchantID uuid.UUID `json:"merchant_id"`
	// sttus of the discount code can be
	// * PENDING
	// * SUCCEEDED
	// * PASSDUE
	// * FAILED
	// * EXPIRED
	// * CANCELLING
	Status constant.Status `json:"status,omitempty"`
	// Timestamp when the subscription was created.
	CreatedAt time.Time `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
	// Timestamp when the subscription was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty" example:"2023-09-12T10:15:00Z" format:"date-time"`
}

type CreateDiscountParams struct {
	// Didcount code to be viewed by the end user
	DiscountCode string `json:"discount_code,omitempty"`
	// merchant id who creates the discount
	MerchantID uuid.UUID `json:"merchant_id,omitempty"`
	// subscription plans selected to apply the discount
	PriceIds []uuid.UUID `json:"price_ids,omitempty"`
	// payment methods selected to apply the discount eg. CBE,TELEBIRR
	PaymentMethodIds []uuid.UUID `json:"payment_method_ids,omitempty"`
	// maximum budget to apply to the discount
	MaxBudget int64 `json:"max_budget,omitempty"`
	// maximum number of customers to reedem the discount
	MaxRedemption int64 `json:"max_redemption,omitempty"`
	// maximum number of times a single user can reedem the discount
	MaxRedemptionPerUser int64 `json:"max_redemption_per_user,omitempty"`
	// the time the discount ends to be applied
	EffectiveTo time.Time `json:"effective_to,omitempty"`
	// the time the discount starts to be applied
	EffectiveFrom time.Time `json:"effective_from,omitempty"`
	// for how long does the customer use the discount after reedem
	Duration constant.Duration `json:"duration,omitempty"`
	// if duration is repeating, the number of cycles to use the discount
	// * forever
	// * once
	// * repeating
	NumberOfCycles int64 `json:"number_of_cycles,omitempty"`
	// discount amount in percent
	PercentageOff decimal.Decimal `json:"percentage_off,omitempty"`
	// flat discount amount
	AmountOff decimal.Decimal `json:"amount_off,omitempty"`
	// currency for flat discount amount
	CurrencyID uuid.UUID `json:"currency_id,omitempty"`
}
type Discount struct {
	// Merchant Discount referred above
	MerchantDiscount
	// unique identifier for the Discount
	ID uuid.UUID `json:"id"`
	// subscription plans selected to apply the discount
	PriceIds []uuid.UUID `json:"price_ids,omitempty"`
	// payment methods selected to apply the discount eg. CBE,TELEBIRR

	PaymentMethodIds []uuid.UUID `json:"payment_method_ids,omitempty"`
	// maximum budget to apply to the discount

	MaxBudget int64 `json:"max_budget,omitempty"`
	// maximum number of customers to reedem the discount
	MaxRedemption int64 `json:"max_redemption,omitempty"`
	// maximum number of times a single user can reedem the discount
	MaxRedemptionPerUser int64 `json:"max_redemption_per_user,omitempty"`
	// the time the discount ends to be applied

	EffectiveTo time.Time `json:"effective_to,omitempty"`
	// the time the discount starts to be applied

	EffectiveFrom time.Time `json:"effective_from,omitempty"`
	// for how long does the customer use the discount after reedem

	Duration constant.Duration `json:"duration,omitempty"`
	// if duration is repeating, the number of cycles to use the discount
	// * forever
	// * once
	// * repeating
	NumberOfCycles int64 `json:"number_of_cycles,omitempty"`
	// discount amount in percent

	PercentageOff decimal.Decimal `json:"percentage_off,omitempty"`
	// flat discount amount

	AmountOff decimal.Decimal `json:"amount_off,omitempty"`
	// currency for flat discount amount

	CurrencyID uuid.UUID `json:"currency_id,omitempty"`
	// sttus of the discount code can be
	// * PENDING
	// * SUCCEEDED
	// * PASSDUE
	// * FAILED
	// * EXPIRED
	// * CANCELLING
	Status constant.Status `json:"status,omitempty"`
	// Timestamp when the subscription was created.
	CreatedAt time.Time `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
	// Timestamp when the subscription was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty" example:"2023-09-12T10:15:00Z" format:"date-time"`
}

func (c CreateDiscountParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.MerchantID, validation.Required.Error("merchant_id is required"),
			is.UUID.Error("merchant_id should be a valid UUID")),
		validation.Field(&c.EffectiveTo, validation.Required.Error("effective_to is required")),
		validation.Field(&c.EffectiveFrom, validation.Required.Error("effective_from is required")),
		validation.Field(&c.AmountOff, validation.By(func(val interface{}) error {
			amountOff := c.AmountOff
			if amountOff.IsNegative() {
				return fmt.Errorf("amount_off should be non-negative")
			}
			return nil
		})),
		validation.Field(&c.Duration, validation.Required.Error("duration is required"),
			validation.In(constant.DurationEnumRepeating, constant.DurationEnumOnce, constant.DurationEnumForever)),
		validation.Field(&c.MaxBudget, validation.By(func(val interface{}) error {
			if c.MaxRedemption != 0 && c.MaxBudget != 0 {
				return fmt.Errorf("max-budget should be empty")
			}
			return nil
		}), validation.Min(0)),
		validation.Field(&c.PercentageOff, validation.By(func(val interface{}) error {
			amountOff := c.AmountOff
			percentageOff := c.PercentageOff
			if !amountOff.IsZero() && !percentageOff.IsZero() {
				return fmt.Errorf("percentage_off should be zero when amount_off is not zero")
			}
			if amountOff.IsZero() && percentageOff.IsNegative() {
				return fmt.Errorf("percentage_off should be non-negative when amount_off is zero")
			}
			return nil
		})),
		validation.Field(&c.CurrencyID,
			validation.Required.Error("currency_id is required"),
			is.UUID.Error("currency_id should be a valid UUID")),
		validation.Field(&c.NumberOfCycles, validation.When(c.Duration == "repeating",
			validation.Required.Error("number_of_cycles is required")),
			validation.When(c.Duration != "repeating",
				validation.Empty.Error("number of cycles should be 0")), validation.Min(0)),
	)
}
