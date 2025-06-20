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

// Price represents a price configuration for a product.
type Price struct {
	// Unique identifier for the price configuration.
	ID uuid.UUID `json:"id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001" format:"uuid"`
	// Name of the price configuration.
	Name string `json:"name,omitempty" example:"Standard Price"`
	// Unique identifier for the product associated with the price configuration.
	ProductID uuid.UUID `json:"product_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440002" format:"uuid"`
	// Product details for the price configuration.
	Product *Product `json:"product,omitempty"`
	// Currency details for the price configuration.
	Currency *Currency `json:"currency,omitempty"`
	// Unique identifier for the currency associated with the price configuration.
	CurrencyID uuid.UUID `json:"currency_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440003" format:"uuid"`
	// Description of the price configuration.
	Description string `json:"description,omitempty" example:"Standard pricing for the product"`
	// Amount for the price configuration.
	Amount decimal.Decimal `json:"amount,omitempty" example:"100.00"`
	// Expiration date for the price configuration.
	Expiration time.Time `json:"expiration,omitempty" example:"2023-09-30T23:59:59Z" format:"date-time"`
	// Status of the price configuration (e.g., active, inactive).
	Status constant.Status `json:"status,omitempty" example:"active"`
	// Frequency of the price configuration.
	// * MONTH - Frequency indicating a monthly cycle.
	// * YEAR - Frequency indicating a yearly cycle.
	// * DAY - Frequency indicating a daily cycle.
	// * WEEK - Frequency indicating a weekly cycle.
	Frequency constant.Frequency `json:"frequency,omitempty" example:"MONTH"`
	// Recurring cycle for the price configuration.
	RecurringCycle int64 `json:"recurring_cycle,omitempty" example:"1"`
	// Grace period for the price configuration.
	// Example: "7 days"
	GracePeriod string `json:"grace_period,omitempty" example:"7 days"`
	// Frequency interval for the price configuration.
	// this is the interval the for the next payment
	// Example: if the frequency is MONTH and the frequency_interval is
	//  2 the next payment expected date is after TWO MONTH
	FrequencyInterval int64 `json:"frequency_interval,omitempty" example:"1"`
	// Indicates if immediate cancellation is required for the price configuration
	// * YES - if yes the subscription is canceled right after the user cancels the subscription
	// * NO - if no the subscription is canceled after using the next payment expected date
	ImmediateCancelRequire constant.StatusBool `json:"immediate_cancel_require,omitempty" example:"true"`
	// Timestamp when the price configuration was created.
	CreatedAt time.Time `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
	// Timestamp when the price configuration was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty" example:"2023-09-12T10:15:00Z" format:"date-time"`
	// Additional extra information associated with the price.
	Extra map[string]interface{} `json:"extra,omitempty"`
	// SurchargeMerchant is a boolean flag indicating whether to apply a surcharge to the merchant
	// * YES - if yes the surcharge is applied to the merchant
	// * NO - if no the surcharge is not applied to the merchant
	SurchargeMerchant constant.StatusBool `json:"surcharge_merchant,omitempty"`
	// Unique identifier for the price configuration Given By MA works only for Airtime.
	ServiceID string `json:"service_id,omitempty" example:"0003042000001075" format:"uuid"`
}

func ValidateAfterCurrentTime(timeval interface{}) error {
	val, ok := timeval.(time.Time)
	if !ok {
		return fmt.Errorf("value must be an int64 type: %T", timeval)
	}

	if !val.After(time.Now()) {
		return validation.NewError("400", "time must be in the future")
	}

	return nil
}

func ValidateDecimalMin(minValue decimal.Decimal, message string) validation.RuleFunc {
	return func(value interface{}) error {
		val, ok := value.(decimal.Decimal)
		if !ok {
			return fmt.Errorf("value must be a Decimal type: %T", value)
		}

		if val.LessThan(minValue) {
			return validation.NewError("400", message)
		}

		return nil
	}
}

