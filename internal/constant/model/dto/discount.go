package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type CreatePlanDiscount struct {
	DiscountID uuid.UUID
	PlanAmount []PriceAmount
}
type PriceAmount struct {
	PriceID uuid.UUID       `json:"price_id"`
	Amount  decimal.Decimal `json:"amount"`
}
type PlanDiscount struct {
	ID         uuid.UUID
	DiscountID uuid.UUID
	PriceID    uuid.UUID
	Amount     decimal.Decimal
	CreatedAt  time.Time
	UpdatedAt  time.Time
}
type MerchantDiscount struct {
	// ID is unique identifier for the merchant discount
	ID          uuid.UUID           `json:"id"`
	IsAutomatic constant.StatusBool `json:"is_automatic"`
	// Didcount code to be viewed by the end user
	Code string `json:"code"`
	// merchant_id refers merchant owns the discount
	MerchantID uuid.UUID `json:"merchant_id"`
	// status refers discount status, canbe
	// * PENDING
	// * SUCCEEDED
	// * PASSDUE
	// * FAILED
	// * EXPIRED
	// * CANCELLING
	Status constant.Status `json:"status,omitempty"`
	// Created_at is Timestamp when the subscription was created.
	CreatedAt time.Time `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
	//Updated_at is Timestamp when the subscription was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty" example:"2023-09-12T10:15:00Z" format:"date-time"`
}
type FetchActiveDiscountParams struct {
	// Code is the discount code visible to end users
	DiscountCode string `json:"discount_code,omitempty"`
	// MerchantID is unique identifier for merchant
	MerchantID uuid.UUID `json:"merchant_id,omitempty"`
	// PriceID is unique identifier for prices
	PriceID uuid.UUID `json:"price_id,omitempty"`
	// PaymentMethodID is unique identifier for paymentMethod
	PaymentMethodID uuid.UUID `json:"payment_method_id,omitempty"`
}
type ValidateDiscount struct {
	// PaymentType is either RECURRING OR ONETIME
	PaymentType constant.PaymentType `json:"payment_type,omitempty"`
	// Code is the discount code visible to end users
	DiscountCode string `json:"discount_code"`
	// ID is unique identifier for user subscription
	ID uuid.UUID `json:"id"`
}

type ValidateDiscountCodeResponse struct {
	// Exists is value with "YES" or "NO"
	Exists constant.StatusBool `json:"exists,omitempty"`
}

func (v ValidateDiscount) Validate() error {
	return validation.ValidateStruct(&v,
		validation.Field(&v.DiscountCode, validation.Required.Error("discount code is required")),
		validation.Field(&v.PaymentType, validation.Required.Error("payment_type is required"),
			validation.In(constant.PaymentTypeRecurring,
				constant.PaymentTypeOneTime).Error("PaymentType should be either ONETIME or RECURRING")),
		validation.Field(&v.ID, validation.By(func(value interface{}) error {
			id, ok := value.(uuid.UUID)
			if !ok {
				return fmt.Errorf("id should be UUID type")
			}
			if id == uuid.Nil {
				return fmt.Errorf("id is required")
			}
			return nil
		})),
	)
}

