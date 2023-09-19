package dto

import (
	"paymentgateway/internal/constant"
	"time"

	"github.com/google/uuid"
)

// Currency represents a currency entity.
type Currency struct {
	// Unique identifier for the currency.
	ID uuid.UUID `json:"id,omitempty" example:"550e8400-e29b-41d4-a716-446655440001" format:"uuid"`
	// Name of the currency.
	Name string `json:"name,omitempty" example:"United States Dollar"`
	// Code of the currency.
	Code string `json:"code,omitempty" example:"USD"`
	// Status of the currency.
	// * ACTIVE
	// * INACTIVE
	Status constant.Status `json:"status,omitempty" example:"ACTIVE"`
	// Timestamp when the currency was created.
	CreatedAt time.Time `json:"created_at,omitempty" example:"2023-09-11T14:30:00Z" format:"date-time"`
	// Timestamp when the currency was last updated.
	UpdatedAt time.Time `json:"updated_at,omitempty" example:"2023-09-12T10:15:00Z" format:"date-time"`
}
