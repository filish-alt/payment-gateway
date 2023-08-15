package dto

import (
	"database/sql"
	"fmt"
	"time"

	"github.com/go-ozzo/ozzo-validation/is"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Frequency string

const (
	FrequencyYearly  Frequency = "YEAR"
	FrequencyMonthly Frequency = "MONTH"
	FrequencyWeekly  Frequency = "WEEK"
	FrequencyDaily   Frequency = "DAY"
)

type Price struct {
	ID             uuid.UUID       `json:"id"`
	Name           string          `json:"name"`
	ProductID      uuid.UUID       `json:"product_id"`
	Product        Product         `json:"-"`
	Branch         Branch          `json:"-"`
	CurrencyID     uuid.UUID       `json:"currency_id"`
	Description    string          `json:"description"`
	Amount         decimal.Decimal `json:"amount"`
	Expiration     time.Time       `json:"expiration"`
	Status         Status          `json:"status"`
	Frequency      Frequency       `json:"frequency"`
	RecurringCycle int64           `json:"recurring_cycle"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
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

//	func ValidateDecimalMin(value interface{}) error {
//		val, ok := value.(decimal.Decimal)
//		if !ok {
//			return fmt.Errorf("value must be an Decimal type: %T", value)
//		}
//		if val.LessThan(decimal.NewFromFloat(1)) {
//			return validation.NewError("400", "value must be Greater than or equal t0 1")
//		}
//		return nil
//	}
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

type CreatePriceConfigParams struct {
	Name           string          `json:"name"`
	ProductID      uuid.UUID       `json:"product_id"`
	CurrencyID     uuid.UUID       `json:"currency_id"`
	Description    string          `json:"description" omitempty:"true"`
	Amount         decimal.Decimal `json:"amount"`
	Expiration     time.Time       `json:"expiration"`
	Frequency      Frequency       `json:"frequency"`
	RecurringCycle int64           `json:"recurring_cycle"`
}
type CreatePriceConfigRow struct {
	ID             uuid.UUID
	Name           string
	ProductID      uuid.UUID
	CurrencyID     uuid.UUID
	Description    sql.NullString
	Amount         decimal.NullDecimal
	Expiration     sql.NullTime
	Frequency      Frequency
	Status         Status
	RecurringCycle sql.NullInt64
	CreatedAt      time.Time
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
			validation.In(FrequencyDaily, FrequencyWeekly, FrequencyMonthly,
				FrequencyYearly).Error("frequency must be among DAY,WEEK,MONTH and YEAR")),
		validation.Field(&c.RecurringCycle, validation.Required.Error("RecurringCycle is required"), validation.Min(1)),
		validation.Field(&c.Name, validation.Required.Error("Name is required")),
		validation.Field(&c.Expiration, validation.Required.Error("Expiration time is required"),
			validation.By(ValidateAfterCurrentTime)),
	)
}