type CreateDiscountParams struct {
	// IsAutomatic indicates whether the discount is an automatic (non-code) discount.
	IsAutomatic string `json:"is_automatic,omitempty"`
	// DiscountCode code to be viewed by the end user
	DiscountCode string `json:"discount_code,omitempty"`
	//PaymentMethodIDs refer payment methods selected to apply the discount eg. CBE,TELEBIRR
	PaymentMethodIDs []uuid.UUID `json:"payment_method_ids,omitempty"` //nolint:tagliatelle
	//MaxBudget refers maximum_budget to apply to the discount
	MaxBudget int64 `json:"max_budget,omitempty"`
	// MaxRedemption refers maximum number of customers to reedem the discount
	MaxRedemption int64 `json:"max_redemption,omitempty"`
	// MaxRedemptionPerUser refers maximum number of times a single user can reedem the discount
	MaxRedemptionPerUser int64 `json:"max_redemption_per_user,omitempty"`
	// EffectiveTo is the time the discount ends to be applied
	EffectiveTo time.Time `json:"effective_to,omitempty"`
	// EffectiveFrom is the time the discount starts to be applied
	EffectiveFrom time.Time `json:"effective_from,omitempty"`
	// Duration refers for how long does the customer use the discount after reedem
	// * forever
	// * once
	// * repeating
	Duration constant.Duration `json:"duration,omitempty"`
	// NumberOfCycles if duration is repeating, the number of cycles to use the discount
	NumberOfCycles int64 `json:"number_of_cycles,omitempty"`
	// DiscountType refers type of the discount
	// * PERCENT
	// * FLAT
	DiscountType constant.AmountType `json:"discount_type,omitempty"`
	// PaymentType is either RECURRING OR ONETIME
	PaymentType constant.PaymentType `json:"payment_type,omitempty"`
	// Amount is discount amount
	Amount decimal.Decimal `json:"amount,omitempty"`
	// CurrencyID is currency of discount
	CurrencyID  uuid.UUID     `json:"currency_id,omitempty"`
	PriceAmount []PriceAmount `json:"price_amount,omitempty"`
}
type Discount struct {
	// MerchantDiscount refers merchant discount detail information
	MerchantDiscount
	// ID is unique identifier for the Discount
	ID uuid.UUID `json:"id"`
	//PaymentMethodIDs refer payment methods selected to apply the discount eg. CBE,TELEBIRR
	PaymentMethodIDs []uuid.UUID `json:"payment_method_ids,omitempty"` //nolint:tagliatelle
	//MaxBudget refers maximum_budget to apply to the discount
	MaxBudget int64 `json:"max_budget,omitempty"`
	// MaxRedemption refers maximum number of customers to reedem the discount
	MaxRedemption int64 `json:"max_redemption,omitempty"`
	// MaxRedemptionPerUser refers maximum number of times a single user can reedem the discount
	MaxRedemptionPerUser int64 `json:"max_redemption_per_user,omitempty"`
	// EffectiveTo is the time the discount ends to be applied
	EffectiveTo time.Time `json:"effective_to,omitempty"`
	// EffectiveFrom is the time the discount starts to be applied
	EffectiveFrom time.Time `json:"effective_from,omitempty"`
	// Duration refers for how long does the customer use the discount after reedem
	// * forever
	// * once
	// * repeating
	Duration constant.Duration `json:"duration,omitempty"`
	// NumberOfCycles if duration is repeating, the number of cycles to use the discount
	NumberOfCycles int64 `json:"number_of_cycles,omitempty"`
	// DiscountType refers type of the discount
	// * PERCENT
	// * FLAT
	DiscountType constant.AmountType `json:"discount_type,omitempty"`
	// Amount is discount amount
	Amount decimal.Decimal `json:"amount,omitempty"`
	// PaymentType is either RECURRING OR ONETIME
	PaymentType constant.PaymentType `json:"payment_type,omitempty"`
	// CurrencyID is currency of discount
	CurrencyID uuid.UUID `json:"currency_id,omitempty"`
	// status of the discount code can be
	// * PENDING
	// * SUCCEEDED
	// * PASSDUE
	// * FAILED
	// * EXPIRED
	// * CANCELLING
	Status constant.Status `json:"status,omitempty"`
	// CreatedAt is Timestamp when the subscription was created.
	CreatedAt time.Time `json:"created_at,omitempty"              example:"2023-09-11T14:30:00Z" format:"date-time"`
	// UpdatedAt is Timestamp when the subscription was last updated.
	UpdatedAt    time.Time    `json:"updated_at,omitempty" example:"2023-09-12T10:15:00Z" format:"date-time"`
	PlanDiscount PlanDiscount `json:"plan_discount,omitempty"`
}
type DiscountList struct {
	Discount     Discount       `json:"discount,omitempty"`
	PlanDiscount []PlanDiscount `json:"plan_discount,omitempty"`
}
type DiscountedSubscriptionDetail struct {
	// Discount is Discount Detail information
	Discount
	// OldAmount is Amount before Discount applied
	OldAmount decimal.Decimal `json:"old_amount,omitempty"`
	// DiscountedAmount is Amount after Discount applied
	DiscountedAmount decimal.Decimal `json:"discounted_amount,omitempty"`
}

