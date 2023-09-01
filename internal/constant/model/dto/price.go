package dto

import (
	"database/sql"
	"fmt"
	"paymentgateway/internal/constant"
	"paymentgateway/platform/utils"
	"time"

	"github.com/go-ozzo/ozzo-validation/is"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Price struct {
	ID                     uuid.UUID           `json:"id,omitempty"`
	Name                   string              `json:"name,omitempty"`
	ProductID              uuid.UUID           `json:"product_id,omitempty"`
	Product                *Product            `json:"product,omitempty"`
	Currency               *Currency           `json:"currency,omitempty"`
	CurrencyID             uuid.UUID           `json:"currency_id,omitempty"`
	Description            string              `json:"description,omitempty"`
	Amount                 decimal.Decimal     `json:"amount,omitempty"`
	Expiration             time.Time           `json:"expiration,omitempty"`
	Status                 constant.Status     `json:"status,omitempty"`
	Frequency              constant.Frequency  `json:"frequency,omitempty"`
	RecurringCycle         int64               `json:"recurring_cycle,omitempty"`
	GracePeriod            string              `json:"grace_period,omitempty"`
	FrequencyInterval      int64               `json:"frequency_interval,omitempty"`
	ImmediateCancelRequire constant.StatusBool `json:"immediate_cancel_require,omitempty"`
	CreatedAt              time.Time           `json:"created_at,omitempty"`
	UpdatedAt              time.Time           `json:"updated_at,omitempty"`
}

func ValidateAfterCurrentTime(timeval interface{}) error {
	val, ok := timeval.(time.Time)
	if !ok {
		return fmt.Errorf("value must be an int64 type: %T", timeval)
	}
	if !val.After(time.Now()) {
		return validation.NewError("400", "value must be positive")
	}
	return nil
}
func ValidateDecimalMin(minValue decimal.Decimal) validation.RuleFunc {
	return func(value interface{}) error {
		val, ok := value.(decimal.Decimal)
		if !ok {
			return fmt.Errorf("value must be a Decimal type: %T", value)
		}
		if val.LessThan(minValue) {
			return validation.NewError("400", fmt.Sprintf("value must be greater than or equal to %s", minValue.String()))
		}
		return nil
	}
}
func ValidateIntervaltime(timeval interface{}) error {
	time, ok := timeval.(string)
	if !ok {
		return fmt.Errorf("value must be an int64 type: %T", timeval)
	}
	duration, err := utils.ParseMixedDuration(utils.ConvertTimeFormatToInterval(time))
	if err != nil {
		return validation.NewError("400", "invalid input time Interval")
	}
	if duration < 1 {
		return validation.NewError("400", "value must be greater than or equal to 1 hour")
	}
	return nil
}

type CreatePriceConfigParams struct {
	Name                   string              `json:"name,omitempty"`
	ProductID              uuid.UUID           `json:"product_id,omitempty"`
	CurrencyID             uuid.UUID           `json:"currency_id,omitempty"`
	Description            string              `json:"description,omitempty" omitempty:"true"`
	Amount                 decimal.Decimal     `json:"amount,omitempty"`
	Expiration             time.Time           `json:"expiration,omitempty"`
	Frequency              constant.Frequency  `json:"frequency,omitempty"`
	FrequencyInterval      int64               `json:"frequency_interval,omitempty"`
	RecurringCycle         int64               `json:"recurring_cycle,omitempty"`
	GracePeriod            string              `json:"grace_period"`
	ImmediateCancelRequire constant.StatusBool `json:"immediate_cancel_require"`
}
type PriceConfig struct {
	ID                     uuid.UUID           `json:"id,omitempty"`
	Name                   string              `json:"name,omitempty"`
	ProductID              uuid.UUID           `json:"product_id,omitempty"`
	CurrencyID             uuid.UUID           `json:"currency_id,omitempty"`
	Description            sql.NullString      `json:"description,omitempty"`
	Amount                 decimal.NullDecimal `json:"amount,omitempty"`
	Expiration             sql.NullTime        `json:"expiration,omitempty"`
	Frequency              constant.Frequency  `json:"frequency,omitempty"`
	Status                 constant.Status     `json:"status,omitempty"`
	RecurringCycle         sql.NullInt64       `json:"recurring_cycle,omitempty"`
	GracePeriod            string              `json:"grace_period"`
	FrequencyInterval      int64               `json:"frequency_interval,omitempty"`
	ImmediateCancelRequire constant.StatusBool `json:"immediate_cancel_require"`
	CreatedAt              time.Time           `json:"created_at,omitempty"`
}

func (c CreatePriceConfigParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.Amount, validation.Required.Error("Amount is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromFloat(1)))),
		validation.Field(&c.ProductID, validation.Required.Error("productIdd is required"),
			is.UUID.Error("productID value must be a valid uuid")),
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
	)
}