func ValidateIntervaltime(timeval interface{}) error {
	t, ok := timeval.(string)
	if !ok {
		return fmt.Errorf("value must be an int64 type: %T", timeval)
	}

	duration, err := time.ParseDuration(t)
	if err != nil {
		return validation.NewError("400", "invalid grace period")
	}

	if duration.Hours() < 1 {
		return validation.NewError("400", "value must be greater than or equal to 1 hour")
	}

	return nil
}

// CreatePriceConfigParams represents the parameters for creating a price configuration.
type CreatePriceConfigParams struct {
	// Name of the price configuration.
	Name string `json:"name,omitempty" example:"Standard Price"`
	// Unique identifier for the currency associated with the price configuration.
	CurrencyID uuid.UUID `json:"currency_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001" format:"uuid"`
	// Description of the price configuration.
	Description string `json:"description,omitempty" example:"Standard pricing for the product"`
	// Amount for the price configuration.
	Amount decimal.Decimal `json:"amount,omitempty" example:"100.00"`
	// Expiration date for the price configuration.
	Expiration time.Time `json:"expiration,omitempty" example:"2023-09-30T23:59:59Z" format:"date-time"`
	// Frequency of the price configuration
	// * MONTH - Frequency indicating a monthly cycle.
	// * YEAR - Frequency indicating a yearly cycle.
	// * DAY - Frequency indicating a daily cycle.
	// * WEEK - Frequency indicating a weekly cycle.
	Frequency constant.Frequency `json:"frequency,omitempty" example:"MONTH"`
	// Frequency interval for the price configuration.
	// this is the interval the for the next payment
	// Example: if the frequency is MONTH and the frequency_interval is
	//  2 the next payment expected date is after TWO MONTH
	FrequencyInterval int64 `json:"frequency_interval,omitempty" example:"1"`
	// Recurring cycle for the price configuration.
	RecurringCycle int64 `json:"recurring_cycle,omitempty" example:"1"`
	// Grace period for the price configuration.
	GracePeriod string `json:"grace_period" example:"7 days"`
	// Indicates if immediate cancellation is required for the price configuration
	// * YES - if yes the subscription is cancled right after the user cancels the subscription
	// * NO - if no the subscription is cancled after using the next payment expected date
	ImmediateCancelRequire constant.StatusBool `json:"immediate_cancel_require" example:"true"`
	// Additional extra information associated with the price.
	Extra map[string]interface{} `json:"extra,omitempty"`
	// SurchargeMerchant is a boolean flag indicating whether to apply a surcharge to the merchant
	// * YES - if yes the surcharge is applied to the merchant
	// * NO - if no the surcharge is not applied to the merchant
	SurchargeMerchant constant.StatusBool `json:"surcharge_merchant,omitempty"`
	// Unique identifier for the price configuration Given By MA works only for Airtime.
	ServiceID string `json:"service_id,omitempty" example:"0003042000001075" format:"uuid"`
}