func (c CreateDiscountParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.IsAutomatic,
			// Ensure only 'YES' or 'NO' are valid values
			validation.Required.Error("is_automatic is required"),
			validation.In("YES", "NO").Error("is_automatic must be either 'YES' or 'NO'"),

			// Conditional logic
			validation.When(c.DiscountCode != "",
				validation.In("NO").Error("you cannot set both a discount code and automatic discount"),
			),
			validation.When(c.DiscountCode == "",
				validation.In("YES").Error("automatic discount must be 'YES' if no discount code is provided"),
			),
		),
		validation.Field(&c.DiscountCode,
			validation.When(c.IsAutomatic == "YES",
				validation.Empty.Error("you cannot set both a discount code and automatic discount"),
			),
			validation.When(c.IsAutomatic == "NO",
				validation.Required.Error("discount_code is required"),
			),
		),
		validation.Field(&c.EffectiveTo,
			validation.By(func(value interface{}) error {
				time, ok := value.(time.Time)
				if !ok {
					return fmt.Errorf("effective_to could be time type")
				}
				fmt.Printf("Effective_to: %v\n", time)
				if time.IsZero() {
					return fmt.Errorf("effective_to is required")
				}
				return nil
			},
			)),
		validation.Field(&c.PaymentType, validation.Required.Error("PaymentType is required"),
			validation.In(constant.PaymentTypeRecurring,
				constant.PaymentTypeOneTime).Error("PaymentType should be either ONETIME or RECURRING")),
		validation.Field(&c.EffectiveFrom,
			validation.By(func(value interface{}) error {
				time, ok := value.(time.Time)
				if !ok {
					return fmt.Errorf("effective_from could be Time type")
				}
				if time.IsZero() {
					return fmt.Errorf("effective_from is required")
				}
				return nil
			},
			)),
		validation.Field(&c.DiscountType, validation.Required.Error("discount_type is required"),
			validation.In(constant.AmountTypePercentage,
				constant.AmountTypeFlat).Error(
				"invalid discount_type value must either FLAT,PERCENT")),
		validation.Field(&c.Duration, validation.Required.Error("duration is required"),
			validation.In(constant.DurationEnumRepeating, constant.DurationEnumOnce,
				constant.DurationEnumForever).Error(
				"invalid duration value")),
		validation.Field(&c.MaxBudget,
			validation.When(c.MaxRedemption != 0,
				validation.Empty.Error(
					"you should not set values for both maxbudget and maxredemption"),
			),
			validation.When(c.MaxRedemption == 0,
				validation.Required.Error(
					"either maxbudget or maxredemption must be specified"),
			),
		),
		validation.Field(&c.CurrencyID,
			validation.By(func(value interface{}) error {
				currencyID, ok := value.(uuid.UUID)
				if !ok {
					return fmt.Errorf("currencyID could be UUID type")
				}
				if currencyID == uuid.Nil {
					return fmt.Errorf("currencyID is required")
				}
				return nil
			})),
		validation.Field(&c.NumberOfCycles,
			validation.When(
				c.Duration == constant.DurationEnumRepeating,
				validation.Required.Error("number_of_cycles is required"),
			),
			validation.When(c.Duration == constant.DurationEnumForever ||
				c.Duration == constant.DurationEnumOnce,
				validation.Empty.Error("number of cycles should be 0"),
			),
		),
		validation.Field(&c.MaxRedemptionPerUser, validation.Required.Error("max_redemption_per_user is required"),
			validation.By(func(value interface{}) error {
				maxRedemptionPerUser, ok := value.(int64)
				if !ok {
					return fmt.Errorf("max_redemption_per_user could be int64 type")
				}
				if maxRedemptionPerUser <= 0 {
					return fmt.Errorf("max_redemption_per_user should be greater than 0")
				}
				return nil
			})))
}

type UpdateDiscountParams struct {
	// Status is the status of the discount
	Status constant.Status `json:"status,omitempty"`
	// priceIDs is a list of subscription plans able to apply the discount
	// payment Methods is a list of payment methods able to apply the discount
	PaymentMethodIDs []uuid.UUID `json:"payment_method_ids,omitempty"` //nolint:tagliatelle
	MaxBudget        int64       `json:"max_budget,omitempty"`
	// MaxRedemption refers maximum number of customers to reedem the discount
	MaxRedemption int64 `json:"max_redemption,omitempty"`
	// MaxRedemptionPerUser refers maximum number of times a single user can reedem the discount
	MaxRedemptionPerUser int64 `json:"max_redemption_per_user,omitempty"`
	// EffectiveTo is the time the discount ends to be applied
	EffectiveTo time.Time `json:"effective_to,omitempty"`
	// EffectiveFrom is the time the discount starts to be applied
	EffectiveFrom time.Time `json:"effective_from,omitempty"`
}

