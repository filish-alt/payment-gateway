package dto

import (
	"fmt"
	"paymentgateway/internal/constant"
	"time"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"
)

// Config represents the configuration settings for price-related operations.
type Config struct {
	// ID is a unique identifier for the configuration.
	ID uuid.UUID `json:"id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001" format:"uuid"`
	// MaxPayout defines the maximum payout amount allowed.
	MaxPayout decimal.Decimal `json:"max_payout,omitempty"`
	// MinPayout defines the minimum payout amount allowed.
	MinPayout decimal.Decimal `json:"min_payout,omitempty"`
	// Tax represents the tax applied to transactions.
	Tax decimal.Decimal `json:"tax,omitempty"`
	// Vat represents the value-added tax applied to transactions.
	Vat decimal.Decimal `json:"vat,omitempty"`
	// ServiceFee is the fee charged for the service.
	ServiceFee decimal.Decimal `json:"service_fee,omitempty"`
	// CustomServiceFee is the fee charged for the service when the merchant have aggrement with payment provider.
	CustomServiceFee decimal.Decimal `json:"custom_service_fee,omitempty"`
	// Version is the version number of the configuration.
	Version int32 `json:"version,omitempty"`
	// Status indicates the status of the configuration (e.g., ACTIVE, INACTIVE).
	Status constant.Status `json:"status,omitempty"`
	// CreatedAt is the timestamp indicating when the configuration was created.
	CreatedAt time.Time `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
	// UpdatedAt is the timestamp indicating when the configuration was updated.
	UpdatedAt time.Time `json:"updated_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
}

// CreateConfig represents the input data for creating a configuration.
type CreateConfig struct {
	// MaxPayout defines the maximum payout amount allowed.
	MaxPayout decimal.Decimal `json:"max_payout,omitempty"`
	// MinPayout defines the minimum payout amount allowed.
	MinPayout decimal.Decimal `json:"min_payout,omitempty"`
	// Tax represents the tax applied to transactions.
	Tax decimal.Decimal `json:"tax,omitempty"`
	// Vat represents the value-added tax applied to transactions.
	Vat decimal.Decimal `json:"vat,omitempty"`
	// ServiceFee is the fee charged for the service.
	ServiceFee decimal.Decimal `json:"service_fee,omitempty"`
	// CustomServiceFee is the fee charged for the service when the merchant have aggrement with payment provider.
	CustomServiceFee decimal.Decimal `json:"custom_service_fee,omitempty"`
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
			validation.By(ValidateDecimalMin(decimal.NewFromInt(1),
				fmt.Sprintf("payout must be greater than or equal to %v", 1)))),
		validation.Field(&c.Tax, validation.Required.Error("tax is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromInt(1),
				fmt.Sprintf("tax must be greater than or equal to %v", 1)))),
		validation.Field(&c.Vat, validation.Required.Error("vat is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromInt(1),
				fmt.Sprintf("vat must be greater than or equal to %v", 1)))),
		validation.Field(&c.ServiceFee, validation.Required.Error("service fee is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromInt(1),
				fmt.Sprintf("service fee percent must be greater than or equal to %v", 1)))),
		validation.Field(&c.CustomServiceFee, validation.Required.Error("custom service fee is required"),
			validation.By(ValidateDecimalMin(decimal.NewFromInt(1),
				fmt.Sprintf("custom service fee percent must be greater than or equal to %v", 1)))),
	)
}