type PriceConfig struct {
	// Unique identifier for the price configuration
	ID uuid.UUID `json:"id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001" `
	// Name of the price configuration
	Name string `json:"name,omitempty" example:"Standard Pricing" `
	// Unique identifier for the associated product
	ProductID uuid.UUID `json:"product_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440002" `
	// Unique identifier for the currency associated with the price configuration
	CurrencyID uuid.UUID `json:"currency_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440003" `
	// Description of the price configuration
	Description string `json:"description,omitempty" example:"Monthly subscription" `
	// Amount of the price configuration
	Amount decimal.Decimal `json:"amount,omitempty" example:"49.99"`
	// Expiration date/time of the price configuration
	Expiration time.Time `json:"expiration,omitempty" example:"2023-09-30T23:59:59Z"`
	// Frequency of the price configuration
	// * MONTH - Frequency indicating a monthly cycle.
	// * YEAR - Frequency indicating a yearly cycle.
	// * DAY - Frequency indicating a daily cycle.
	// * WEEK - Frequency indicating a weekly cycle.
	Frequency constant.Frequency `json:"frequency,omitempty" example:"MONTH"`
	// Status of the price configuration (e.g., active, inactive)
	Status constant.Status `json:"status,omitempty" example:"active" `
	// Recurring cycle for the price configuration
	RecurringCycle int64 `json:"recurring_cycle,omitempty" example:"1"`
	// Grace period for the price configuration
	GracePeriod string `json:"grace_period,omitempty" example:"15 days" `
	// Frequency interval for the price configuration.
	// this is the interval the for the next payment
	// Example: if the frequency is MONTH and the frequency_interval is
	//  2 the next payment expected date is after TWO MONTH
	FrequencyInterval int64 `json:"frequency_interval,omitempty" example:"1" `
	// Indicates if immediate cancellation is required for the price configuration
	// * YES - if yes the subscription is canceled right after the user cancels the subscription
	// * NO - if no the subscription is canceled after using the next payment expected date
	ImmediateCancelRequire constant.StatusBool `json:"immediate_cancel_require,omitempty" example:"false" `
	// Timestamp when the price configuration was created
	CreatedAt time.Time `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" `
	// Additional extra information associated with the price.
	Extra map[string]interface{} `json:"extra,omitempty"`
	// SurchargeMerchant is a boolean flag indicating whether to apply a surcharge to the merchant
	// * YES - if yes the surcharge is applied to the merchant
	// * NO - if no the surcharge is not applied to the merchant
	SurchargeMerchant constant.StatusBool `json:"surcharge_merchant,omitempty"`
	// Unique identifier for the price configuration Given By MA works only for Airtime.
	ServiceID string `json:"service_id,omitempty" example:"0003042000001075" format:"uuid"`
}

func (c CreatePriceConfigParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Amount, validation.Required.Error("Amount is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromFloat(1),
				fmt.Sprintf("value must be greater than or equal to %v", 1)))),
		validation.Field(&c.CurrencyID, validation.Required.Error("Currency is required"),
			is.UUID.Error("currency value must be a valid uuid")),
		validation.Field(&c.Frequency, validation.Required.Error("Frequency is required"),
			validation.In(constant.FrequencyDaily, constant.FrequencyWeekly, constant.FrequencyMonthly,
				constant.FrequencyYearly).Error("frequency must be among DAY,WEEK,MONTH and YEAR")),
		validation.Field(&c.RecurringCycle, validation.Required.Error("RecurringCycle is required"), validation.Min(1)),
		validation.Field(&c.FrequencyInterval, validation.Required.Error("FrequencyInterval is required"),
			validation.Min(1).Error("FrequencyInterval should be greater than or equel to zero")),
		validation.Field(&c.Name, validation.Required.Error("Name is required")),
		validation.Field(&c.Expiration, validation.Required.Error("Expiration time is required"),
			validation.By(ValidateAfterCurrentTime)),
		validation.Field(&c.GracePeriod, validation.Required.Error("grace-period is required"),
			validation.By(ValidateIntervaltime)),
		validation.Field(&c.ImmediateCancelRequire, validation.Required.Error("immediate-cancel-require time is required")),
		validation.Field(&c.SurchargeMerchant,
			validation.When(
				c.SurchargeMerchant != constant.StatusBool(""),
				validation.In(
					constant.StatusBoolYes,
					constant.StatusBoolNO,
				).Error("surcharge_merchant can be either YES or NO"))),
	)
}

// parameters needed to check the prices are under the give merchant
type CheckIfAllPricesAreValidParams struct {
	// Authorized merchant ID
	MerchantID uuid.UUID
	// prices to be checked
	PricesID []uuid.UUID
	// currency to be used
	CurrencyID uuid.UUID
}