func (c UpdateDiscountParams) Validate(d Discount) error {
	return validation.ValidateStruct(
		&c,
		validation.Field(
			&c.Status,
			validation.When(c.Status != constant.Status(""),
				validation.In(constant.StatusActive, constant.StatusInactive,
					constant.StatusPending).Error("status could be among ACTIVE,PENDING and INACTIVE")),
		),
		validation.Field(&c.MaxRedemptionPerUser, validation.When(c.MaxRedemptionPerUser != 0,
			validation.By(func(value interface{}) error {
				maxRedemptionPerUser, ok := value.(int64)
				if !ok {
					return fmt.Errorf(
						"max_redemption_per_user could be integer type")
				}
				if maxRedemptionPerUser < d.MaxRedemptionPerUser {
					return fmt.Errorf(
						"max_redemption_per_user could not be lessthan than before")
				}
				return nil
			})),
		),
		validation.Field(&c.EffectiveTo,
			validation.When(!c.EffectiveTo.IsZero(),
				validation.By(func(value interface{}) error {
					time, ok := value.(time.Time)
					if !ok {
						return fmt.Errorf("effective_to could be time type")
					}
					if time.Before(d.EffectiveTo) {
						return fmt.Errorf("effective_to could not be earlier than before")
					}
					return nil
				},
				))),
		validation.Field(&c.EffectiveFrom,
			validation.When(!c.EffectiveFrom.IsZero(),
				validation.By(func(value interface{}) error {
					time, ok := value.(time.Time)
					if !ok {
						return fmt.Errorf("effective_from could be Time type")
					}
					if time.Before(d.EffectiveFrom) {
						return fmt.Errorf("effective_from could not be earlier than before")
					}
					return nil
				},
				))),
		validation.Field(&c.MaxBudget, validation.When(d.MaxRedemption != 0,
			validation.Empty.Error(
				"Unable to Update max_budget the discount is set with Max_redemption")),
			validation.When(c.MaxRedemption != 0 && c.MaxBudget != 0,
				validation.Empty.Error(
					"you should not set values for both maxbudget and maxredemption"),
			),
			validation.When(c.MaxBudget != 0 && d.MaxRedemption == 0,
				validation.By(func(value interface{}) error {
					maxBudget, ok := value.(int64)
					if !ok {
						return fmt.Errorf("max_budget could be integer type")
					}
					if maxBudget < d.MaxBudget {
						return fmt.Errorf("max_budget could not be lessthan before")
					}
					return nil
				}),
			),
		),
		validation.Field(&c.MaxRedemption, validation.When(d.MaxBudget != 0,
			validation.Empty.Error(
				"Unable to Update Max_redemption the discount is set with Max_budget")),
			validation.When(d.MaxBudget == 0 && c.MaxRedemption != 0,
				validation.By(func(value interface{}) error {
					maxRedemption, ok := value.(int64)
					if !ok {
						return fmt.Errorf("max_redemption could be integer type")
					}
					if maxRedemption < d.MaxRedemption {
						return fmt.Errorf("max_redemption could not be lessthan than before")
					}
					return nil
				})),
		),
	)
}

type DiscountApplicationDetail struct {
	// Applied indicates whether the discount was successfully applied.
	Applied constant.StatusBool `json:"applied,omitempty"`
	// Message provides feedback to the user (e.g., success or reason for failure).
	Message string `json:"message,omitempty"`
	// Discount contains details of the applied discount.
	Discount Discount `json:"discount,omitempty"`
	// OldAmount is the amount before the discount was applied.
	OldAmount decimal.Decimal `json:"old_amount,omitempty"`
	// DiscountedAmount is the amount after the discount was applied.
	DiscountedAmount decimal.Decimal `json:"discounted_amount,omitempty"`
}

// type GetDiscountByID struct {
// 	ID         uuid.UUID `json:"id,omitempty"`
// 	MerchantID uuid.UUID `json:"merchant_id,omitempty"`
// }
