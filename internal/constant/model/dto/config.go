package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

type Config struct {
	ID         uuid.UUID       `json:"id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001" format:"uuid"`
	MaxPayout  decimal.Decimal `json:"max_payout,omitempty"`
	MinPayout  decimal.Decimal `json:"min_payout,omitempty"`
	Tax        decimal.Decimal `json:"tax,omitempty"`
	Vat        decimal.Decimal `json:"vat,omitempty"`
	ServiceFee decimal.Decimal `json:"service_fee,omitempty"`
	Version    int32           `json:"version,omitempty"`
	Status     constant.Status `json:"status,omitempty"`
	CreatedAt  time.Time       `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
}

type CreateConfig struct {
	MaxPayout  decimal.Decimal `json:"max_payout,omitempty"`
	MinPayout  decimal.Decimal `json:"min_payout,omitempty"`
	Tax        decimal.Decimal `json:"tax,omitempty"`
	Vat        decimal.Decimal `json:"vat,omitempty"`
	ServiceFee decimal.Decimal `json:"service_fee,omitempty"`
}

func (c CreateConfig) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.MaxPayout, validation.Required.Error("maximum payout is required"),
			validation.By(func(value interface{}) error {
				val, ok := value.(decimal.Decimal)
				if !ok {
					return fmt.Errorf("invalid maximum payout provided")
				}
				if val.LessThan(decimal.NewFromFloat(0)) {
					return fmt.Errorf("invalid maximum payout provided")
				}
				return nil

			})),
		validation.Field(&c.MinPayout, validation.Required.Error("minimum payout is required"),
			validation.By(func(value interface{}) error {
				val, ok := value.(decimal.Decimal)
				if !ok {
					return fmt.Errorf("invalid minimum payout provided")
				}
				if val.LessThan(decimal.NewFromFloat(0)) {
					return fmt.Errorf("invalid minimum payout provided")
				}
				return nil

			})),
		validation.Field(&c.Tax, validation.Required.Error("tax is required"),
			validation.By(func(value interface{}) error {
				val, ok := value.(decimal.Decimal)
				if !ok {
					return fmt.Errorf("invalid tax provided")
				}
				if val.LessThan(decimal.NewFromFloat(0)) {
					return fmt.Errorf("invalid tax provided")
				}
				return nil

			})),
		validation.Field(&c.Vat, validation.Required.Error("vat is required"),
			validation.By(func(value interface{}) error {
				val, ok := value.(decimal.Decimal)
				if !ok {
					return fmt.Errorf("invalid vat provided")
				}
				if val.LessThan(decimal.NewFromFloat(0)) {
					return fmt.Errorf("invalid vat provided")
				}
				return nil

			})),
		validation.Field(&c.ServiceFee, validation.Required.Error("service fee is required"),
			validation.By(func(value interface{}) error {
				val, ok := value.(decimal.Decimal)
				if !ok {
					return fmt.Errorf("invalid service fee provided")
				}
				if val.LessThan(decimal.NewFromFloat(0)) {
					return fmt.Errorf("invalid service fee provided")
				}
				return nil

			})),
	)
}