type UpdatePriceConfigParams struct {
	// Name of the price configuration.
	Name string `json:"name,omitempty" example:"Standard Price"`
	// Unique identifier for the currency associated with the price configuration.
	CurrencyID uuid.UUID `json:"currency_id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001" format:"uuid"`
	// Description of the price configuration.
	Description string `json:"description,omitempty" example:"Standard pricing for the product"`
	// Amount for the price configuration.
	Amount decimal.Decimal `json:"amount,omitempty" example:"100.00"`
	// Expiration date for the price configuration.
	Expiration time.Time `json:"expiration,omitempty" example:"2023-09-30T23:59:59Z" format:"date-time"`
	// Frequency of the price configuration
	// * MONTH - Frequency indicating a monthly cycle.
	// * YEAR - Frequency indicating a yearly cycle.
	// * DAY - Frequency indicating a daily cycle.
	// * WEEK - Frequency indicating a weekly cycle.
	Frequency constant.Frequency `json:"frequency,omitempty" example:"MONTH"`
	// Frequency interval for the price configuration.
	// this is the interval the for the next payment
	// Example: if the frequency is MONTH and the frequency_interval is
	//  2 the next payment expected date is after TWO MONTH
	FrequencyInterval int64 `json:"frequency_interval,omitempty" example:"1"`
	// Recurring cycle for the price configuration.
	RecurringCycle int64 `json:"recurring_cycle,omitempty" example:"1"`
	// Grace period for the price configuration.
	GracePeriod string `json:"grace_period,omitempty" example:"7h"`
	// Indicates if immediate cancellation is required for the price configuration
	// * YES - if yes the subscription is canceled right after the user cancels the subscription
	// * NO - if no the subscription is canceled after using the next payment expected date
	ImmediateCancelRequire constant.StatusBool `json:"immediate_cancel_require,omitempty" example:"YES"`
	// Additional extra information associated with the price.
	Extra map[string]interface{} `json:"extra,omitempty"`
	// Status of the price configuration (e.g., active, inactive)
	Status constant.Status `json:"status,omitempty" example:"active"`
	// SurchargeMerchant is a boolean flag indicating whether to apply a surcharge to the merchant
	// * YES - if yes the surcharge is applied to the merchant
	// * NO - if no the surcharge is not applied to the merchant
	SurchargeMerchant constant.StatusBool `json:"surcharge_merchant,omitempty"`
	// Unique identifier for the price configuration Given By MA works only for Airtime.
	ServiceID string `json:"service_id,omitempty" example:"0003042000001075" format:"uuid"`
}

func (c UpdatePriceConfigParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Amount,
			validation.When(c.Amount.GreaterThan(decimal.Zero) || c.Amount.LessThan(decimal.Zero),
				validation.By(ValidateDecimalMin(decimal.NewFromFloat(1),
					fmt.Sprintf("value must be greater than or equal to %v", 1))))),
		validation.Field(&c.Frequency,
			validation.When(c.Frequency != constant.Frequency(""), validation.In(
				constant.FrequencyDaily,
				constant.FrequencyWeekly,
				constant.FrequencyMonthly,
				constant.FrequencyYearly,
			).Error("frequency must be among DAY,WEEK,MONTH and YEAR")),
		),
		validation.Field(&c.Status,
			validation.When(c.Status != constant.Status(""), validation.In(
				constant.StatusActive,
				constant.StatusInactive,
			).Error("Status must be among either active or inactive")),
		),
		validation.Field(&c.RecurringCycle,
			validation.When(c.RecurringCycle != 0, validation.Min(1).Error("recurring cycle should be grater than 0"))),
		validation.Field(&c.FrequencyInterval,
			validation.When(c.FrequencyInterval != 0, validation.Min(1).Error("frequency interval should be grater than 0"))),
		validation.Field(&c.ImmediateCancelRequire,
			validation.When(c.ImmediateCancelRequire != constant.StatusBool(""), validation.In(
				constant.StatusBoolYes,
				constant.StatusBoolNO,
			).Error("immediate cancel require must be among YES,NO"))),

		validation.Field(&c.GracePeriod, validation.When(c.GracePeriod != "", validation.By(ValidateIntervaltime))),
		validation.Field(&c.SurchargeMerchant,
			validation.When(
				c.SurchargeMerchant != constant.StatusBool(""),
				validation.In(
					constant.StatusBoolYes,
					constant.StatusBoolNO,
				).Error("surcharge_merchant can be either YES or NO"))),
	)
}

type GetPriceParams struct {
	ID         uuid.UUID
	ServiceID  string
	MerchantID uuid.UUID
}
